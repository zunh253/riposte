package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/demo"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
)

// lookAgain is how often the dashboard looks for what other processes changed.
const lookAgain = 500 * time.Millisecond

// signOfLife is how often it tells Claude's commands that it's open.
const signOfLife = 30 * time.Second

// answerTime is how long Claude Code may take to list its sessions.
const answerTime = 5 * time.Second

type dashboardCommand struct {
	Demo    bool `help:"Try it out with made-up pull requests. Nothing real is read or changed."`
	Resumed bool `hidden:"" help:"The terminal brought it back after a restart."`
}

// Run shows the dashboard. It's what you get when you name no command.
func (c dashboardCommand) Run(ctx context.Context, world World) (err error) {
	if !world.Terminal {
		return &usageError{errors.New("the dashboard needs a terminal. `riposte list` prints the same list as text")}
	}
	options := tui.Options{Now: world.Now, Zone: world.Zone, In: world.In, Out: world.Out, Resumed: c.Resumed}
	if c.Demo {
		options.Settings = demo.Settings(world.Zone)
		return world.Dashboard(ctx, demo.New(world.Now), options)
	}
	settings, err := world.settings()
	if errors.Is(err, config.ErrMissing) {
		if err := world.print("👋 Welcome! Riposte needs to know your teams and folders first.\n\n"); err != nil {
			return err
		}
		if err := (setupCommand{}).Run(ctx, world); err != nil {
			return err
		}
		if settings, err = world.settings(); errors.Is(err, config.ErrMissing) {
			return nil // you said no
		}
	}
	if err != nil {
		return err
	}
	memory, err := world.Memory(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	version, err := memory.Version(ctx)
	if err != nil {
		return err
	}
	live := &backend{
		world: world, memory: memory, settings: settings, version: version,
		file: config.Follow(world.Place.Path(), world.Place.Home, world.Zone, settings),
	}
	options.Settings = settings
	if len(world.Self) > 0 {
		options.Resume = append(slices.Clone(world.Self), "--resumed")
	}
	defer func() { err = errors.Join(err, memory.DashboardGone(context.WithoutCancel(ctx))) }()
	return world.Dashboard(ctx, live, options)
}

// backend connects the dashboard to everything real.
type backend struct {
	world  World
	memory Memory

	// Only Next uses these, and there's never more than one Next at a time.
	file    *config.Live
	version int64
	here    time.Time // the last sign of life

	mu       sync.Mutex
	settings config.Config
	github   GitHub
}

func (b *backend) current() config.Config {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.settings
}

// source returns the connection to GitHub. Without a login there's none, so the next call tries again.
func (b *backend) source() (GitHub, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.github == nil {
		github, err := b.world.GitHub()
		if err != nil {
			return nil, err
		}
		b.github = github
	}
	return b.github, nil
}

func (b *backend) Known(ctx context.Context) (gather.State, error) { return b.memory.KnownList(ctx) }

func (b *backend) Refresh(ctx context.Context, before gather.State) (gather.State, error) {
	github, err := b.source()
	if err != nil {
		return before, err
	}
	state, err := b.world.gatherer(github, b.memory, b.current()).Refresh(ctx, before)
	if errors.Is(err, pull.ErrSignedOut) {
		b.mu.Lock()
		b.github = nil // the next login has another token
		b.mu.Unlock()
	}
	return state, err
}

func (b *backend) Claude(ctx context.Context, before tui.Claude) (tui.Claude, error) {
	return b.world.claude(ctx, b.memory, b.current(), before)
}

func (b *backend) Past(ctx context.Context, pr pull.PR) ([]pull.Line, error) {
	return past(ctx, b.memory, pr.Ref, pull.Person{Login: "You"})
}

func (b *backend) Next(ctx context.Context) (tui.Change, error) {
	ticks := time.NewTicker(lookAgain)
	defer ticks.Stop()
	for {
		select {
		case <-ctx.Done():
			return tui.Change{}, fmt.Errorf("wait for changes: %w", ctx.Err())
		case <-ticks.C:
		}
		if settings, changed, mistake := b.file.Refresh(); mistake != nil {
			return tui.Change{Mistake: mistake}, nil
		} else if changed {
			b.mu.Lock()
			b.settings = settings
			b.mu.Unlock()
			return tui.Change{Settings: &settings}, nil
		}
		if now := b.world.Now(); now.Sub(b.here) >= signOfLife {
			if err := b.memory.DashboardHere(ctx, now); err != nil {
				return tui.Change{}, err
			}
			b.here = now
		}
		version, err := b.memory.Version(ctx)
		if err != nil {
			return tui.Change{}, err
		}
		if version != b.version {
			b.version = version
			return tui.Change{}, nil
		}
	}
}

func (b *backend) desk() session.Desk { return b.world.Desk(b.memory, b.current()) }

func (b *backend) Start(ctx context.Context, pr pull.PR, role pull.Role, finish board.Finish) error {
	_, err := b.desk().Start(ctx, pr, role, finish)
	return err
}

func (b *backend) Show(ctx context.Context, s session.Session) (session.Step, error) {
	return b.desk().Show(ctx, s)
}

func (b *backend) Stop(ctx context.Context, s session.Session) error { return b.desk().Stop(ctx, s) }

func (b *backend) Hand(ctx context.Context, command []string) error {
	return b.world.Hand(ctx, command)
}

func (b *backend) Decide(ctx context.Context, h hold.Hold, decision hold.Decision, note string) error {
	return b.memory.Decide(ctx, h.ID, decision, note, b.world.Now())
}

func (b *backend) Answer(ctx context.Context, q question.Question, outcome question.Outcome, answer string) error {
	return b.memory.EndQuestion(ctx, q.ID, outcome, answer, b.world.Now())
}

func (b *backend) Announce(ctx context.Context, reasons []alert.Reason, now alert.Moment) ([]alert.Reason, alert.Known, error) {
	before, err := b.memory.Announced(ctx)
	if err != nil {
		return nil, nil, err
	}
	announce, known := alert.Decide(reasons, before, now)
	first, err := b.memory.Announce(ctx, known, b.world.Now())
	if err != nil {
		return nil, nil, err
	}
	// Another dashboard may have been faster.
	return slices.DeleteFunc(announce, func(r alert.Reason) bool { return !first[r.ID()] }), known, nil
}

func (b *backend) Alert(ctx context.Context, it alert.Alert, notify, sound bool) error {
	return b.world.alert(ctx, it, notify, sound)
}

func (b *backend) Browse(ctx context.Context, url string) error { return b.world.Browse(ctx, url) }

// gatherer keeps the list fresh, for the dashboard and for `list`.
func (w World) gatherer(github GitHub, memory Memory, settings config.Config) gather.Gatherer {
	return gather.Gatherer{Source: github, Memory: memory, Owners: settings.Owners, Zone: w.Zone, Now: w.Now}
}

// claude finds out what Claude is doing. With an error, whatever it couldn't find out is as before.
func (w World) claude(ctx context.Context, memory Memory, settings config.Config, before tui.Claude) (tui.Claude, error) {
	// What Claude asks for is in the database, so a Claude Code that hangs mustn't keep it from you.
	patient, cancel := context.WithTimeoutCause(ctx, answerTime, errors.New("it didn't answer"))
	defer cancel()
	now := before
	sessions, err1 := w.Desk(memory, settings).All(patient)
	if err1 == nil {
		now.Sessions = sessions
	}
	holds, err2 := memory.OpenHolds(ctx, w.Now())
	if err2 == nil {
		now.Holds = holds
	}
	questions, err3 := memory.OpenQuestions(ctx)
	if err3 == nil {
		now.Questions = questions
	}
	return now, errors.Join(err1, err2, err3)
}
