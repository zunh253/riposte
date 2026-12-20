package tui_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/demo"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
)

func TestMoving(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		for _, step := range []struct{ key, want string }{
			{"up", "design-kit#166"},
			{"down", "api#121"},
			{"j", "web-app#95"},
			{"j", "web-app#97"},
			{"k", "web-app#95"},
			{"j", "web-app#97"},
			{"j", "api#117"},
			{"j", "web-app#88"},
			{"j", "web-app#85"},
			{"j", "api#109"}, // and on to what's done
			{"j", "web-app#94"},
			{"j", "design-kit#165"},
			{"j", "web-app#93"},
			{"j", "api#116"},
			{"j", "api#116"},
			{"m", "api#116"},
			{"j", "design-kit#164"},
			{"j", "api#115"},
			{"j", "api#115"},
			{"m", "api#116"},
			{"k", "web-app#93"},
		} {
			a.press(step.key)
			if got := a.selected(); got != step.want {
				t.Fatalf("after %s, %s is selected, not %s", step.key, got, step.want)
			}
		}
	})
}

func TestGoAhead(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("g")
		a.shows("Merge design-kit#166 into main?", "3f9c2ab · approved by Mina · 12 checks passed", "Merging deploys to the test site.")
		a.did()
		for _, key := range []string{"enter", "g", "n", "q", " "} {
			a.press(key)
		}
		a.did()
		a.press("y")
		a.did(`decide design-kit#166 go ""`)
		a.shows("🚀 Go. Claude merges design-kit#166 now.", "With Claude  2")
		a.pass(10 * time.Second)
		a.shows("Done today  8", "design-kit#166    15:02")
		if got := a.selected(); got != "web-app#97" { // its neighbour, and not what's done
			t.Errorf("%s is selected", got)
		}
	})
}

// Enter is pressed without thinking, so it never gives the go-ahead.
func TestEnterNeverGoesAhead(t *testing.T) {
	t.Parallel()
	for _, size := range [][2]int{{120, 42}, {80, 44}, {80, 24}, {42, 40}} {
		open(t, size[0], size[1], nil, func(a *app) {
			a.press("enter", "enter", "enter", "enter")
			for _, did := range a.world.did() {
				if strings.HasPrefix(did, "decide") {
					t.Errorf("at %d columns, Enter decided something: %s", size[0], did)
				}
			}
		})
	}
}

func TestGoAheadForAnUpdate(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("j", "j", "j", "f")
		a.did("start fleche web-app#97 hold")
		a.shows("🚀 Flèche is starting on web-app#97.")
		a.pass(40 * time.Second)
		a.shows("Ready to approve and merge 3f9c2ab", "A patch release with two bug fixes", "g  Go ahead, approve and merge")
		a.press("g")
		a.shows("Approve web-app#97 and merge it into main?", "Then: squash")
		a.press("y")
		a.did(`decide web-app#97 go ""`)
		a.shows("🚀 Go. Claude approves and merges web-app#97 now.")
		a.pass(10 * time.Second)
		a.shows("Done today  8", "web-app#97    15:02")
	})
}

func TestGoAheadForAnApproval(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("down", "a")
		a.did("start attack api#121 hold")
		a.shows("🚀 Attack is starting on api#121.")
		a.pass(40 * time.Second)
		a.shows("Ready to approve", "g  Go ahead, approve")
		a.press("g")
		a.shows("Approve api#121?", "I tried it with an empty list")
		a.press("y")
		a.did(`decide api#121 go ""`)
	})
}

func TestNotYet(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		do   func(*app)
		want string
	}{
		"a ready-made reason": {func(a *app) { a.press("n", "2") }, `decide design-kit#166 not-yet "After the release"`},
		"clicked":             {func(a *app) { a.tap("Not yet"); a.tap("I want to look first") }, `decide design-kit#166 not-yet "I want to look first"`},
		"own words": {func(a *app) {
			a.press("n", "r", "enter") // an empty answer isn't sent
			a.write("Ask Mina furst")
			a.press("left", "left", "left", "backspace", "i", "enter")
		}, `decide design-kit#166 not-yet "Ask Mina first"`},
		"pasted": {func(a *app) {
			a.press("n", "r")
			a.send(tea.PasteMsg{Content: "Wait\nfor \x1b[31mKIT-206"})
			a.press("enter")
		}, `decide design-kit#166 not-yet "Wait for KIT-206"`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open(t, 120, 42, nil, func(a *app) {
				test.do(a)
				a.did(test.want)
				a.shows("Sent back. Claude goes on with design-kit#166.")
			})
		})
	}
}

