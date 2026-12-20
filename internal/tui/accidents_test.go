package tui_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/demo"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
)

func api(number int) pull.Ref { return pull.Ref{Owner: "acme", Repo: "api", Number: number} }

func asked(id int64, ref pull.Ref, text string) question.Question {
	return question.Question{ID: id, Ref: ref, Role: pull.Reviewer, Text: text, Options: []string{"Yes", "No"}, Asked: afternoon().Add(-10 * time.Minute)}
}

// newcomer puts another pull request on top of the list, with the next refresh.
func newcomer(a *app) {
	a.world.change = func(s *gather.State) {
		top := s.Snapshots[2]
		top.PR.Ref.Number, top.PR.Title = 170, "API-210 Brand new"
		top.PR.Requests = []pull.Request{{Of: top.PR.Me, At: afternoon().Add(-100 * time.Hour)}}
		s.Snapshots = append([]gather.Snapshot{top}, s.Snapshots...)
	}
}

// The letters of a sentence are also keys: "g" and then "y" would be a go-ahead.
func TestWritingNeverBecomesKeys(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*tui.Claude){
		"another commit": func(c *tui.Claude) { c.Holds[0].ID, c.Holds[0].Head = 2, "9ab41c0" },
		"given up":       func(c *tui.Claude) { c.Holds = nil },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open(t, 120, 42, nil, func(a *app) {
				a.press("n", "r")
				a.write("Not before the demo, it's ")
				a.world.asks = change
				a.pass(4 * time.Second)
				a.write("going live today, or next Friday")
				a.press("enter", "y")
				a.did()
				a.shows("Claude doesn't wait for this any more. Nothing was sent.", "Not before the demo")
				a.press("esc")
				a.hides("Nothing was sent")
			})
		})
	}
}

// Nobody has to press an arrow for the selection to be theirs.
func TestSelectionStaysWithoutTouchingIt(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) { *c = tui.Claude{} }
	}, func(a *app) {
		before := a.selected()
		newcomer(a)
		a.pass(61 * time.Second)
		a.shows("api#170")
		if got := a.selected(); got != before {
			t.Errorf("%s is selected, and not %s", got, before)
		}
		a.press("A")
		a.did("start attack " + before + " auto")
	})
}

func TestAnswerGoesToTheQuestionThatYouRead(t *testing.T) {
	t.Parallel()
	open(t, 80, 24, func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) {
			*c = tui.Claude{Questions: []question.Question{asked(1, api(121), "The first?"), asked(2, api(170), "The other?")}}
		}
	}, func(a *app) {
		a.tap("Rate limit")
		a.shows("The first?")
		newcomer(a)
		a.pass(61 * time.Second)
		a.shows("The first?")
		a.press("1")
		a.did(`answer api#121 answered "Yes"`)
	})
}

// twice taps the same place two times, as fast as a nervous finger.
func (a *app) twice(text string) {
	a.t.Helper()
	a.tap(text)
	a.send(tea.MouseClickMsg{X: a.tapped[0], Y: a.tapped[1], Button: tea.MouseLeft})
	a.pass(time.Millisecond)
}

func TestDoubleTapNeverConfirms(t *testing.T) {
	t.Parallel()
	for _, label := range []string{"Go ahead, merge", "Stop", "Not yet"} {
		t.Run(label, func(t *testing.T) {
			t.Parallel()
			open(t, 42, 40, nil, func(a *app) {
				a.tap("Tooltips for touch")
				for width := 38; width < 110; width += 3 {
					for height := 16; height < 46; height += 4 {
						a.pass(time.Second)
						a.send(tea.WindowSizeMsg{Width: width, Height: height})
						if !strings.Contains(a.text(), label) {
							continue // the details are next to the list
						}
						a.twice(label)
						if did := a.world.did(); len(did) > 0 {
							t.Fatalf("at %d by %d it did %v", width, height, did)
						}
						a.press("esc")
					}
				}
			})
		})
	}
}

// A dialog is as tall as what Claude wrote, so its buttons can be anywhere.
func TestDoubleTapWithAnyText(t *testing.T) {
	t.Parallel()
	text := ""
	open(t, 42, 40, func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) { c.Holds[0].Text = text }
	}, func(a *app) {
		a.tap("Tooltips for touch")
		for range 40 {
			text += "more and more words "
			a.pass(4 * time.Second)
			a.twice("Go ahead, merge")
			if did := a.world.did(); len(did) > 0 {
				t.Fatalf("with %d letters it did %v", len(text), did)
			}
			a.press("esc")
		}
	})
}

