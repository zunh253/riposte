package tui_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/tui"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

func (w *world) WeekSoFar(ctx context.Context, of week.Week) (week.Numbers, weekly.State, error) {
	if w.stale {
		numbers, err := w.World.Week(ctx, of)
		return numbers, weekly.Aging, err
	}
	return w.World.WeekSoFar(ctx, of)
}

func (w *world) Week(ctx context.Context, of week.Week) (week.Numbers, error) {
	w.note("read %s", of)
	time.Sleep(w.slow)
	if w.offline != nil {
		return week.Numbers{}, w.offline
	}
	return w.World.Week(ctx, of)
}

func (w *world) WriteReport(ctx context.Context, of week.Week, list board.List) (weekly.Report, error) {
	w.note("write %s about %d", of, len(list.Rows))
	if w.offline != nil {
		return weekly.Report{}, w.offline
	}
	report, err := w.World.WriteReport(ctx, of, list)
	if w.reported != nil {
		w.reported(&report)
	}
	return report, err
}

func (w *world) Editor(path string) ([]string, error) {
	if w.editor == nil {
		return w.World.Editor(path)
	}
	return append(slices.Clone(w.editor), path), nil
}

func TestTheWeek(t *testing.T) {
	t.Parallel()
	open(t, 118, 44, nil, func(a *app) {
		a.press("w")
		a.shows("Week 51  14 – 20 December", "Merged", "so far", "WEB 3, API 2, KIT 1", "1 d 3 h   ███▇▆▆▆▅   faster", "Stuck", "api#121", "Waiting for you: Mina asks for a review, for 2 d 6 h", "‹ 50")
		a.hides("52 ›", "KIT-205", "Report ─")
		a.tap("‹ 50")
		a.shows("Week 50  7 – 13 December", "most in 8 weeks", "51 ›")
		a.hides("Stuck") // that's only known for now
		a.press("right", "right", "right")
		a.shows("Week 51")
		a.press("left", "left")
		a.shows("Week 49", "It needed you for 5 questions and 4 go-aheads")
		a.press("esc")
		a.shows("🤺 Riposte", "design-kit#166")
		if got := a.world.did(); !slices.Equal(got, []string{"read 2026-W51", "read 2026-W50", "read 2026-W51", "read 2026-W50", "read 2026-W49"}) {
			t.Errorf("%q", got)
		}
	})
}

func TestTheWeekKeepsOtherKeysAway(t *testing.T) {
	t.Parallel()
	open(t, 118, 44, nil, func(a *app) {
		a.press("w", "g", "a", "n", "x", "1", "/", "y")
		a.shows("Week 51")
		a.world.did()
		a.press("?")
		a.shows("The week, and its report")
		a.press("esc", "w")
		a.hides("Week 51")
		a.press("g")
		a.shows("Merge") // the dialog, so nothing got stuck
	})
}

func TestFromStuckToThePullRequest(t *testing.T) {
	t.Parallel()
	open(t, 42, 40, nil, func(a *app) {
		a.tap("Week")
		a.pass(time.Second)
		a.send(tea.MouseWheelMsg{X: 5, Y: 10, Button: tea.MouseWheelDown})
		a.tap("api#121")
		a.shows("‹ Back", "Rate limit the export endpoint")
		a.tap("‹ Back")
		a.shows("🤺 Riposte")
	})
}

func TestReadingTheWeekTakesTime(t *testing.T) {
	t.Parallel()
	open(t, 80, 30, nil, func(a *app) {
		a.world.slow = 10 * time.Second
		a.press("w")
		a.shows("Reading your weeks from GitHub")
		a.press("left") // it doesn't ask twice at the same time
		a.pass(10 * time.Second)
		a.shows("Week 50", "Reading your weeks")
		a.pass(10 * time.Second)
		a.shows("most in 8 weeks")
		a.hides("Reading")
		if got := a.world.did(); !slices.Equal(got, []string{"read 2026-W51", "read 2026-W50"}) {
			t.Errorf("%q", got)
		}
	})
}