func TestAnswering(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		size [2]int
		do   func(*app)
		want string
	}{
		"in the dialog":        {[2]int{120, 42}, func(a *app) { a.press("enter", "1") }, `answer web-app#95 answered "Round them up"`},
		"with a click":         {[2]int{120, 42}, func(a *app) { a.tap("Leave them out") }, `answer web-app#95 answered "Leave them out"`},
		"left to Claude":       {[2]int{120, 42}, func(a *app) { a.press("enter", "l") }, `answer web-app#95 left ""`},
		"in own words":         {[2]int{120, 42}, func(a *app) { a.press("enter", "r"); a.write("Ask Jonas"); a.press("enter") }, `answer web-app#95 answered "Ask Jonas"`},
		"own words by a click": {[2]int{120, 42}, func(a *app) { a.tap("Reply in your own words"); a.write("Both"); a.tap("Send") }, `answer web-app#95 answered "Both"`},
		"on its own screen":    {[2]int{80, 24}, func(a *app) { a.press("enter", "2") }, `answer web-app#95 answered "Leave them out"`},
		"on a phone":           {[2]int{42, 40}, func(a *app) { a.tap("Mark months"); a.tap("Round them up") }, `answer web-app#95 answered "Round them up"`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open(t, test.size[0], test.size[1], nil, func(a *app) {
				a.press("down", "down")
				test.do(a)
				a.did(test.want)
				a.hides("Claude asks")
			})
		})
	}
}

// Next to the list, the numbers belong to the teams, and the answers don't pretend otherwise.
func TestNumbersChooseATeam(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("down", "down")
		a.hides("1    Round them up")
		a.press("2")
		a.did()
		a.shows("api#121", "api#117", "All 4", "WEB 2", "KIT 1")
		a.hides("web-app#95", "design-kit#166")
		a.press("9", "0")
		a.shows("web-app#95", "design-kit#166")
		a.tap("KIT 1")
		a.hides("web-app#95")
		a.shows("design-kit#166")
	})
}

func TestStarting(t *testing.T) {
	t.Parallel()
	team := func(_ *world, o *tui.Options) { o.Settings.Teams[0].Finish = board.Auto }
	for name, test := range map[string]struct {
		prepare func(*world, *tui.Options)
		keys    []string
		want    []string
	}{
		"a teammate's":                {nil, []string{"down", "a"}, []string{"start attack api#121 hold"}},
		"the other key works too":     {nil, []string{"down", "d"}, []string{"start attack api#121 hold"}},
		"your own, by Enter":          {nil, []string{"j", "j", "j", "j", "j", "enter"}, []string{"start defend web-app#88 hold"}},
		"by itself to the end":        {nil, []string{"j", "j", "j", "j", "j", "D"}, []string{"start defend web-app#88 auto"}},
		"the team decides":            {team, []string{"j", "j", "j", "j", "j", "enter"}, []string{"start defend web-app#88 auto"}},
		"not twice":                   {nil, []string{"j", "j", "j", "j", "a", "A", "d", "f"}, nil},
		"an update, by Enter":         {nil, []string{"j", "j", "j", "enter"}, []string{"start fleche web-app#97 hold"}},
		"an update, by its key":       {nil, []string{"j", "j", "j", "f"}, []string{"start fleche web-app#97 hold"}},
		"an update, by itself":        {nil, []string{"j", "j", "j", "F"}, []string{"start fleche web-app#97 auto"}},
		"an update, by the team":      {team, []string{"j", "j", "j", "enter"}, []string{"start fleche web-app#97 auto"}},
		"an update, attacked":         {nil, []string{"j", "j", "j", "a"}, []string{"start attack web-app#97 hold"}},
		"an update isn't defended":    {nil, []string{"j", "j", "j", "D"}, []string{"start attack web-app#97 auto"}},
		"no flèche for a person":      {nil, []string{"down", "f", "F"}, nil},
		"not while it waits":          {nil, []string{"a", "d"}, nil},
		"no going ahead without hold": {nil, []string{"down", "g", "n", "y", "x", "t"}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open(t, 120, 42, test.prepare, func(a *app) {
				a.press(test.keys...)
				a.did(test.want...)
			})
		})
	}
}

