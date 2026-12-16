package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/follow"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
)

type stateCommand struct {
	target
	side
	All bool `help:"Show everything that's still open, not only what's new."`
}

// Run shows the state and remembers it.
func (c stateCommand) Run(ctx context.Context, world World) (err error) {
	github, memory, err := world.open(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	ref, err := c.find(ctx, world, github)
	if err != nil {
		return err
	}
	stop, err := world.link(ctx, memory, ref, c.Role)
	if err != nil {
		return err
	}
	defer stop()
	seen, looked, err := memory.Seen(ctx, ref, c.Role)
	if err != nil {
		return err
	}
	pr, err := github.PullRequest(ctx, ref)
	if err != nil {
		return err
	}
	return world.show(ctx, memory, pr, c.Role, seen, c.All || !looked)
}

type watchCommand struct {
	target
	side
	Checks   bool    `help:"As a reviewer, also wake up when the checks have finished."`
	MaxHours float64 `default:"12" help:"How long to wait without any news."`
}

// Run waits for news and shows it.
func (c watchCommand) Run(ctx context.Context, world World) (err error) {
	if c.MaxHours <= 0 {
		return &usageError{errors.New("--max-hours has to be more than 0")}
	}
	github, memory, err := world.open(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	ref, err := c.find(ctx, world, github)
	if err != nil {
		return err
	}
	stop, err := world.link(ctx, memory, ref, c.Role)
	if err != nil {
		return err
	}
	defer stop()
	seen, _, err := memory.Seen(ctx, ref, c.Role)
	if err != nil {
		return err
	}
	watcher := follow.Watcher{Source: github, Events: world.Events, Now: world.Now}
	result, err := watcher.Watch(ctx, follow.Wish{
		Ref: ref, Role: c.Role, Seen: seen, Checks: c.Checks, Limit: time.Duration(c.MaxHours * float64(time.Hour)),
	})
	if err != nil {
		return err
	}
	if result.Quiet {
		still := strings.Join(result.PR.Blockers(), " · ")
		if still == "" {
			still = "ready"
		}
		return world.print(fmt.Sprintf("QUIET: nothing new for %g hours. %s\nStill: %s\n", c.MaxHours, ref.URL(), still))
	}
	return world.show(ctx, memory, result.PR, c.Role, seen, false)
}

type historyCommand struct {
	target
}

// Run shows the history.
func (c historyCommand) Run(ctx context.Context, world World) (err error) {
	github, memory, err := world.open(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	ref, err := c.find(ctx, world, github)
	if err != nil {
		return err
	}
	timeline, err := github.Timeline(ctx, ref)
	if err != nil {
		return err
	}
	holds, err := memory.HoldsOf(ctx, ref)
	if err != nil {
		return err
	}
	lines := append(timeline.Lines(), hold.Lines(holds, timeline.Me)...)
	slices.SortStableFunc(lines, func(a, b pull.Line) int { return a.At.Compare(b.At) })
	return world.print(historyText(timeline, lines, world.Zone, world.Now()))
}

type doneCommand struct {
	target
}

// Run forgets the pull request.
func (c doneCommand) Run(ctx context.Context, world World) (err error) {
	github, memory, err := world.open(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	ref, err := c.find(ctx, world, github)
	if err != nil {
		return err
	}
	if err := memory.Forget(ctx, ref); err != nil {
		return err
	}
	if world.Inside.Claude != "" {
		if err := memory.UnlinkSession(ctx, ref, world.Inside.Claude, world.Now()); err != nil {
			return err
		}
	}
	text := "Stopped following " + ref.URL() + "\n"
	if err := world.Events.Stop(ctx, ref); err != nil {
		text += fmt.Sprintf("Its event subscription is still there and expires within 24 hours: %v\n", err)
	}
	return world.print(text)
}

func (w World) open(ctx context.Context) (GitHub, Memory, error) {
	github, err := w.GitHub()
	if err != nil {
		return nil, nil, err
	}
	memory, err := w.Memory(ctx)
	if err != nil {
		return nil, nil, err
	}
	return github, memory, nil
}

// show prints first and remembers afterwards, so that nothing counts as seen that nobody could read.
func (w World) show(ctx context.Context, memory Memory, pr pull.PR, role pull.Role, seen pull.Seen, all bool) error {
	now := w.Now()
	if err := w.print(stateText(pr.Look(role, seen, all, now), w.Zone)); err != nil {
		return err
	}
	w.remindOfSkills()
	return memory.SaveSeen(ctx, pr.Ref, role, pull.SeenFrom(pr.Signals(role, now, true)), now)
}

func (w World) print(text string) error {
	if _, err := fmt.Fprint(w.Out, text); err != nil {
		return fmt.Errorf("print the answer: %w", err)
	}
	return nil
}
