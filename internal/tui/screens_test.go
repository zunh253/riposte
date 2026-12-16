package tui_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/tui"
)

func TestScreens(t *testing.T) {
	t.Parallel()
	for name, size := range map[string][2]int{"wide": {120, 42}, "stacked": {80, 44}, "classic": {80, 24}, "phone": {42, 40}} {
		for state, keys := range map[string][]string{
			"list": nil, "details": {"down", "down", "enter", "esc", "enter"}, "go-ahead": {"g"}, "not-yet": {"n"}, "stop": {"x"}, "help": {"?"}, "find": {"/", "f", "o", "r"}, "week": {"w"},
		} {
			t.Run(name+" "+state, func(t *testing.T) {
				t.Parallel()
				open(t, size[0], size[1], nil, func(a *app) {
					a.press(keys...)
					a.picture(name + "-" + state)
				})
			})
		}
	}
}

func TestStates(t *testing.T) {
	t.Parallel()
	onlyWaiting := func(w *world, _ *tui.Options) {
		w.change = func(s *gather.State) { s.Snapshots = s.Snapshots[4:6] }
		w.asks = func(c *tui.Claude) { *c = tui.Claude{} }
	}
	nothing := func(w *world, _ *tui.Options) {
		w.change = func(s *gather.State) { s.Snapshots = nil }
		w.asks = func(c *tui.Claude) { *c = tui.Claude{} }
	}
	for name, test := range map[string]struct {
		prepare func(*world, *tui.Options)
		shows   []string
	}{
		"nothing to do":    {onlyWaiting, []string{"✨ Nobody's waiting for you.", "⏳ WAITING  2"}},
		"no pull requests": {nothing, []string{"No open pull requests."}},
		"never online":     {func(w *world, _ *tui.Options) { w.offline = errors.New("ask GitHub: no such host") }, []string{"offline since 15:02", "Ask GitHub: no such host."}},
		"signed out": {
			func(w *world, _ *tui.Options) { w.offline = pull.ErrSignedOut },
			[]string{"signed out", "GitHub refused the login: run `gh auth login`"},
		},
		"no Claude Code": {
			func(w *world, _ *tui.Options) { w.trouble = errors.New("claude isn't installed, or not in your PATH") },
			[]string{"Claude isn't installed, or not in your PATH.", "NEEDS YOU"},
		},
		"no emojis": {func(_ *world, o *tui.Options) { o.Settings = silent(o.Settings) }, []string{" NEEDS YOU  3", " Approved by Mina"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open(t, 120, 42, test.prepare, func(a *app) { a.shows(test.shows...) })
		})
	}
}

// Every line has to be exactly as wide as the window, or the layout falls apart. Emojis make that easy to get wrong.
func TestAnySize(t *testing.T) {
	t.Parallel()
	for state, keys := range map[string][]string{
		"list": nil, "question": {"down", "down", "enter"}, "go-ahead": {"g"}, "not yet": {"n"}, "writing": {"n", "r", "x"}, "help": {"?"}, "find": {"/", "a"}, "week": {"w"},
	} {
		t.Run(state, func(t *testing.T) {
			t.Parallel()
			open(t, 120, 42, nil, func(a *app) {
				a.press(keys...)
				for width := 20; width <= 210; width += 3 {
					for _, height := range []int{8, 16, 17, 23, 24, 30, 34, 41, 70} {
						a.send(tea.WindowSizeMsg{Width: width, Height: height})
						lines := strings.Split(a.View().Content, "\n")
						if len(lines) != height {
							t.Fatalf("%d×%d has %d lines", width, height, len(lines))
						}
						for i, line := range lines {
							if got := ansi.StringWidth(line); got != width {
								t.Fatalf("%d×%d: line %d is %d wide: %q", width, height, i, got, ansi.Strip(line))
							}
						}
						if width >= 38 && height >= 16 && state == "go-ahead" {
							a.shows("Merge design-kit#166 into main?", "Cancel")
						}
					}
				}
			})
		})
	}
}