func TestStopping(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("x")
		a.shows("Stop Claude on design-kit#166?", "The conversation stays")
		a.press("enter", "esc")
		a.did()
		a.press("x", "y")
		a.did("stop design-kit#166")
		a.shows("Claude is stopped on design-kit#166.")
	})
}

func TestGoingToClaude(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(w *world, _ *tui.Options) {
		w.step.Advice = "Open the Rex session \"acme\".\nIts tab is in front there."
	}, func(a *app) {
		a.press("enter")
		a.did("show design-kit#166")
		a.shows(`Open the Rex session "acme". Its tab is in front there.`)
		a.pass(7 * time.Second)
		a.hides("Open the Rex session")
	})
}

func TestBrowsing(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("o")
		a.did("browse https://github.com/acme/design-kit/pull/166")
		if !strings.Contains(a.View().Content, "\x1b]8;;https://github.com/acme/design-kit/pull/166") {
			t.Error("the details should have a link")
		}
	})
}

// A phone has no keyboard, so everything has to work with taps alone.
func TestOnlyTaps(t *testing.T) {
	t.Parallel()
	open(t, 42, 40, nil, func(a *app) {
		a.tap("Tooltips for touch")
		a.shows("‹ Back", "Go ahead, merge")
		a.tap("Not yet")
		a.tap("Wait for me")
		a.did(`decide design-kit#166 not-yet "Wait for me"`)
		a.tap("‹ Back")
		a.tap("Rate limit the export")
		a.tap("Attack")
		a.did("start attack api#121 hold")
		a.pass(40 * time.Second)
		a.tap("Go ahead, approve")
		a.tap("Cancel")
		a.did()
		a.tap("Go ahead, approve")
		a.tap("│               Approve")
		a.did(`decide api#121 go ""`)
		a.tap("‹ Back")
		a.pass(7 * time.Second) // until the message is gone
		a.tap("More")
		a.tap("Find")
		a.write("paint")
		a.press("enter")
		a.tap("Faster first paint")
		a.tap("Browser")
		a.did("browse https://github.com/acme/web-app/pull/88")
	})
}

func TestScrollingByTaps(t *testing.T) {
	t.Parallel()
	open(t, 42, 24, nil, func(a *app) {
		a.hides("Done today")
		for range 5 {
			if strings.Contains(a.text(), "▼ more") {
				a.tap("▼ more")
			}
		}
		a.shows("Deleting an import", "▲ more")
		a.press("down") // moving brings the selection back
		a.shows("▌ Rate limit")
		a.hides("Done today")
	})
}

func TestScrollingWithAWheel(t *testing.T) {
	t.Parallel()
	open(t, 120, 24, nil, func(a *app) {
		wheel := func(x int, button tea.MouseButton) {
			a.send(tea.MouseWheelMsg{X: x, Y: 10, Button: button})
			a.pass(time.Millisecond)
		}
		for range 10 {
			wheel(10, tea.MouseWheelDown)
		}
		a.shows("Done today", "Approved by Mina")
		for range 10 {
			wheel(100, tea.MouseWheelDown)
		}
		a.shows("Done today", "You opened it")
		for range 20 {
			wheel(10, tea.MouseWheelUp)
			wheel(100, tea.MouseWheelUp)
		}
		a.shows("Needs you", "KIT-205 Tooltips")
	})
}

func TestFromTeamToTeam(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.shows("← → Team")
		for _, step := range []struct{ key, shows, hides string }{
			{"right", "web-app#95", "api#121"},
			{"tab", "api#121", "web-app#95"},
			{"right", "design-kit#166", "api#121"},
			{"right", "web-app#95", ""}, // all of them again
			{"left", "design-kit#166", "web-app#95"},
			{"left", "api#117", "design-kit#166"},
		} {
			a.press(step.key)
			a.shows(step.shows)
			if step.hides != "" {
				a.hides(step.hides)
			}
		}
		a.press("w", "right", "tab", "esc") // there it's about weeks
		a.shows("api#117")
		a.hides("design-kit#166")
		a.tap("Team")
		a.shows("design-kit#166")
	})
	open(t, 120, 42, func(_ *world, o *tui.Options) { o.Settings.Teams = o.Settings.Teams[:1] }, func(a *app) {
		a.hides("Team")
		a.press("right")
		a.shows("design-kit#166")
	})
}

