package cli_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/tui"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

func report(t *testing.T, w *world, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(w.deps.Place.Data(), "reports", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestWeek(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	w.listed = listed()
	long := noon.Add(-7 * 24 * time.Hour)
	w.listed[1].Opened, w.listed[1].PushedAt, w.listed[1].Requests[0].At = long, long, long
	w.draft = "## Shipped\n\nThe rates are cached, which saves 40 requests: [api#109](https://github.com/acme/api/pull/109)."
	code, out := w.run(t, "week")
	if code != cli.ExitFine || !strings.Contains(out, "Writing the report about week 51, 14 – 20 December…") ||
		!strings.Contains(out, "2026-W51.md") || !strings.Contains(out, "One place is marked for you to check.") {
		t.Errorf("got %d %s", code, out)
	}
	if text := report(t, w, "2026-W51.md"); !strings.Contains(text, "saves 40 **(check this)** requests") || !strings.Contains(text, "Merged: 1") {
		t.Error(text)
	}
	for _, want := range []string{"Merged on Monday, after 2 h", "## Next", "Ready to merge", "## Stuck", "[api#121](https://github.com/acme/api/pull/121)"} {
		if !strings.Contains(w.facts, want) {
			t.Errorf("%q is missing in the facts:\n%s", want, w.facts)
		}
	}

	w.penErr = errors.New("no connection")
	if code, out := w.run(t, "week", "2026-W50"); code != cli.ExitFine || !strings.Contains(out, "only the facts, because Claude couldn't be asked: no connection.") {
		t.Errorf("without Claude: %d %s", code, out)
	}
	if text := report(t, w, "2026-W50.md"); !strings.Contains(text, "Nothing was merged.") {
		t.Error(text)
	}
}

func TestWeekThatIsNone(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	for text, want := range map[string]string{"last": "no week", "2026-W52": "still to come", "2025-W01": "too long ago"} {
		if code, out := w.run(t, "week", text); code != cli.ExitUsage || !strings.Contains(out, want) {
			t.Errorf("%s: got %d %s", text, code, out)
		}
	}
}

func TestTheWeekInTheDashboard(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	w.draft = "## Shipped\n\n[api#109](https://github.com/acme/api/pull/109) caches the rates."
	this := week.Week{Year: 2026, Number: 51}
	w.dashboard(t, func(ctx context.Context, backend tui.Backend, _ tui.Options) {
		if _, state, err := backend.WeekSoFar(ctx, this); err != nil || state != weekly.Unread {
			t.Errorf("before: %v, %v", state, err)
		}
		if n, err := backend.Week(ctx, this); err != nil || n.Merged.Now().Of != 1 {
			t.Errorf("got %v, %v", n.Merged, err)
		}
		if n, state, err := backend.WeekSoFar(ctx, this); err != nil || state != weekly.Current || n.Merged.Now().Of != 1 {
			t.Errorf("afterwards: %v, %v, %v", n.Merged, state, err)
		}
		if _, found, err := backend.Report(ctx, this); err != nil || found {
			t.Errorf("there's a report already: %v", err)
		}
		written, err := backend.WriteReport(ctx, this, board.List{})
		if err != nil || written.Doubts != 0 {
			t.Errorf("wrote %+v, %v", written, err)
		}
		if found, ok, err := backend.Report(ctx, this); err != nil || !ok || found.Path != written.Path {
			t.Errorf("found %+v, %v", found, err)
		}
		if command, err := backend.Editor(written.Path); err != nil || command[1] != written.Path {
			t.Errorf("%q, %v", command, err)
		}
	})
}
