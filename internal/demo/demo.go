// Package demo is a made-up world for the dashboard: to try it out, to develop it and for pictures of it.
package demo

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

// pace is how long Claude takes for anything here.
const pace = 6 * time.Second

// World is made up. What you do in it has consequences, but only until you leave.
type World struct {
	now func() time.Time

	mu     sync.Mutex
	prs    []pull.PR
	claude tui.Claude
	// plans are what will happen by itself.
	plans   []plan
	changed chan struct{}
	known   alert.Known
	reports map[week.Week]weekly.Report
}

type plan struct {
	at time.Time
	do func()
}

// New makes the world as it is when you enter it.
func New(now func() time.Time) *World {
	w := &World{now: now, changed: make(chan struct{}, 1), reports: make(map[week.Week]weekly.Report)}
	w.fill(now())
	return w
}

// Settings is a configuration that fits this world.
func Settings(zone *time.Location) config.Config {
	days := make(map[time.Weekday]bool)
	for day := time.Monday; day <= time.Friday; day++ {
		days[day] = true
	}
	repo := func(name string) pull.Repository { return pull.Repository{Owner: "acme", Name: name} }
	return config.Config{
		Owners: []string{"acme"},
		Teams: board.Teams{
			{Key: "WEB", Repos: []pull.Repository{repo("web-app")}, Finish: board.Hold},
			{Key: "API", Repos: []pull.Repository{repo("api")}, Finish: board.Hold},
			{Key: "KIT", Repos: []pull.Repository{repo("design-kit")}, Finish: board.Hold},
		},
		Calendar:      week.Calendar{Days: days, Hours: week.Span{From: week.Clock(9 * time.Hour), To: week.Clock(17 * time.Hour)}, Zone: zone},
		RespondWithin: 8 * time.Hour,
		Alerts:        config.Alerts{Notify: true, Sound: true},
		Look:          config.Look{Emoji: true, Motion: true},
	}
}

// soon plans something, and tells the dashboard when it has happened. The caller holds the lock.
func (w *World) soon(after time.Duration, do func()) {
	w.plans = append(w.plans, plan{w.now().Add(after), do})
}

// catchUp does everything that's due. The caller holds the lock.
func (w *World) catchUp() {
	for {
		i := slices.IndexFunc(w.plans, func(p plan) bool { return !w.now().Before(p.at) })
		if i < 0 {
			return
		}
		do := w.plans[i].do
		w.plans = slices.Delete(w.plans, i, i+1)
		do()
	}
}

// Known returns nothing, as on the very first start.
func (w *World) Known(context.Context) (gather.State, error) { return gather.State{}, nil }

// Refresh returns the list as it is now.
func (w *World) Refresh(context.Context, gather.State) (gather.State, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.catchUp()
	state := gather.State{At: w.now()}
	for _, pr := range w.prs {
		requested := slices.ContainsFunc(pr.Requested, func(p pull.Person) bool { return p.Login == pr.Me.Login })
		state.Snapshots = append(state.Snapshots, gather.Snapshot{PR: pr, Requested: requested, Read: w.now()})
	}
	return state, nil
}

// Claude returns what Claude is doing.
func (w *World) Claude(context.Context, tui.Claude) (tui.Claude, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.catchUp()
	return tui.Claude{
		Sessions: slices.Clone(w.claude.Sessions), Holds: slices.Clone(w.claude.Holds), Questions: slices.Clone(w.claude.Questions),
	}, nil
}

// Announce remembers what you were told of until you leave.
func (w *World) Announce(_ context.Context, reasons []alert.Reason, now alert.Moment) ([]alert.Reason, alert.Known, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	announce, known := alert.Decide(reasons, w.known, now)
	w.known = known
	return announce, known, nil
}

// Alert does nothing, because nothing really happened.
func (*World) Alert(context.Context, alert.Alert, bool, bool) error { return nil }

// Past is what Claude did before you came.
func (w *World) Past(_ context.Context, pr pull.PR) ([]pull.Line, error) {
	switch pr.Ref.Number {
	case 166:
		return []pull.Line{{At: w.now().Add(-2 * time.Minute), Who: "Claude", Text: "is ready to merge 3f9c2ab"}}, nil
	case 109:
		return []pull.Line{
			{At: pr.MergedAt.Add(-9 * time.Minute), Who: "Claude", Text: "asked for the go-ahead to merge 3f9c2ab"},
			{At: pr.MergedAt.Add(-time.Minute), Who: "You", Text: "gave the go-ahead"},
		}, nil
	}
	return nil, nil
}

