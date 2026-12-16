package rex_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/host"
	"github.com/zunh253/riposte/internal/host/rex"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/session"
)

func TestSessions(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		answer string
		err    error
		want   []string
		fails  bool
	}{
		"two":      {`{"sessions":[{"session_id":"session:1","label":"web-app"},{"session_id":"session:2","label":"a\u001b[2Jpi"}]}`, nil, []string{"web-app", "api"}, false},
		"none":     {`{"sessions":[]}`, nil, nil, false},
		"no Rex":   {"", errors.New("rex isn't installed"), nil, true},
		"odd text": {"nothing", nil, nil, true},
	} {
		run := func(_ context.Context, name string, args ...string) ([]byte, error) {
			if command := name + " " + strings.Join(args, " "); command != "rex session ls --json --autostart=false" {
				t.Errorf("ran %s", command)
			}
			return []byte(test.answer), test.err
		}
		got, err := rex.Rex{Run: run}.Sessions(t.Context())
		if diff := cmp.Diff(test.want, got); diff != "" || (err != nil) != test.fails {
			t.Errorf("%s: %s, %v", name, diff, err)
		}
	}
}

// screen plays Rex with a session "web" that has Riposte's tab, and a session "api" with a tab of Claude.
type screen struct {
	ran     []string
	fail    map[string]error
	clients string
}

const (
	list = `{"sessions":[{"session_id":"session:1","label":"web"},{"session_id":"session:2","label":"api"}]}`
	web  = `{"session_id":"session:1","label":"web","windows":[{"window_id":"window:1","layers":[{"blocks":[{"block_id":"block:here","owner":"client:phone"},{"block_id":"block:near","owner":"client:phone"}]}]}]}`
	api  = `{"session_id":"session:2","label":"api","windows":[{"window_id":"window:2","layers":[{"blocks":[{"block_id":"block:far","owner":"client:mac"}]}]}]}`
)

func (s *screen) run(_ context.Context, name string, args ...string) ([]byte, error) {
	command := name + " " + strings.Join(args, " ")
	s.ran = append(s.ran, command)
	for start, err := range s.fail {
		if strings.HasPrefix(command, start) {
			return nil, err
		}
	}
	switch {
	case command == "rex client ls --json":
		return []byte(s.clients), nil
	case strings.HasPrefix(command, "rex session ls"):
		return []byte(list), nil
	case strings.HasPrefix(command, "rex session inspect block:far"):
		return []byte(api), nil
	case strings.HasPrefix(command, "rex session inspect"):
		return []byte(web), nil
	case strings.HasPrefix(command, "rex window new"):
		return []byte(`{"window_id":"window:3","block_ids":["block:3"],"revision":4}`), nil
	case strings.HasPrefix(command, "rex new"):
		return []byte(`{"session_id":"session:3","initial_windows":[{"window_id":"window:3","block_ids":["block:3"],"revision":1}]}`), nil
	}
	return nil, nil
}

func TestOpen(t *testing.T) {
	t.Parallel()
	const start = " --cwd /code/app --interactive --json -- claude --session-id 5f0c /attack https://github.com/acme/api/pull/7 hold"
	for place, want := range map[string]string{
		"api":  "rex window new #7 api --session session:2 --focus=false" + start,
		"desk": "rex new desk --window #7 api" + start,
	} {
		s := &screen{}
		opened, err := rex.Rex{Run: s.run}.Open(t.Context(), session.Wish{
			Place: place, Title: "#7 api", Folder: "/code/app", ID: "5f0c", Prompt: "/attack https://github.com/acme/api/pull/7 hold",
		})
		if err != nil || opened != (session.Opened{ID: "5f0c", Tab: "block:3"}) {
			t.Errorf("%s: got %v, %v", place, opened, err)
		}
		if diff := cmp.Diff([]string{"rex session ls --json --autostart=false", want}, s.ran); diff != "" {
			t.Errorf("%s: %s", place, diff)
		}
	}
	s := &screen{fail: map[string]error{"rex window new": errors.New("no")}}
	if _, err := (rex.Rex{Run: s.run}).Open(t.Context(), session.Wish{Place: "web"}); err == nil {
		t.Error("no error")
	}
}

