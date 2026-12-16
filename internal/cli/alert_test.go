package cli_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/tui"
)

// speaker takes notes instead of making a noise.
type speaker struct {
	mu   sync.Mutex
	did  map[string]string
	deaf error
}

func (s *speaker) note(what, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.did == nil {
		s.did = map[string]string{}
	}
	s.did[what] = text
	return s.deaf
}

func (s *speaker) Notify(_ context.Context, it alert.Alert) error { return s.note("shown", it.Title) }

func (s *speaker) Play(_ context.Context, kind alert.Kind) error {
	return s.note("played", string(kind))
}

func TestTryingAnAlert(t *testing.T) {
	t.Parallel()
	const switches = settings + "\n[alerts]\n"
	for name, test := range map[string]struct {
		settings string
		args     []string
		rex      bool
		deaf     error
		did      map[string]string
		says     []string
	}{
		"as configured":   {settings, nil, false, nil, map[string]string{"shown": "Claude asks about web-app#95", "played": "needed"}, []string{"Go to another window."}},
		"another kind":    {settings, []string{"merged"}, false, nil, map[string]string{"shown": "Merged: design-kit#166", "played": "merged"}, nil},
		"without a sound": {switches + "sound = false", []string{"new"}, false, nil, map[string]string{"shown": "New from Mina"}, nil},
		"only a sound":    {switches + "notify = false", nil, false, nil, map[string]string{"played": "needed"}, nil},
		"all off":         {switches + "notify = false\nsound = false", nil, false, nil, nil, []string{"are switched off"}},
		"in Rex":          {settings, nil, true, nil, nil, []string{"state=blocked", "\x1b]7501;state=clear:id=test", "Rex decides how it looks"}},
		"in Rex, off":     {switches + "notify = false", nil, true, nil, nil, []string{"Rex plays the sounds"}},
		"over SSH": {
			settings, nil, false, errors.New("no way to announce it"),
			map[string]string{"shown": "Claude asks about web-app#95", "played": "needed"},
			[]string{"\a", "Nothing but the terminal's bell works here"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w, _ := withTerminal(t, test.settings)
			synctest.Test(t, func(t *testing.T) {
				s := &speaker{deaf: test.deaf}
				w.deps.Announcer, w.deps.Terminal, w.deps.Parts.InRex = s, true, test.rex
				began := time.Now()
				code, out := w.run(t, append([]string{"alert"}, test.args...)...)
				if code != cli.ExitFine {
					t.Errorf("ended with %d", code)
				}
				if diff := cmp.Diff(test.did, s.did); diff != "" {
					t.Error(diff)
				}
				for _, text := range test.says {
					if !strings.Contains(out, text) {
						t.Errorf("it doesn't say %q: %q", text, out)
					}
				}
				if test.did != nil && time.Since(began) != 5*time.Second {
					t.Errorf("it came after %v", time.Since(began))
				}
			})
		})
	}
	w, _ := withTerminal(t, settings)
	if code, _ := w.run(t, "alert", "comment"); code != cli.ExitUsage {
		t.Errorf("another kind ended with %d", code)
	}
}

// Closing the dashboard and opening it again is no reason to say everything once more.
func TestAlertsSurviveARestart(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	s := &speaker{}
	w.deps.Announcer = s
	one := alert.Reason{Kind: alert.Needed, PR: ref, Key: "question@1", Title: "Claude asks about web-app#95", Text: "Up?"}
	two := alert.Reason{Kind: alert.Needed, PR: ref, Key: "question@2", Title: "Claude asks about web-app#95", Text: "And now?"}
	for _, step := range []struct {
		reasons []alert.Reason
		want    int
	}{{[]alert.Reason{one}, 1}, {[]alert.Reason{one}, 0}, {[]alert.Reason{one, two}, 1}, {nil, 0}, {[]alert.Reason{one}, 1}} {
		w.dashboard(t, func(ctx context.Context, backend tui.Backend, _ tui.Options) {
			announce, known, err := backend.Announce(ctx, step.reasons, alert.Moment{})
			if err != nil || len(announce) != step.want || len(known) != len(step.reasons) {
				t.Errorf("with %d reasons it announces %v, %v", len(step.reasons), announce, err)
			}
			for _, r := range announce {
				it, _ := alert.Bundle([]alert.Reason{r})
				if err := backend.Alert(ctx, it, true, false); err != nil || s.did["shown"] != r.Title {
					t.Errorf("shown: %v, %v", s.did, err)
				}
			}
		})
	}
}

// Two dashboards are open, but you have only two ears.
func TestTwoDashboardsAlertOnce(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	reasons := []alert.Reason{{Kind: alert.New, PR: ref, Key: "new"}}
	total := 0
	announce := func(ctx context.Context, backend tui.Backend, _ tui.Options) {
		announce, _, err := backend.Announce(ctx, reasons, alert.Moment{})
		if err != nil {
			t.Error(err)
		}
		total += len(announce)
	}
	w.dashboard(t, func(ctx context.Context, first tui.Backend, o tui.Options) {
		w.dashboard(t, announce) //nolint:contextcheck // it's another program
		announce(ctx, first, o)
	})
	if total != 1 {
		t.Errorf("alerted %d times", total)
	}
}

// Claude's commands want to know whether somebody tells you already.
func TestDashboardShowsThatItIsOpen(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	memory, err := w.deps.Memory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = memory.Close() }()
	isOpen := func() bool {
		is, err := memory.DashboardOpen(t.Context(), w.deps.Now())
		if err != nil {
			t.Error(err)
		}
		return is
	}
	_, out := w.dashboard(t, func(ctx context.Context, backend tui.Backend, o tui.Options) {
		if o.Resumed || o.Resume[len(o.Resume)-1] != "--resumed" {
			t.Errorf("opened with %+v", o)
		}
		ctx, cancel := context.WithTimeout(ctx, time.Second)
		defer cancel()
		if change, err := backend.Next(ctx); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("its own sign of life isn't news, but it heard %+v, %v", change, err)
		}
		if !isOpen() {
			t.Error("nobody knows that it's open")
		}
	})
	if isOpen() || out != "" {
		t.Errorf("after closing it: %v, %s", isOpen(), out)
	}
	w.dashboard(t, func(_ context.Context, _ tui.Backend, o tui.Options) {
		if !o.Resumed {
			t.Error("it doesn't know that it was brought back")
		}
	}, "--resumed")
}