func TestDoubleTapAnswersOneQuestion(t *testing.T) {
	t.Parallel()
	answered := make(map[int64]bool)
	open(t, 42, 40, func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) {
			*c = tui.Claude{}
			for _, q := range []question.Question{asked(1, api(121), "The first?"), asked(2, api(121), "The second?")} {
				if !answered[q.ID] {
					c.Questions = append(c.Questions, q)
				}
			}
		}
	}, func(a *app) {
		a.tap("Rate limit")
		a.pass(time.Second)
		a.tap("Yes")
		answered[1] = true
		a.pass(150 * time.Millisecond)
		a.shows("The second?")
		a.click(a.tapped[0], a.tapped[1])
		a.did(`answer api#121 answered "Yes"`)
	})
}

// A message at the bottom moves the buttons up, right under the finger.
func TestTapWhileTheButtonsMove(t *testing.T) {
	t.Parallel()
	open(t, 42, 40, nil, func(a *app) {
		a.tap("Rate limit")
		a.pass(time.Second)
		a.shows("Attack, auto")
		a.tap("‹ Back")
		a.tap("Rate limit")
		a.pass(time.Second)
		y := 0
		for i, line := range a.lines() {
			if strings.Contains(line, " Attack ") && !strings.Contains(line, "auto") {
				y = i
			}
		}
		a.world.announce <- tui.Change{Mistake: errors.New("line 3: there's no setting \"teem\"")}
		a.pass(100 * time.Millisecond)
		a.shows("can't be used")
		a.click(20, y)
		a.did("start attack api#121 hold")
	})
}

// What isn't on the screen can't be meant.
func TestKeysOnlyForWhatYouSee(t *testing.T) {
	t.Parallel()
	for name, hide := range map[string]func(*app){
		"a team without pull requests": func(a *app) { a.press("1") },
		"nothing found":                func(a *app) { a.press("/"); a.write("zzz"); a.press("enter") },
		"too small":                    func(a *app) { a.send(tea.WindowSizeMsg{Width: 36, Height: 14}) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open(t, 80, 24, func(w *world, _ *tui.Options) {
				w.change = func(s *gather.State) { s.Snapshots = s.Snapshots[:1] }
			}, func(a *app) {
				hide(a)
				a.press("g", "y", "x", "y", "A", "o", "t", "enter")
				a.did()
			})
		})
	}
}

func TestTooSmallToWrite(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("n", "r", "a")
		a.send(tea.WindowSizeMsg{Width: 36, Height: 14})
		a.shows("Riposte needs 38 columns")
		a.press("q", "enter")
		a.did()
		a.send(tea.WindowSizeMsg{Width: 120, Height: 42})
		a.shows("› a")
		a.press("esc", "esc")
		a.send(tea.WindowSizeMsg{Width: 36, Height: 14})
		a.press("q")
		if !a.quit {
			t.Error("there has to be a way out")
		}
	})
}

func TestTabsInAnApproval(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) {
			c.Holds[0].Kind, c.Holds[0].Text = hold.Approve, "Tried it:\n"+strings.Repeat("\tok", 12)+" the end"
		}
	}, func(a *app) {
		a.press("g")
		a.shows("the end")
		a.hides("…")
	})
}

func TestSayingWhyNothingHappens(t *testing.T) {
	t.Parallel()
	for key, want := range map[string]string{
		"g": "Claude doesn't wait for a go-ahead on api#121.",
		"n": "Claude doesn't wait for a go-ahead on api#121.",
		"x": "Claude isn't running on api#121.",
		"t": "Claude isn't running on api#121.",
	} {
		open(t, 120, 42, nil, func(a *app) {
			a.press("down", key)
			a.shows(want)
		})
	}
	open(t, 120, 42, nil, func(a *app) {
		a.press("a")
		a.shows("Claude is already on design-kit#166.")
	})
}

// Where Claude finishes by itself, you can still ask it to wait for you.
func TestHoldingWhereTheTeamDoesNot(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(_ *world, o *tui.Options) { o.Settings.Teams[1].Finish = board.Auto }, func(a *app) {
		a.press("down")
		a.shows("A  Attack, auto", "a  Attack")
		a.press("a")
		a.did("start attack api#121 hold")
	})
}

func TestFindingByTaps(t *testing.T) {
	t.Parallel()
	open(t, 42, 40, nil, func(a *app) {
		a.tap("More")
		a.tap("Find")
		a.write("paint")
		a.tap("Done")
		a.shows("1 found", "Refresh")
		a.tap("1 found")
		a.shows("design-kit#166", "api#121")
	})
}