func TestWhatItWaitsForIsNeverCut(t *testing.T) {
	t.Parallel()
	open(t, 42, 60, nil, func(a *app) {
		for width := 38; width <= 160; width += 7 {
			a.send(tea.WindowSizeMsg{Width: width, Height: 60})
			list := a.lines()
			if width >= 110 {
				for i, line := range list {
					list[i], _, _ = strings.Cut(line, "│")
				}
			}
			words := strings.Join(strings.Fields(strings.ReplaceAll(strings.Join(list, " "), "▌", " ")), " ")
			if !strings.Contains(words, "Claude asks: Months below 1 day: should the export round them up, or leave them out?") {
				t.Errorf("at %d columns, the question is cut:\n%s", width, a.text())
			}
		}
	})
}

func TestTooSmall(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("down")
		before := a.text()
		a.send(tea.WindowSizeMsg{Width: 30, Height: 42})
		a.shows("Riposte needs 38 columns and", "16 rows.")
		a.send(tea.WindowSizeMsg{Width: 120, Height: 42})
		if a.text() != before {
			t.Errorf("it didn't come back as it was:\n%s", a.text())
		}
	})
}

func TestFromDeskToPhone(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("down", "down")
		a.send(tea.WindowSizeMsg{Width: 42, Height: 30})
		if got := a.selected(); got != "web-app#95" {
			t.Errorf("%s is selected", got)
		}
	})
}

// Without colours, everything that a colour says has to be there as a word or a sign.
func TestColoursAddNothing(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.shows("▌  design-kit#166", "overdue, 3 d", "Mina", "you", "NEEDS YOU", "WITH CLAUDE")
		if got := a.View().Content; !strings.Contains(got, "\x1b[1;7;") && !regexp.MustCompile(`\x1b\[[0-9;]*\b7\b[0-9;]*m All 3 `).MatchString(got) {
			t.Error("the chosen team stands out by its colour only")
		}
	})
}

func TestLightAndDark(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		dark := a.View().Content
		a.send(tea.BackgroundColorMsg{Color: ansi.RGBColor{R: 255, G: 255, B: 255}})
		light := a.View().Content
		if dark == light || ansi.Strip(dark) != ansi.Strip(light) {
			t.Error("a light terminal should get other colours and the same words")
		}
	})
}

func TestHowFreshItIs(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.shows("up to date")
		a.world.offline = errors.New("no such host")
		a.pass(4 * time.Minute)
		a.shows("offline since 15:03", "No such host.", "NEEDS YOU  3")
		a.world.offline = nil
		a.pass(2 * time.Minute)
		a.shows("up to date")
		a.hides("offline", "No such host.")
	})
}

func TestOpensWithTheLastKnownList(t *testing.T) {
	t.Parallel()
	morning := func(w *world, _ *tui.Options) {
		w.known, _ = w.World.Refresh(t.Context(), gather.State{})
		w.known.At = afternoon().Add(-7 * time.Hour)
		w.slow = 2 * time.Second
	}
	open(t, 120, 42, morning, func(a *app) {
		a.shows("from today 08:02", "design-kit#166", "NEEDS YOU  3")
		a.pass(3 * time.Second)
		a.shows("up to date", "design-kit#166")
	})
}

// A pull request that moves to another group stands out for a moment, but not while the first list is still coming together.
func TestMovingStandsOut(t *testing.T) {
	t.Parallel()
	standsOut := func(a *app) bool {
		for line := range strings.SplitSeq(a.View().Content, "\n") {
			if at := strings.Index(line, "Tooltips"); at > 0 && strings.Contains(ansi.Strip(line), "design-kit#166") {
				return strings.Contains(line[max(0, strings.LastIndex(line[:at], "\x1b")):at], ";7;") // reversed
			}
		}
		return false
	}
	for _, motion := range []bool{true, false} {
		open(t, 120, 42, func(_ *world, o *tui.Options) { o.Settings.Look.Motion = motion }, func(a *app) {
			if standsOut(a) {
				t.Error("it stands out from the start")
			}
			a.press("g", "y")
			if standsOut(a) != motion {
				t.Errorf("with motion %v, it stands out: %v", motion, !motion)
			}
			a.pass(2 * time.Second)
			if standsOut(a) {
				t.Error("it still stands out")
			}
		})
	}
}