func TestOnlyTheNewestOfToday(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		width int
		more  func(*app)
	}{
		"key":   {120, func(a *app) { a.press("m") }},
		"click": {120, func(a *app) { a.tap("Show") }},
		"phone": {42, func(a *app) { a.tap("Show") }},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open(t, test.width, 80, nil, func(a *app) {
				a.shows("Done today  7", "Deleting an import", "Show 2 more")
				a.hides("Help texts work")
				test.more(a)
				a.shows("Help texts work", "List workspaces", "Show fewer")
				test.more(a)
				a.shows("Show 2 more")
				a.hides("Help texts work")
			})
		})
	}
	open(t, 120, 60, nil, func(a *app) { // few of them need nothing to press
		a.press("3")
		a.shows("Done today  2", "Help texts work")
		a.hides("Show")
	})
}

func TestLookingBack(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.tap("Cache the exchange")
		if got := a.selected(); got != "api#109" {
			t.Fatalf("%s is selected", got)
		}
		a.shows("API-377 Cache", "✓ Merged   at 14:22 by you, after 1 round", "Approved by Mina", "You merged it", "You gave the go-ahead", "Claude asked for the go-ahead", "You opened it")
		a.hides("Go ahead,", "Attack", "Defend", "x  Stop")
		for _, key := range []string{"g", "n", "a", "d", "A", "D"} {
			a.press(key)
			a.shows("api#109 is merged already.")
			a.press("esc")
		}
		a.press("x")
		a.shows("Claude isn't running on api#109.")
		a.did()
		a.press("o", "enter")
		a.did("browse https://github.com/acme/api/pull/109", "browse https://github.com/acme/api/pull/109")

		a.press("down")
		a.shows("WEB-305", "○ Review   No approval")
		a.hides("No decision yet")
	})
}

func TestLookingBackOnAPhone(t *testing.T) {
	t.Parallel()
	open(t, 42, 60, nil, func(a *app) {
		a.tap("api#109") // the second line
		a.shows("‹ Back", "API-377 Cache", "You merged it")
		a.hides("Remember the chosen")
		a.tap("Browser")
		a.did("browse https://github.com/acme/api/pull/109")
		a.tap("‹ Back")
		a.shows("▌ Cache the exchange", "Remember the chosen")
	})
}

// A session stays a little longer than the pull request, to write its report.
func TestLookingBackWhileClaudeIsStillThere(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) {
			ref := pull.Ref{Owner: "acme", Repo: "api", Number: 109}
			c.Sessions = append(c.Sessions, session.Session{Ref: ref, Role: pull.Author, Doing: board.Working, Since: afternoon()})
			c.Holds = append(c.Holds, hold.Hold{ID: 9, Ref: ref, Kind: hold.Merge, Head: "3f9c2ab", Started: afternoon()})
		}
		w.change = func(s *gather.State) {
			i := slices.IndexFunc(s.Snapshots, func(s gather.Snapshot) bool { return s.PR.Ref.Number == 109 })
			s.Snapshots[i].PR.Checks = []pull.Check{{Name: "Nightly", Result: pull.Running}}
		}
	}, func(a *app) {
		a.tap("Cache the exchange")
		a.shows("Claude is working", "o  Browser", "t  Claude", "x  Stop")
		a.hides("Ready to merge 3f9c2ab", "Go ahead,", "still running")
		a.press("g")
		a.shows("api#109 is merged already.")
		a.press("t", "x")
		a.did("show api#109")
		a.shows("Stop Claude")
	})
}

// merge makes one more pull request done today, or one of those that are open.
func merge(a *app, number int) {
	a.world.change = func(s *gather.State) {
		i := slices.IndexFunc(s.Snapshots, func(s gather.Snapshot) bool { return s.PR.Ref.Number == number })
		if i < 0 {
			s.Snapshots = append(s.Snapshots, s.Snapshots[0])
			i = len(s.Snapshots) - 1
			s.Snapshots[i].PR.Ref.Number = number
		}
		s.Snapshots[i].PR.State, s.Snapshots[i].PR.MergedAt = pull.Merged, afternoon()
	}
}

