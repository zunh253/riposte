package tui_test

import (
	"encoding/base64"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
	"github.com/zunh253/riposte/internal/week"
)

// told returns the status reports that went to the terminal since the last call, in words.
func (a *app) told() []string {
	var out []string
	for _, report := range regexp.MustCompile(`\x1b\]7501;([^\x07]*)\x07`).FindAllStringSubmatch(a.raw, -1) {
		fields := map[string]string{}
		for pair := range strings.SplitSeq(report[1], ":") {
			key, value, _ := strings.Cut(pair, "=")
			fields[key] = value
		}
		text, _ := base64.StdEncoding.DecodeString(fields["msg"])
		if fields["state"] != "" {
			out = append(out, strings.TrimSpace(fields["id"]+" "+fields["state"]+" "+string(text)))
		}
	}
	a.raw = ""
	return out
}

func (a *app) tells(want ...string) {
	a.t.Helper()
	if got := a.told(); strings.Join(got, "\n") != strings.Join(want, "\n") {
		a.t.Errorf("told the terminal %q, not %q", got, want)
	}
}

// away starts the dashboard and then goes to another window. It's a small one, because hours pass here.
func away(t *testing.T, prepare func(*world, *tui.Options), test func(*app)) {
	t.Helper()
	open(t, 42, 16, prepare, func(a *app) {
		a.send(tea.BlurMsg{})
		a.pass(time.Second)
		a.did()
		test(a)
	})
}

// asks lets Claude ask something on Jonas's pull request.
func asks(id int64, text string) func(*tui.Claude) {
	return func(c *tui.Claude) {
		c.Questions = append(c.Questions, question.Question{
			ID: id, Ref: api(121), Role: pull.Reviewer, Text: text, Options: []string{"Yes", "No"}, Asked: afternoon().Add(time.Duration(id) * time.Minute),
		})
	}
}

func merged(s *gather.State) {
	for i := range s.Snapshots {
		if s.Snapshots[i].PR.Ref.Number == 88 {
			s.Snapshots[i].PR.State, s.Snapshots[i].PR.MergedAt = pull.Merged, afternoon().Add(time.Second)
		}
	}
}

func TestThreeReasons(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		happens func(*app)
		want    string
	}{
		"a new pull request": {newcomer, "new shown played: New from Mina | api#170 Brand new"},
		"Claude asks":        {func(a *app) { a.world.asks = asks(7, "Is zero right?") }, "needed shown played: Claude asks about api#121 | Is zero right?"},
		"merged":             {func(a *app) { a.world.change = merged }, "merged shown played: Merged: web-app#88 | Faster first paint"},
		"a comment": {func(a *app) {
			a.world.change = func(s *gather.State) { s.Snapshots[0].PR.Comments = append(s.Snapshots[0].PR.Comments, pull.Comment{}) }
		}, ""},
		"your own": {func(a *app) {
			a.world.change = func(s *gather.State) {
				mine := s.Snapshots[0]
				mine.PR.Ref.Number, mine.PR.Title = 171, "KIT-220 Mine"
				s.Snapshots = append(s.Snapshots, mine)
			}
		}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			away(t, nil, func(a *app) {
				test.happens(a)
				a.pass(6 * time.Minute)
				if test.want == "" {
					a.did()
				} else {
					a.did(test.want)
				}
				a.tells() // this terminal doesn't announce anything itself
			})
		})
	}
}

// A terminal that announces status reports gets them, and then nothing else makes a noise.
func TestTerminalThatAnnounces(t *testing.T) {
	t.Parallel()
	capable := func(a *app) { a.send(tea.ProgramStatusSupportMsg{}) }
	away(t, nil, func(a *app) {
		capable(a)
		a.world.asks = asks(7, "Is zero right?")
		a.pass(10 * time.Second)
		a.tells("alert-1 blocked Claude asks about api#121: Is zero right?")

		newcomer(a)
		a.pass(6 * time.Minute)
		a.tells("alert-2 done New from Mina: api#170 Brand new")

		a.send(tea.FocusMsg{}) // you've seen what's new, but the question is still open
		a.pass(time.Second)
		a.tells("alert-2 clear")

		a.world.asks = nil
		a.pass(10 * time.Second)
		a.tells("alert-1 clear")
		a.did()

		a.send(tea.BlurMsg{})
		a.world.asks = asks(8, "And this?")
		a.pass(10 * time.Second)
		a.told()
		a.press("q")
		a.pass(time.Millisecond)
		a.tells("alert-3 clear")
		if !a.quit {
			t.Error("it's still open")
		}
	})
}

// Claude Code reports its own prompts to the terminal, at its own tab.
func TestPromptIsNotToldTwice(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		capable bool
		tab     string
		want    int
	}{"in a tab of Rex": {true, "block:1", 0}, "in the background": {true, "", 1}, "elsewhere": {false, "", 1}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			away(t, nil, func(a *app) {
				if test.capable {
					a.send(tea.ProgramStatusSupportMsg{})
				}
				a.world.asks = func(c *tui.Claude) {
					c.Sessions = append(c.Sessions, session.Session{
						Ref: api(121), Role: pull.Reviewer, Tab: test.tab, Doing: board.Asking, Since: afternoon(), Live: &session.Live{WaitingFor: "permission prompt"},
					})
				}
				a.pass(10 * time.Second)
				if got := len(a.told()) + len(a.world.did()); got != test.want {
					t.Errorf("it was told %d times", got)
				}
			})
		})
	}
}

