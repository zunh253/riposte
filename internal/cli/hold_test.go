package cli_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/store"
)

const wholeHead = "3f9c2ab000000000000000000000000000000000"

// note writes the text that Claude passes to hold.
func (w *world) note(t *testing.T, text string) string {
	t.Helper()
	path := filepath.Join(w.deps.Place.Home, "note.md")
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// decide waits for the hold in another process and decides about it, as the dashboard does.
func (w *world) decide(ctx context.Context, t *testing.T, decision hold.Decision, reason string) {
	t.Helper()
	dashboard, err := store.Open(ctx, filepath.Join(w.deps.Place.Home, "riposte.db"))
	if err != nil {
		t.Error(err)
		return
	}
	defer func() { _ = dashboard.Close() }()
	for ctx.Err() == nil {
		holds, err := dashboard.OpenHolds(ctx, w.deps.Now())
		if err != nil {
			t.Error(err)
			return
		}
		if len(holds) == 1 {
			if holds[0].Text != "Squash into main.\nDeploys to test." {
				t.Errorf("got the text %q", holds[0].Text)
			}
			if err := dashboard.Decide(ctx, holds[0].ID, decision, reason, w.deps.Now()); err != nil {
				t.Error(err)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestHoldTellsClaudeWhatToDo(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		role     string
		decision hold.Decision
		want     string
	}{
		"merge":   {"author", hold.Go, "GO " + wholeHead + "\nThe user gave the go-ahead in Riposte. Merge exactly this commit.\n"},
		"approve": {"reviewer", hold.Go, "GO " + wholeHead + "\nThe user gave the go-ahead in Riposte. Post the approval with exactly the text you passed.\n"},
		"not yet": {"author", hold.NotYet, "NOT YET\nThe user says: after the release\n"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w.pr = pull.PR{
				Ref: ref, State: pull.Open, Me: aiko, Author: jonas, Head: wholeHead, Base: "main", DefaultBranch: "main", Mergeable: pull.MergeableYes, Status: pull.StatusClean,
				Opinions: []pull.Review{{ID: 2, Author: mina, Verdict: pull.Approved}},
			}
			w.run(t, "state", link, "--role", test.role)
			go w.decide(t.Context(), t, test.decision, "after the release")
			code, out := w.run(t, "hold", link, "--role", test.role, "--head", wholeHead, "--text-file", w.note(t, "Squash into main.\r\nDeploys to \x1b[2Jtest.\n\n"))
			if code != cli.ExitFine || out != test.want {
				t.Errorf("ended with %d: %s", code, out)
			}
			_, history := w.run(t, "history", link)
			if !strings.Contains(history, "Claude asked for the go-ahead to") || !strings.Contains(history, "Aiko (aiko) ") {
				t.Errorf("got %s", history)
			}
		})
	}
}

func TestHoldOnSomethingThatIsNotReady(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	code, out := w.run(t, "hold", link, "--role", "author", "--head", wholeHead, "--text-file", w.note(t, "Squash."))
	if code != cli.ExitFine || !strings.HasPrefix(out, "STALE: it's not ready any more: it is a draft · ") || !strings.Contains(out, "\nMerge: blocked by: it is a draft") {
		t.Errorf("ended with %d: %s", code, out)
	}
}

func TestHoldRefusesWhatItCantShow(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	for name, test := range map[string]struct{ head, text, says string }{
		"a short commit": {"3f9c2ab", "Squash.", "--head needs the full ID"},
		"an empty text":  {wholeHead, " \n", "is empty"},
		"a huge text":    {wholeHead, strings.Repeat("x", 80_000), "too long"},
	} {
		code, out := w.run(t, "hold", link, "--role", "author", "--head", test.head, "--text-file", w.note(t, test.text))
		if code != cli.ExitUsage || !strings.Contains(out, test.says) {
			t.Errorf("%s: ended with %d: %s", name, code, out)
		}
	}
	if code, _ := w.run(t, "hold", link, "--role", "author", "--head", wholeHead, "--text-file", "/nowhere"); code != cli.ExitUsage {
		t.Errorf("a missing file ended with %d", code)
	}
}