// What you read doesn't slip out of the list when others follow.
func TestWhatYouLookBackAtStays(t *testing.T) {
	t.Parallel()
	open(t, 120, 60, nil, func(a *app) {
		a.tap("Deleting an import") // the fifth
		merge(a, 170)
		a.press("r")
		a.pass(time.Second)
		a.shows("design-kit#170", "Done today  8", "Show 2 more")
		if got := a.selected(); got != "api#116" {
			t.Errorf("%s is selected", got)
		}
		a.press("k")
		a.shows("Show 3 more")
		a.hides("Deleting an import")

		a.press("/")
		a.write("paint")
		a.press("enter")
		if got := a.selected(); got != "web-app#88" {
			t.Errorf("%s is selected while finding", got)
		}
	})
	almostMidnight := func(_ *world, o *tui.Options) {
		o.Settings = demo.Settings(time.FixedZone("", int((8*time.Hour + 50*time.Minute).Seconds())))
	}
	open(t, 120, 60, almostMidnight, func(a *app) {
		a.tap("Remember the chosen")
		a.pass(10 * time.Minute) // a new day
		a.hides("Done today")
		if got := a.selected(); got != "web-app#85" {
			t.Errorf("%s is selected the next day", got)
		}
	})
}

// The dashboard never goes there by itself, so the next one that needs you is selected as soon as it comes.
func TestNothingDoneIsSelectedForYou(t *testing.T) {
	t.Parallel()
	only := func(numbers ...int) func(*gather.State) {
		return func(s *gather.State) {
			s.Snapshots = slices.DeleteFunc(s.Snapshots, func(s gather.Snapshot) bool { return !slices.Contains(numbers, s.PR.Ref.Number) })
		}
	}
	nobody := func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) { *c = tui.Claude{} }
		w.change = only(121, 109)
	}
	open(t, 120, 42, nobody, func(a *app) {
		if got := a.selected(); got != "api#121" {
			t.Fatalf("%s is selected", got)
		}
		a.world.change = func(s *gather.State) {
			only(121, 109)(s)
			for i := range s.Snapshots {
				s.Snapshots[i].PR.State, s.Snapshots[i].PR.MergedAt = pull.Merged, afternoon()
			}
		}
		a.press("r")
		a.pass(time.Second)
		a.shows("No open pull requests.", "Done today  2")
		if got := a.selected(); got != "" {
			t.Errorf("%s is selected", got)
		}
		a.press("o", "g", "enter")
		a.did()
		a.world.change = only(95, 121, 109)
		a.press("r")
		a.pass(time.Second)
		if got := a.selected(); got != "web-app#95" && got != "api#121" {
			t.Errorf("%q is selected", got)
		}
	})
	open(t, 120, 42, func(w *world, o *tui.Options) {
		nobody(w, o)
		w.change = only(109)
	}, func(a *app) {
		if got := a.selected(); got != "" {
			t.Errorf("%s is selected", got)
		}
		a.press("down")
		if got := a.selected(); got != "api#109" {
			t.Errorf("%q is selected after going down", got)
		}
	})
}

func TestFinding(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("/")
		a.write("aiko")
		a.shows("api#117", "web-app#88", "Find: aiko")
		a.hides("design-kit#166", "Done today")
		a.press("enter", "down")
		a.shows("2 found, esc shows all")
		if got := a.selected(); got != "web-app#88" {
			t.Errorf("%s is selected", got)
		}
		a.press("esc")
		a.shows("design-kit#166", "Done today")
		a.press("/")
		a.write("zzz")
		a.shows("Nothing found.")
		a.press("esc")
	})
}

// quick adds a pull request that goes to the top of the list.
func quick(a *app) {
	a.world.change = func(s *gather.State) {
		top := s.Snapshots[0]
		top.PR.Ref.Number, top.PR.Title = 170, "KIT-210 Brand new"
		top.PR.Me, top.PR.Author = pull.Person{Login: "robin"}, pull.Person{Login: "aiko", Name: "Aiko"}
		s.Snapshots = append([]gather.Snapshot{top}, s.Snapshots...)
	}
	a.world.asks = func(c *tui.Claude) {
		ref := pull.Ref{Owner: "acme", Repo: "design-kit", Number: 170}
		since := afternoon().Add(-time.Hour)
		c.Holds = append(c.Holds, hold.Hold{ID: 9, Ref: ref, Kind: hold.Approve, Head: "abcdef1", Started: since})
		c.Sessions = append(c.Sessions, session.Session{Ref: ref, Role: pull.Reviewer, Doing: board.Holding, Since: since})
	}
}

