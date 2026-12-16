package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
)

type picker struct {
	Title string
	Items []struct{ ID, Title, Subtitle, Icon, Detail string }
}

func (w *world) palette(t *testing.T) picker {
	t.Helper()
	code, out := w.run(t, "palette", "list")
	var list picker
	if err := json.Unmarshal([]byte(out), &list); code != cli.ExitFine || err != nil {
		t.Fatalf("got %d %s, %v", code, out, err)
	}
	return list
}

func TestPaletteListsWhatNeedsYou(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	if list := w.palette(t); list.Title != "Nothing needs you" || len(list.Items) != 0 {
		t.Errorf("without anything: %+v", list)
	}
	if _, out := w.run(t, "palette", "list"); !strings.Contains(out, `"items":[]`) {
		t.Errorf("Lua needs a list: %s", out)
	}

	w, _ = withTerminal(t, teams)
	w.listed = listed()
	want := picker{Title: "What needs you", Items: []struct{ ID, Title, Subtitle, Icon, Detail string }{
		{"acme/api#121", "Rate limit the export", "Mina asks for a review", "person", "api#121, overdue"},
		{"acme/design-kit#166", "KIT-205 Tooltips for touch screens", "Ready to merge", "branch", "design-kit#166, 1 h"},
	}}
	if diff := cmp.Diff(want, w.palette(t)); diff != "" {
		t.Error(diff)
	}
}

func TestPaletteIsQuick(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	w.err = pull.ErrSignedOut
	if code, _ := w.run(t, "palette", "list"); code != cli.ExitSignedOut {
		t.Errorf("nothing known and signed out: got %d", code)
	}
	w.err, w.listed = nil, listed()
	w.palette(t)

	// A recent list is used as it is.
	w.listed = nil
	if list := w.palette(t); len(list.Items) != 2 || list.Title != "What needs you" {
		t.Errorf("a minute later: %+v", list)
	}
	// An old one is read again. When that's not possible, it says from when it is.
	later := w.deps.Now().Add(time.Hour)
	w.deps.Now = func() time.Time { return later }
	w.err = errors.New("offline")
	if list := w.palette(t); len(list.Items) != 2 || !strings.HasPrefix(list.Title, "What needs you, as of ") {
		t.Errorf("offline: %+v", list)
	}
	w.err = nil
	if list := w.palette(t); list.Title != "Nothing needs you" {
		t.Errorf("an hour later: %+v", list)
	}
}

func TestPaletteGoesThere(t *testing.T) {
	t.Parallel()
	const page = `{"action":"client.url.open","args":{"url":"https://github.com/acme/web-app/pull/95"}}` + "\n"
	for name, test := range map[string]struct {
		inside *cli.Inside
		closed bool
		want   string
	}{
		"no session":            {nil, false, page},
		"in a tab":              {&cli.Inside{Claude: "abcd", Tab: "block:7"}, false, `{"action":"session.select","args":{"session_id":"session:2","window_id":"window:block:7"}}` + "\n"},
		"somebody closed it":    {&cli.Inside{Claude: "abcd", Tab: "block:7"}, true, page},
		"a background session":  {&cli.Inside{Claude: "abcd"}, false, `{"command":["/bin/riposte","go","acme/web-app#95"]}` + "\n"},
		"a session that's over": {&cli.Inside{Claude: "gone", Tab: "block:7"}, false, page},
	} {
		w, term := withTerminal(t, settings)
		w.deps.Self = []string{"/bin/riposte"}
		w.deps.Front = func(_ context.Context, tab string) (string, string, error) {
			if test.closed {
				return "", "", errors.New("closed")
			}
			return "session:2", "window:" + tab, nil
		}
		if test.inside != nil {
			w.deps.Inside = *test.inside
			w.run(t, "state", link, "--role", "reviewer")
			term.live = []session.Live{{ID: "abcd", Status: session.Busy}}
		}
		if code, out := w.run(t, "palette", "choose", "acme/web-app#95"); code != cli.ExitFine || out != test.want {
			t.Errorf("%s: got %d %s", name, code, out)
		}
	}
	w, _ := withTerminal(t, settings)
	if code, _ := w.run(t, "palette", "choose", "rm -rf"); code != cli.ExitUsage {
		t.Errorf("no pull request: got %d", code)
	}
	if _, out := w.run(t, "--help"); strings.Contains(out, "palette") {
		t.Error("people don't need this one")
	}
}

type shortcut struct {
	current, loaded bool
	err             error
	saved           int
}

func (*shortcut) Path() string             { return "/rex/riposte.lua" }
func (s *shortcut) Current() (bool, error) { return s.current, s.err }
func (s *shortcut) Loaded() bool           { return s.loaded }
func (s *shortcut) Save() error            { s.saved++; s.current = true; return nil }

func TestSetupOffersTheShortcut(t *testing.T) {
	t.Parallel()
	const offer, steps, reload = "Add a shortcut for Rex", "require(\"riposte\")", "`rex config reload`"
	for name, test := range map[string]struct {
		before shortcut
		answer string
		saved  int
		says   []string
		not    []string
	}{
		"yes":             {shortcut{}, "y\n", 1, []string{offer, "✅ Saved as /rex/riposte.lua", steps, reload}, nil},
		"no":              {shortcut{}, "n\n", 0, []string{offer, "later with `riposte setup`"}, []string{steps}},
		"not loaded yet":  {shortcut{current: true}, "", 0, []string{steps}, []string{offer}},
		"an old one":      {shortcut{loaded: true}, "y\n", 1, []string{"Update the shortcut for Rex?", reload}, []string{steps}},
		"all done":        {shortcut{current: true, loaded: true}, "", 0, nil, []string{offer, steps, reload}},
		"somebody else's": {shortcut{err: errors.New("not from Riposte")}, "y\n", 0, []string{"💡 No shortcut for Rex: not from Riposte"}, []string{offer}},
	} {
		w, _ := withTerminal(t, settings)
		w.recent = []pull.Summary{{Ref: ref, Title: "WEB-1: Go"}, {Ref: ref, Title: "WEB-2: On"}}
		s := test.before
		w.deps.Shortcut, w.deps.In = &s, strings.NewReader(test.answer)
		code, out := w.run(t, "setup")
		if code != cli.ExitFine || s.saved != test.saved {
			t.Errorf("%s: got %d, saved %d times: %s", name, code, s.saved, out)
		}
		for _, text := range test.says {
			if !strings.Contains(out, text) {
				t.Errorf("%s: %q is missing: %s", name, text, out)
			}
		}
		for _, text := range test.not {
			if strings.Contains(out, text) {
				t.Errorf("%s: %q is too much: %s", name, text, out)
			}
		}
	}
}