func TestShow(t *testing.T) {
	t.Parallel()
	const jump = "rex --client client:phone do session.select session_id=session:2 window_id=window:2"
	gone := &program.Error{Name: "rex", Code: 3}
	for name, test := range map[string]struct {
		here, tab string
		fail      map[string]error
		last      string
		advice    string
		fails     bool
	}{
		"next to it":         {"block:here", "block:near", nil, "rex session inspect block:here --json", "", false},
		"another session":    {"block:here", "block:far", nil, jump, "", false},
		"no remote control":  {"block:here", "block:far", map[string]error{"rex --client": errors.New("no")}, jump, `Open the Rex session "api". Its tab is in front there.`, false},
		"from outside":       {"", "block:far", nil, "rex focus --session block:far block:far", `Its tab is in front in the Rex session "api".`, false},
		"the tab is closed":  {"block:here", "block:far", map[string]error{"rex session inspect": gone}, "rex session inspect block:far --json", "", true},
		"closed just before": {"block:here", "block:far", map[string]error{"rex focus": gone}, "rex focus --session block:far block:far", "", true},
	} {
		s := &screen{fail: test.fail}
		step, err := rex.Rex{Run: s.run, Here: test.here}.Show(t.Context(), session.Session{Tab: test.tab})
		if first, _, _ := strings.Cut(step.Advice, "\n"); first != test.advice || (err != nil) != test.fails {
			t.Errorf("%s: got %q, %v", name, step.Advice, err)
		}
		if last := s.ran[len(s.ran)-1]; last != test.last {
			t.Errorf("%s: ended with %s", name, last)
		}
	}
}

func TestClose(t *testing.T) {
	t.Parallel()
	const command = "rex block close --session block:far block:far"
	for name, test := range map[string]struct {
		err   error
		fails bool
	}{
		"fine": {nil, false}, "closed by hand": {&program.Error{Name: "rex", Code: 3}, false}, "no Rex": {errors.New("no"), true},
	} {
		s := &screen{fail: map[string]error{command: test.err}}
		err := rex.Rex{Run: s.run}.Close(t.Context(), session.Session{Tab: "block:far"})
		if (err != nil) != test.fails || len(s.ran) != 1 || s.ran[0] != command {
			t.Errorf("%s: %v after %v", name, err, s.ran)
		}
	}
}

func TestBrowse(t *testing.T) {
	t.Parallel()
	const page = "https://github.com/acme/api/pull/121"
	refused := map[string]error{"rex --client": errors.New("no")}
	for name, test := range map[string]struct {
		here      string
		fail      map[string]error
		clients   string
		want      string
		elsewhere bool
	}{
		"on the device in use":      {"block:here", nil, "", "rex --client client:phone do client.url.open url=" + page, false},
		"a phone that doesn't let":  {"block:here", refused, `{"clients":[{"client_id":"client:phone","principal":{"transport":"tcp"}}]}`, "", true},
		"this computer doesn't let": {"block:here", refused, `{"clients":[{"client_id":"client:phone","principal":{"transport":"unix"}}]}`, "", false},
		"a device that just left":   {"block:here", refused, `{"clients":[]}`, "", false},
		"nobody's looking":          {"block:unknown", nil, "", "", false},
		"no Rex":                    {"block:here", map[string]error{"rex session inspect": errors.New("no")}, "", "", false},
	} {
		s := &screen{fail: test.fail, clients: test.clients}
		err := rex.Rex{Run: s.run, Here: test.here}.Browse(t.Context(), page)
		if (err == nil) != (test.want != "") || (test.want != "" && s.ran[len(s.ran)-1] != test.want) || errors.Is(err, host.ErrElsewhere) != test.elsewhere {
			t.Errorf("%s: %v after %v", name, err, s.ran)
		}
	}
}