// When the order changes, the selection stays where it was, so a key never hits something else.
func TestSelectionStaysOnThePullRequest(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("down")
		if got := a.selected(); got != "api#121" {
			t.Fatalf("%s is selected", got)
		}
		quick(a)
		a.pass(2 * time.Minute)
		a.shows("design-kit#170")
		if got := a.selected(); got != "api#121" {
			t.Errorf("%s is selected now", got)
		}
		a.press("a")
		a.did("start attack api#121 hold")
	})
}

// A finger is slower than the list. Right after the order changed, a tap is for what was there before.
func TestTapJustAfterTheOrderChanged(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		after time.Duration
		want  string
	}{"at once": {0, "design-kit#166"}, "later": {time.Second, "design-kit#170"}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			open(t, 120, 42, nil, func(a *app) {
				a.press("down", "down", "down")
				quick(a)
				a.press("r")
				a.pass(test.after)
				a.click(10, 6)
				if got := a.selected(); got != test.want {
					t.Errorf("%s is selected:\n%s", got, a.text())
				}
			})
		})
	}
}

// It doesn't close by itself, or the next key would do something else.
func TestDialogSaysWhenItsReasonIsGone(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("g")
		a.shows("Merge design-kit#166")
		a.world.asks = func(c *tui.Claude) { c.Holds = nil }
		a.pass(5 * time.Second)
		a.shows("Claude doesn't wait for this any more.")
		a.hides("y  Merge")
		a.press("y", "enter")
		a.did()
		a.press("esc")
		a.hides("Claude doesn't wait for this any more.")
	})
}

func TestRefreshing(t *testing.T) {
	t.Parallel()
	open(t, 42, 16, nil, func(a *app) {
		a.world.refreshes()
		a.pass(10 * time.Minute)
		if got := a.world.refreshes(); got < 9 || got > 11 {
			t.Errorf("refreshed %d times in 10 minutes", got)
		}
		a.send(tea.BlurMsg{})
		a.pass(time.Minute) // one may be due already
		a.world.refreshes()
		a.pass(30 * time.Minute)
		if got := a.world.refreshes(); got < 5 || got > 7 {
			t.Errorf("refreshed %d times in half an hour without focus", got)
		}
		a.send(tea.FocusMsg{})
		a.pass(time.Millisecond)
		if got := a.world.refreshes(); got != 1 {
			t.Errorf("refreshed %d times on coming back", got)
		}
		a.press("r")
		if got := a.world.refreshes(); got != 1 {
			t.Errorf("refreshed %d times on request", got)
		}
	})
}

func TestConfigurationChanges(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("3")
		settings := silent(demo.Settings(time.UTC))
		settings.Teams = settings.Teams[:2]
		settings.Keys = config.DefaultKeys()
		settings.Keys["browser"] = []string{"b"}
		a.world.announce <- tui.Change{Settings: &settings}
		a.pass(time.Millisecond)
		a.shows("The configuration changed.", "web-app#95", "b  Browser")
		a.hides("🔔", "KIT 1")
		a.press("o", "b")
		a.did("browse https://github.com/acme/design-kit/pull/166")

		a.world.announce <- tui.Change{Mistake: errors.New("line 3: there's no setting \"teem\"")}
		a.pass(time.Millisecond)
		a.shows("The new configuration can't be used, so the old one stays. Line 3: there's no setting \"teem\".")
	})
}

// finishing changes who finishes by itself while the dashboard is open.
func (a *app) finishing(keys ...string) {
	a.t.Helper()
	settings := demo.Settings(time.UTC)
	for i, team := range settings.Teams {
		if slices.Contains(keys, team.Key) {
			settings.Teams[i].Finish = board.Auto
		}
	}
	a.changes(settings)
}

func (a *app) changes(settings config.Config) {
	a.t.Helper()
	a.world.announce <- tui.Change{Settings: &settings}
	a.pass(time.Millisecond)
}

const unasked = "Claude now merges and approves by itself for "