func TestTheWeekWithoutGitHub(t *testing.T) {
	t.Parallel()
	for known, texts := range map[bool][]string{false: {"No connection."}, true: {"No connection.", "The newest changes are missing here.", "Merged"}} {
		open(t, 80, 30, func(w *world, _ *tui.Options) { w.stale = known }, func(a *app) {
			a.world.offline = errors.New("no connection")
			a.press("w")
			a.shows(texts...)
			a.hides("Reading")
			a.world.did()
			a.pass(time.Minute)
			if got := a.world.did(); len(got) > 0 {
				t.Errorf("it keeps asking: %q", got)
			}
		})
	}
}

func TestWritesTheReport(t *testing.T) {
	t.Parallel()
	open(t, 118, 44, nil, func(a *app) {
		a.press("w", "o")
		a.shows("There's no report about this week yet.")
		a.world.reported = func(r *weekly.Report) { r.Doubts = 2 }
		a.press("r")
		a.shows("Claude is writing.")
		a.hides("Write the report")
		a.press("r") // once is enough
		a.shows("The report is on its way.")
		a.pass(3 * time.Second)
		a.shows("The report about week 51 is ready.", "Written today at 15:02", "2 places are marked for you to check.", "reports/2026-W51.md", "Write it again")
		if got := a.world.did(); !slices.Equal(got, []string{"read 2026-W51", "write 2026-W51 about 6"}) {
			t.Errorf("%q", got)
		}
		a.press("o")
		a.shows("In the real world, the report would open in your editor now.")
	})
}

func TestReportWithoutClaudeOrGitHub(t *testing.T) {
	t.Parallel()
	open(t, 80, 40, nil, func(a *app) {
		a.press("w")
		a.world.reported = func(r *weekly.Report) { r.Plain = "claude isn't installed" }
		a.press("r")
		a.pass(3 * time.Second)
		a.shows("Claude couldn't be asked, so it has only the facts. Claude isn't installed.")
		a.world.offline = errors.New("no connection")
		a.press("r")
		a.shows("The report isn't written. No connection.", "Write it again")
	})
}

func TestQuittingWhileTheReportIsWritten(t *testing.T) {
	t.Parallel()
	open(t, 118, 44, nil, func(a *app) {
		a.press("w", "r", "q")
		if !a.quit {
			t.Error("q does nothing")
		}
		time.Sleep(3 * time.Second)
		synctest.Wait()
		if _, found, _ := a.world.Report(a.t.Context(), week.Week{Year: 2026, Number: 51}); !found {
			t.Error("the report is gone")
		}
	})
}

func TestOnFridayItsTimeForTheReport(t *testing.T) {
	t.Parallel()
	const offer = "It's time for this week's report"
	friday := func(_ *world, o *tui.Options) { o.Now = func() time.Time { return time.Now().Add(47 * time.Hour) } }
	open(t, 118, 44, nil, func(a *app) { a.hides(offer) })
	open(t, 118, 44, friday, func(a *app) {
		a.pass(2 * time.Second)
		a.shows(offer)
		a.tap(offer)
		a.shows("Week 51")
		a.press("esc")
		a.pass(time.Minute)
		a.hides(offer) // you know
	})
	open(t, 42, 40, friday, func(a *app) { // written somewhere else
		a.pass(2 * time.Second)
		a.shows(offer)
		if _, err := a.world.World.WriteReport(a.t.Context(), week.Week{Year: 2026, Number: 51}, board.List{}); err != nil {
			t.Fatal(err)
		}
		a.world.announce <- tui.Change{}
		a.pass(time.Second)
		a.hides(offer)
	})
}

func TestAlertsWhileYouLookAtTheWeek(t *testing.T) {
	t.Parallel()
	open(t, 118, 44, nil, func(a *app) {
		before := a.View().WindowTitle
		a.press("w")
		newcomer(a)
		a.pass(2 * time.Minute)
		during := a.View().WindowTitle
		a.press("esc")
		a.pass(2 * time.Second)
		if after := a.View().WindowTitle; during == before || after != before {
			t.Errorf("the tab said %q, then %q with someone new behind the week, and %q when you saw the list", before, during, after)
		}
	})
}