// Next waits until something is due.
func (w *World) Next(ctx context.Context) (tui.Change, error) {
	ticks := time.NewTicker(500 * time.Millisecond)
	defer ticks.Stop()
	for {
		select {
		case <-ctx.Done():
			return tui.Change{}, fmt.Errorf("wait for changes: %w", ctx.Err())
		case <-w.changed:
			return tui.Change{}, nil
		case <-ticks.C:
			w.mu.Lock()
			before := len(w.plans)
			w.catchUp()
			due := len(w.plans) != before
			w.mu.Unlock()
			if due {
				return tui.Change{}, nil
			}
		}
	}
}

// session changes what Claude does on a pull request, and starts a session in that role if there's none. The caller holds
// the lock.
func (w *World) session(ref pull.Ref, role pull.Role, doing board.Doing) {
	i := slices.IndexFunc(w.claude.Sessions, func(s session.Session) bool { return s.Ref.Same(ref) })
	if i < 0 {
		w.claude.Sessions = append(w.claude.Sessions, session.Session{Ref: ref, Role: role, Tab: "block:demo", Started: w.now()})
		i = len(w.claude.Sessions) - 1
	}
	w.claude.Sessions[i].Doing, w.claude.Sessions[i].Since = doing, w.now()
}

// change edits a pull request. The caller holds the lock.
func (w *World) change(ref pull.Ref, edit func(*pull.PR)) {
	if i := slices.IndexFunc(w.prs, func(p pull.PR) bool { return p.Ref.Same(ref) }); i >= 0 {
		edit(&w.prs[i])
	}
}

// Start makes Claude work, until it's ready and holds.
func (w *World) Start(_ context.Context, pr pull.PR, role pull.Role, _ board.Finish) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.session(pr.Ref, role, board.Starting)
	w.soon(pace, func() {
		w.session(pr.Ref, role, board.Working)
		w.soon(3*pace, func() {
			w.session(pr.Ref, role, board.Holding)
			kind, text := hold.KindFor(role), "Squash, with the title as the message."
			switch kind {
			case hold.Approve:
				text = "Nice and small. I tried it with an empty list and a very long one, and both work."
			case hold.ApproveToMerge:
				text = "A patch release with two bug fixes, and nothing here uses what changed. The checks are green.\n\n" +
					"Then: squash, with the title as the message."
			case hold.Merge:
			}
			w.claude.Holds = append(w.claude.Holds, hold.Hold{ID: w.now().UnixNano(), Ref: pr.Ref, Kind: kind, Head: pr.Head, Text: text, Started: w.now()})
		})
	})
	return nil
}

// Show has nowhere to take you.
func (w *World) Show(context.Context, session.Session) (session.Step, error) {
	return session.Step{Advice: "In the real world, you'd be in Claude's tab now."}, nil
}

// Hand has nothing to run.
func (w *World) Hand(context.Context, []string) error { return nil }

// Stop ends a session and what it was waiting for.
func (w *World) Stop(_ context.Context, s session.Session) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.claude.Sessions = slices.DeleteFunc(w.claude.Sessions, func(other session.Session) bool { return other.Ref.Same(s.Ref) })
	w.claude.Holds = slices.DeleteFunc(w.claude.Holds, func(h hold.Hold) bool { return h.Ref.Same(s.Ref) })
	return nil
}

// Decide lets Claude finish or go on.
func (w *World) Decide(_ context.Context, h hold.Hold, decision hold.Decision, _ string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.claude.Holds = slices.DeleteFunc(w.claude.Holds, func(other hold.Hold) bool { return other.ID == h.ID })
	w.session(h.Ref, "", board.Working)
	w.soon(pace, func() {
		if decision != hold.Go || h.Kind == hold.Approve {
			w.session(h.Ref, "", board.Watching)
			return
		}
		w.change(h.Ref, func(p *pull.PR) { p.State, p.MergedAt, p.MergedBy = pull.Merged, w.now(), p.Me })
		w.claude.Sessions = slices.DeleteFunc(w.claude.Sessions, func(s session.Session) bool { return s.Ref.Same(h.Ref) })
	})
	return nil
}

// Answer settles a question.
func (w *World) Answer(_ context.Context, q question.Question, _ question.Outcome, _ string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.claude.Questions = slices.DeleteFunc(w.claude.Questions, func(other question.Question) bool { return other.ID == q.ID })
	return nil
}

// Browse goes nowhere, because these pages don't exist.
func (w *World) Browse(context.Context, string) error { return nil }
