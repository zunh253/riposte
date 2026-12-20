// Package tui is the dashboard: every pull request that matters to you, and one key, click or tap for what it needs.
package tui

import (
	"context"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

// Backend is everything that the dashboard knows and can do. Its methods are called in the background, several at once.
type Backend interface {
	// Known returns the last known list, without asking GitHub.
	Known(ctx context.Context) (gather.State, error)
	Refresh(ctx context.Context, before gather.State) (gather.State, error)
	// Claude says what Claude does and what it waits for. With an error, whatever it couldn't find out is as before.
	Claude(ctx context.Context, before Claude) (Claude, error)
	// Past is what Claude asked and did on a pull request, for its history.
	Past(ctx context.Context, pr pull.PR) ([]pull.Line, error)
	// Next waits until something else than the dashboard changed the database or the configuration.
	Next(ctx context.Context) (Change, error)

	Start(ctx context.Context, pr pull.PR, role pull.Role, finish board.Finish) error
	Show(ctx context.Context, s session.Session) (session.Step, error)
	// Hand gives the terminal to another program, and returns when that ends.
	Hand(ctx context.Context, command []string) error
	Stop(ctx context.Context, s session.Session) error
	Decide(ctx context.Context, h hold.Hold, decision hold.Decision, note string) error
	Answer(ctx context.Context, q question.Question, outcome question.Outcome, answer string) error
	// Announce decides what to announce, and remembers it across restarts.
	Announce(ctx context.Context, reasons []alert.Reason, now alert.Moment) (announce []alert.Reason, known alert.Known, err error)
	// Alert gets your attention with the tools of the system. It fails where you wouldn't notice.
	Alert(ctx context.Context, it alert.Alert, notify, sound bool) error
	// WeekSoFar returns what's known about a week without asking GitHub. Week asks.
	WeekSoFar(ctx context.Context, w week.Week) (week.Numbers, weekly.State, error)
	Week(ctx context.Context, w week.Week) (week.Numbers, error)
	// Report returns the report about a week, if it was written.
	Report(ctx context.Context, w week.Week) (weekly.Report, bool, error)
	// WriteReport writes it. The list is for what's stuck and what comes next.
	WriteReport(ctx context.Context, w week.Week, list board.List) (weekly.Report, error)
	// Editor is the command that opens a file for you.
	Editor(path string) ([]string, error)
	// Browse opens a page on the device that you're using.
	Browse(ctx context.Context, url string) error
}

// Change is what Next noticed.
type Change struct {
	// Settings is the new configuration, if that's what changed.
	Settings *config.Config
	// Mistake says why a new configuration can't be used.
	Mistake error
}

// Claude is everything about Claude at one moment.
type Claude struct {
	Sessions  []session.Session
	Holds     []hold.Hold
	Questions []question.Question
}

// Work says for each pull request, by its key, what Claude is doing.
func (c Claude) Work() map[string]board.Work { return gather.Work(c.Sessions, c.Holds, c.Questions) }

func (c Claude) session(ref pull.Ref) (session.Session, bool) {
	for _, s := range c.Sessions {
		if s.Ref.Same(ref) {
			return s, true
		}
	}
	return session.Session{}, false
}

func (c Claude) hold(ref pull.Ref) (hold.Hold, bool) {
	for _, h := range c.Holds {
		if h.Ref.Same(ref) {
			return h, true
		}
	}
	return hold.Hold{}, false
}

func (c Claude) questions(ref pull.Ref) []question.Question {
	var out []question.Question
	for _, q := range c.Questions {
		if q.Ref.Same(ref) {
			out = append(out, q)
		}
	}
	return out
}
