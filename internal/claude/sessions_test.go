package claude_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/claude"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/session"
)

// program plays Claude Code with one recorded answer.
func answers(answer string, err error, ran *[]string) program.Runner {
	return func(_ context.Context, name string, args ...string) ([]byte, error) {
		*ran = append(*ran, name+" "+strings.Join(args, "|"))
		return []byte(answer), err
	}
}

func TestSessions(t *testing.T) {
	t.Parallel()
	const recorded = `[
  {"pid":1,"cwd":"/code/web-app","kind":"interactive","startedAt":1797422521445,"sessionId":"a","name":"Review \u001b[2Jmonths","status":"busy"},
  {"pid":2,"cwd":"/code/api","kind":"interactive","startedAt":1797422521445,"sessionId":"b","status":"waiting","waitingFor":"permission prompt"},
  {"pid":3,"cwd":"/code/api","kind":"interactive","startedAt":1797422521445,"sessionId":"c","status":"idle"},
  {"pid":4,"id":"dddddddd","cwd":"/code/api","kind":"background","startedAt":1797422521445,"sessionId":"dddddddd-1","status":"idle","state":"done"},
  {"pid":5,"id":"eeeeeeee","cwd":"/code/api","kind":"background","startedAt":1797422521445,"sessionId":"eeeeeeee-1","status":"idle","state":"blocked"},
  {"id":"ffffffff","cwd":"/code/api","kind":"background","startedAt":1797422521445,"sessionId":"ffffffff-1","state":"blocked"},
  {"id":"00000000","cwd":"/code/api","kind":"background","startedAt":1797422521445,"sessionId":"00000000-1","state":"stopped"},
  {"id":"11111111","cwd":"/code/api","kind":"background","startedAt":1797422521445,"sessionId":"11111111-1","state":"working"},
  {"cwd":"/code/api","kind":"something new","startedAt":1797422521445,"sessionId":"2"}
]`
	var ran []string
	got, err := claude.Claude{Run: answers(recorded, nil, &ran)}.Sessions(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := []session.Live{
		{ID: "a", Name: "Review months", Folder: "/code/web-app", Status: session.Busy},
		{ID: "b", Folder: "/code/api", Status: session.Waiting, WaitingFor: "permission prompt"},
		{ID: "c", Folder: "/code/api", Status: session.Idle},
		{ID: "dddddddd-1", Short: "dddddddd", Folder: "/code/api", Status: session.Idle},
		{ID: "eeeeeeee-1", Short: "eeeeeeee", Folder: "/code/api", Status: session.Waiting},
		{ID: "ffffffff-1", Short: "ffffffff", Folder: "/code/api", Status: session.Waiting},
		{ID: "00000000-1", Short: "00000000", Folder: "/code/api", Status: session.Over},
		{ID: "11111111-1", Short: "11111111", Folder: "/code/api", Status: session.Busy},
		{ID: "2", Folder: "/code/api", Status: session.Idle},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff([]string{"claude agents|--json"}, ran); diff != "" {
		t.Error(diff)
	}

	for name, run := range map[string]program.Runner{"not installed": answers("", errors.New("no"), &ran), "odd": answers("Hello!", nil, &ran)} {
		if _, err := (claude.Claude{Run: run}).Sessions(t.Context()); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestBackgroundSession(t *testing.T) {
	t.Parallel()
	const recorded = "Starting background service…\nbackgrounded · 7c5dcf5d · #95 web-app\n  claude agents             list sessions\n  claude attach 7c5dcf5d    open in this terminal\n"
	var ran []string
	run := answers(recorded, nil, &ran)
	c := claude.Claude{Run: run, Elsewhere: func(folder string) program.Runner {
		ran = append(ran, "in "+folder)
		return run
	}}
	wish := session.Wish{Title: "#95 web-app", Folder: "/code/web-app", ID: "ignored", Prompt: "/attack https://github.com/acme/web-app/pull/95 hold"}
	opened, err := c.Open(t.Context(), wish)
	if err != nil || opened != (session.Opened{ID: "7c5dcf5d"}) {
		t.Errorf("got %v, %v", opened, err)
	}
	s := session.Session{Live: &session.Live{Short: "7c5dcf5d"}}
	step, err := c.Show(t.Context(), s)
	if diff := cmp.Diff(session.Step{Run: []string{"claude", "attach", "7c5dcf5d"}}, step); diff != "" || err != nil {
		t.Error(diff, err)
	}
	if err := c.Close(t.Context(), s); err != nil {
		t.Error(err)
	}
	want := []string{"in /code/web-app", "claude --bg|--name|#95 web-app|/attack https://github.com/acme/web-app/pull/95 hold", "claude stop|7c5dcf5d"}
	if diff := cmp.Diff(want, ran); diff != "" {
		t.Error(diff)
	}

	for name, run := range map[string]program.Runner{
		"not trusted": answers("", &program.Error{Name: "claude", Code: 1, Message: "Workspace not trusted."}, &ran), "odd": answers("Hello!", nil, &ran),
	} {
		c := claude.Claude{Run: run, Elsewhere: func(string) program.Runner { return run }}
		if _, err := c.Open(t.Context(), wish); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