// An instruction to Claude can't prevent that somebody changes the file. So whoever did it, you have to see when Claude
// stops asking, also when you were away and more happened since.
func TestSaysUntilYouveSeenItThatClaudeStopsAsking(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.finishing("API")
		a.shows(unasked+"API.", "The configuration changed.")
		a.finishing("API")
		a.shows(unasked + "API.")
		a.finishing("WEB", "API")
		a.shows(unasked + "WEB and API.")
		a.world.announce <- tui.Change{Mistake: errors.New("line 3: typo")}
		a.pass(time.Hour)
		a.shows(unasked+"WEB and API.", "esc  OK")

		a.press("/")
		a.shows(unasked + "WEB and API.")
		a.press("esc", "w")
		a.shows(unasked+"WEB and API.", "esc  Back")
		a.hides("esc  OK")
		a.press("esc", "?", "esc")
		a.shows(unasked+"WEB and API.", "esc  OK")

		a.finishing("WEB") // what isn't true any more doesn't have to be confirmed
		a.shows(unasked + "WEB.")
		a.pass(time.Minute)
		a.press("esc")
		a.hides("by itself for")
		a.finishing("WEB")
		a.hides("by itself for")

		settings := demo.Settings(time.UTC)
		settings.Teams[0].Finish = board.Auto
		settings.Teams[0].Repos = append(settings.Teams[0].Repos, pull.Repository{Owner: "acme", Name: "billing"})
		a.changes(settings)
		a.shows(unasked + "acme/billing.")
		a.tap("OK") // at once, so that's for what was there before
		a.shows(unasked + "acme/billing.")
		a.pass(time.Second)
		a.tap("OK")
		a.hides("by itself for")
	})
}

func TestSaysItOnAPhone(t *testing.T) {
	t.Parallel()
	open(t, 42, 16, nil, func(a *app) {
		a.press("enter")
		a.finishing("WEB", "API", "KIT")
		a.pass(time.Minute)
		a.shows("Claude now merges and approves by", "OK", "itself for WEB, API and KIT.", "‹ Back")
		a.hides("esc")
		a.tap("‹ Back")
		a.shows("itself for WEB, API and KIT.")
		a.pass(time.Second) // or it would be a double tap
		a.tap("itself for")
		a.hides("itself for")
	})
}

// What was meant for something else doesn't confirm anything.
func TestConfirmsOnlyOnPurpose(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.finishing("API")
		a.press("esc") // that's for the message in the footer
		a.hides("The configuration changed.")
		a.shows(unasked + "API.")

		a.finishing("API")
		a.pass(time.Second)
		a.tap("The configuration changed.")
		a.hides("The configuration changed.")
		a.shows(unasked + "API.")

		a.pass(time.Second)
		a.finishing("API")
		a.pass(time.Second)
		a.shows("The configuration changed.")
		for strings.Contains(a.text(), "The configuration changed.") {
			a.pass(10 * time.Millisecond)
		}
		a.click(a.tapped[0], a.tapped[1]) // it has just disappeared under the finger
		a.shows(unasked + "API.")
	})
}

func TestQuitting(t *testing.T) {
	t.Parallel()
	for _, key := range []string{"q", "ctrl+c"} {
		open(t, 120, 42, func(_ *world, o *tui.Options) { o.Resume = []string{"/bin/riposte"} }, func(a *app) {
			if back := a.View().ProgramResume; back == nil || back.Args[0] != "/bin/riposte" {
				t.Errorf("after a restart, %v would come back", back)
			}
			a.press(key)
			if !a.quit || a.View().ProgramResume != nil {
				t.Errorf("%s doesn't end it for good", key)
			}
		})
	}
}

func TestHelpCanBeClicked(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, nil, func(a *app) {
		a.press("?")
		a.tap("Quit")
		if !a.quit {
			t.Error("it's still open")
		}
	})
}

func TestWhenClaudeNeedsHelp(t *testing.T) {
	t.Parallel()
	open(t, 120, 42, func(w *world, _ *tui.Options) {
		w.asks = func(c *tui.Claude) {
			c.Holds, c.Questions = nil, nil
			c.Sessions[0].Doing, c.Sessions[0].Live = board.Asking, &session.Live{WaitingFor: "permission prompt"}
		}
	}, func(a *app) {
		a.tap("Claude asks for permission")
		a.press("enter")
		a.did("show design-kit#166")
	})
}