func TestDialogKnowsItsPullRequest(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("g")
		a.world.change = func(s *gather.State) { s.Snapshots = s.Snapshots[1:] }
		a.pass(61 * time.Second)
		a.shows("Merge design-kit#166 into main?", "KIT-205 Tooltips")
	})
}

// The approvals and checks of another commit would be a wrong reason to go ahead.
func TestFactsAreAboutTheSameCommit(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) { c.Holds[0].Head = "9ab41c0" }
	}, func(a *app) {
		a.world.slow = time.Second
		a.world.change = func(s *gather.State) { s.Snapshots[0].PR.Head = "9ab41c0" }
		a.press("g")
		a.shows("9ab41c0 · its approvals and checks aren't read yet")
		a.pass(2 * time.Second)
		a.shows("9ab41c0 · approved by Mina")
	})
}

// On a small screen everything has to be reachable, even if not at once.
func TestEverythingIsReachable(t *testing.T) {
	t.Parallel()
	open(t, 42, 16, nil, func(a *app) {
		a.press("enter")
		a.shows("Go ahead, merge", "Not yet", "Claude", "Browser", "Stop")
	})
	long := func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) {
			q := asked(1, api(121), "Which of these four?")
			q.Options = nil
			for i := range 4 {
				q.Options = append(q.Options, fmt.Sprintf("Option %d: %s", i+1, strings.Repeat("with a lot of words ", 7)))
			}
			*c = tui.Claude{Questions: []question.Question{q}}
		}
	}
	for _, size := range [][2]int{{80, 24}, {70, 16}, {120, 24}, {42, 24}} {
		open(t, size[0], size[1], long, func(a *app) {
			a.tap("Rate limit")
			a.press("enter")
			a.shows("Which of these four?", "Cancel")
			var seen strings.Builder
			for range 60 {
				seen.WriteString(a.text())
				a.press("down")
			}
			for i := range 4 {
				if want := fmt.Sprintf("Option %d", i+1); !strings.Contains(seen.String(), want) {
					t.Errorf("at %d by %d, %s is missing:\n%s", size[0], size[1], want, a.text())
				}
			}
		})
	}
}

func TestBackWhileWriting(t *testing.T) {
	t.Parallel()
	open(t, 42, 40, nil, func(a *app) {
		a.press("n")
		a.tap("In your own words")
		a.write("Ask Mina")
		a.tap("Back")
		a.shows("What should Claude wait for?", "In your own words")
		a.pass(time.Second)
		a.tap("In your own words")
		a.shows("› Ask Mina")
	})
}

// A refresh that's under way may have read before the news, so it happens again.
func TestNewsDuringARefresh(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.world.slow = 2 * time.Second
		a.world.refreshes()
		a.pass(time.Minute - 500*time.Millisecond)
		if got := a.world.refreshes(); got != 1 {
			t.Fatalf("refreshed %d times at first", got)
		}
		a.press("r")
		a.pass(5 * time.Second)
		if got := a.world.refreshes(); got != 1 {
			t.Errorf("refreshed %d times more", got)
		}
	})
}

// patient is a world where starting takes a while.
type patient struct {
	*demo.World
	started, finished chan struct{}
}

func (p *patient) Start(ctx context.Context, _ pull.PR, _ pull.Role, _ board.Finish) error {
	close(p.started)
	select {
	case <-time.After(300 * time.Millisecond):
		close(p.finished)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *patient) Claude(context.Context, tui.Claude) (tui.Claude, error) {
	return tui.Claude{Sessions: []session.Session{}}, nil
}

// Half a start would leave things behind, so it's finished even if you quit.
func TestQuittingFinishesWhatHasStarted(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	keyboard, keys := io.Pipe()
	defer func() { _ = keyboard.Close() }()
	w := &patient{World: demo.New(time.Now), started: make(chan struct{}), finished: make(chan struct{})}
	ended := make(chan error, 1)
	go func() {
		ended <- tui.Run(ctx, w, tui.Options{Settings: demo.Settings(time.UTC), Now: time.Now, Zone: time.UTC, In: keyboard, Out: io.Discard})
	}()
	for waiting := true; waiting; {
		go func() { _, _ = io.WriteString(keys, "a") }()
		select {
		case <-w.started:
			waiting = false
		case <-time.After(50 * time.Millisecond):
		}
	}
	cancel() // the terminal was closed
	if err := <-ended; !errors.Is(err, context.Canceled) {
		t.Errorf("ended with %v", err)
	}
	select {
	case <-w.finished:
	default:
		t.Error("it left in the middle of a start")
	}
}