func TestNothingWhileYouAreLooking(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.send(tea.FocusMsg{})
		a.pass(time.Second)
		a.world.asks = asks(7, "Is zero right?")
		newcomer(a)
		a.pass(5 * time.Minute)
		a.shows("Is zero right?", "Brand new")
		a.send(tea.BlurMsg{})
		a.pass(10 * time.Minute)
		a.did()
	})
}

// Some terminals don't say when you look at something else.
func TestTerminalThatSaysNothing(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(w *world, _ *tui.Options) { w.mute = true }, func(a *app) {
		a.pass(40 * time.Second)
		a.press("down")
		a.world.asks = asks(7, "Is zero right?")
		a.pass(40 * time.Second)
		a.did()
		a.pass(time.Minute)
		a.world.asks = asks(8, "And this?")
		a.pass(10 * time.Second)
		a.did("needed shown played: Claude asks about api#121 | And this?")
	})
}

func TestMarkOnTheTab(t *testing.T) {
	t.Parallel()
	title := func(a *app, want string) {
		a.t.Helper()
		if got := a.View().WindowTitle; got != want {
			a.t.Errorf("the tab is called %q, not %q", got, want)
		}
	}
	open(t, 120, 42, nil, func(a *app) {
		title(a, "🤺 (2) Riposte") // a hold and a question
		a.press("3")              // only one team is on the screen
		newcomer(a)
		a.pass(61 * time.Second)
		title(a, "🤺 (3) Riposte")
		a.press("0") // now you've seen the new one
		title(a, "🤺 (2) Riposte")
		a.world.asks = func(c *tui.Claude) { *c = tui.Claude{} }
		a.pass(5 * time.Second)
		title(a, "🤺 Riposte")
	})
	open(t, 120, 42, func(_ *world, o *tui.Options) { o.Settings = silent(o.Settings) }, func(a *app) { title(a, "(2) Riposte") })
}

func TestQuietHours(t *testing.T) {
	t.Parallel()
	away(t, func(_ *world, o *tui.Options) {
		o.Settings.Alerts.Quiet = week.Span{From: week.Clock(15 * time.Hour), To: week.Clock(15*time.Hour + 15*time.Minute)}
	}, func(a *app) {
		a.world.asks = func(c *tui.Claude) {
			asks(7, "Is zero right?")(c)
			c.Holds = append(c.Holds, hold.Hold{ID: 9, Ref: api(117), Kind: hold.Approve, Head: "abcdef1", Started: afternoon().Add(time.Minute)})
		}
		a.world.change = merged
		a.pass(12 * time.Minute)
		a.did()
		a.pass(2 * time.Minute) // until after a quarter past
		a.did("needed shown played: 2 pull requests need you | api#117, api#121")
	})
}

func TestAlertSwitches(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		notify, sound, capable bool
		want                   string
	}{
		"only shown":         {true, false, false, "needed shown: Claude asks about api#121 | Is zero right?"},
		"only played":        {false, true, false, "needed played: Claude asks about api#121 | Is zero right?"},
		"neither":            {false, false, false, ""},
		"off in Rex as well": {false, true, true, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			away(t, func(_ *world, o *tui.Options) {
				o.Settings.Alerts.Notify, o.Settings.Alerts.Sound = test.notify, test.sound
			}, func(a *app) {
				if test.capable {
					a.send(tea.ProgramStatusSupportMsg{})
				}
				a.world.asks = asks(7, "Is zero right?")
				a.pass(10 * time.Second)
				a.tells()
				if test.want == "" {
					a.did()
				} else {
					a.did(test.want)
				}
			})
		})
	}
}

// Over SSH, a notification would appear on a computer that you don't see.
func TestBellAsTheLastResort(t *testing.T) {
	t.Parallel()
	away(t, func(w *world, _ *tui.Options) { w.deaf = errors.New("no way to announce it") }, func(a *app) {
		a.raw = ""
		a.world.asks = asks(7, "Is zero right?")
		a.pass(10 * time.Second)
		if a.raw != "\a" {
			t.Errorf("wrote %q", a.raw)
		}
	})
}

// If Claude Code can't be asked for a while, its questions aren't gone, and they aren't new afterwards.
func TestHalfThePictureDecidesNothing(t *testing.T) {
	t.Parallel()
	away(t, nil, func(a *app) {
		a.world.asks = asks(7, "Is zero right?")
		a.pass(10 * time.Second)
		a.world.did()
		a.world.trouble, a.world.asks = errors.New("claude didn't answer"), func(c *tui.Claude) { *c = tui.Claude{} }
		a.pass(time.Minute)
		a.world.trouble, a.world.asks = nil, asks(7, "Is zero right?")
		a.pass(time.Minute)
		a.did()
	})
}

// Nobody is looking when the terminal brings it back.
func TestBackAfterARestart(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(_ *world, o *tui.Options) { o.Resumed = true }, func(a *app) {
		a.did("needed shown played: 2 pull requests need you, 3 are new, 7 were merged | design-kit#166, web-app#95, api#121, web-app#97, api#117, " +
			"api#109, web-app#94, design-kit#165, web-app#93, api#116, design-kit#164, api#115")
	})
}
