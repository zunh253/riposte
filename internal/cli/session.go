package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
)

// Inside is the Claude session that a command runs in. It's empty when a person runs it.
type Inside struct {
	// Claude is Claude Code's ID of the session.
	Claude string
	// Tab is the Rex block.
	Tab string
}

// link remembers which session works on a pull request. The commands that wait keep it fresh until stop.
func (w World) link(ctx context.Context, memory Memory, ref pull.Ref, role pull.Role) (stop func(), err error) {
	if w.Inside.Claude == "" {
		return func() {}, nil
	}
	return session.Stay(ctx, memory, session.Link{Ref: ref, Role: role, Claude: w.Inside.Claude, Tab: w.Inside.Tab}, w.Now)
}

type startCommand struct {
	Skill string `arg:"" enum:"attack,defend,fleche" help:"attack for someone else's pull request, defend for your own, fleche for a package update by a bot."`
	target
	Auto bool `xor:"finish" help:"Let Claude merge or approve by itself when everything is in order."`
	Hold bool `xor:"finish" help:"Wait for your go-ahead before the merge or the approval."`
}

// Run opens a Claude session, and leaves you where you are.
func (c startCommand) Run(ctx context.Context, world World) (err error) {
	settings, err := world.settings()
	if err != nil {
		return err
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
	pr, err := github.PullRequest(ctx, ref)
	if err != nil {
		return err
	}
	role := roleOf(c.Skill)
	if err := session.Fits(pr, role, settings.UpdateBots); err != nil {
		fitting := session.Skill(settings.UpdateBots.Roles(pr)[0])
		return &usageError{fmt.Errorf("%w, so that's `riposte start %s`", err, fitting)}
	}
	desk := world.Desk(memory, settings)
	started, err := desk.Start(ctx, pr, role, c.finish(settings, pr))
	if errors.Is(err, session.ErrRunning) {
		return world.print(fmt.Sprintf("Claude is on it already. `riposte go %s` takes you there.\n", pr.Ref))
	}
	if err != nil {
		return err
	}
	where := "in the background"
	if started.Tab != "" {
		where = "in a new tab"
	}
	return world.print(fmt.Sprintf("🚀 /%s is starting on %s, %s. `riposte go %s` takes you there.\n", c.Skill, pr.Ref, where, pr.Ref))
}

func (c startCommand) finish(settings config.Config, pr pull.PR) board.Finish {
	switch {
	case c.Auto:
		return board.Auto
	case c.Hold:
		return board.Hold
	}
	team, _ := settings.Teams.Of(pr.Title, pr.Ref.Repository())
	return team.Finish // none means hold
}

type sessionsCommand struct{}

// Run lists what Claude is doing.
func (sessionsCommand) Run(ctx context.Context, world World) (err error) {
	memory, err := world.Memory(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	all, err := world.Desk(memory, config.Config{}).All(ctx)
	if err != nil {
		return err
	}
	if len(all) == 0 {
		return world.print("Claude isn't working on any pull request.\n")
	}
	var b strings.Builder
	width := 0
	for _, s := range all {
		width = max(width, len(s.Ref.String()))
	}
	for _, s := range all {
		mark, text := doingText(s)
		fmt.Fprintf(&b, "%s %-*s  /%s  %s\n", mark, width, s.Ref, session.Skill(s.Role), text)
	}
	return world.print(b.String())
}

func doingText(s session.Session) (mark, text string) {
	switch s.Doing {
	case board.Starting:
		return "🚀", "starting"
	case board.Working:
		return "🔧", "Claude is working"
	case board.Watching:
		return "👀", "watching for news"
	case board.Asking:
		return "✋", s.Asks()
	case board.Holding:
		return "✋", "waits for your go-ahead"
	case board.Halted:
		return "✋", "Claude stopped"
	case board.Ended:
	}
	return "💤", "over"
}

type goCommand struct {
	target
}

// Run takes you to the session.
func (c goCommand) Run(ctx context.Context, world World) error {
	step, err := c.show(ctx, world)
	if err != nil {
		return err
	}
	if step.Advice != "" {
		return world.print(step.Advice + "\n")
	}
	if len(step.Run) > 0 {
		return world.Hand(ctx, step.Run)
	}
	return nil
}

// show closes the memory again before the terminal goes to another program, which can take hours.
func (c goCommand) show(ctx context.Context, world World) (step session.Step, err error) {
	err = world.withSession(ctx, c.target, func(desk session.Desk, s session.Session) error {
		step, err = desk.Show(ctx, s)
		return err
	})
	return step, err
}

type stopCommand struct {
	target
	Yes bool `help:"Stop without asking."`
}

// Run ends the session after a yes.
func (c stopCommand) Run(ctx context.Context, world World) error {
	return world.withSession(ctx, c.target, func(desk session.Desk, s session.Session) error {
		if !c.Yes {
			_, doing := doingText(s)
			yes, _ := world.confirm(ctx, fmt.Sprintf("Stop /%s on %s (%s)?", session.Skill(s.Role), s.Ref, doing))
			if ctx.Err() != nil {
				return fmt.Errorf("ask before stopping: %w", ctx.Err())
			}
			if !yes {
				return world.print("It goes on.\n")
			}
		}
		if err := desk.Stop(ctx, s); err != nil {
			return err
		}
		return world.print("Stopped. The conversation is still there: `claude --resume`.\n")
	})
}

func (w World) withSession(ctx context.Context, t target, do func(session.Desk, session.Session) error) (err error) {
	memory, err := w.Memory(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	var github GitHub // only needed to look up the branch
	if t.PR == "" {
		if github, err = w.GitHub(); err != nil {
			return err
		}
	}
	ref, err := t.find(ctx, w, github)
	if err != nil {
		return err
	}
	desk := w.Desk(memory, config.Config{})
	s, found, err := desk.Find(ctx, ref)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("Claude isn't working on %s", ref)
	}
	return do(desk, s)
}

// roleOf is the role in which a skill works.
func roleOf(skill string) pull.Role {
	for _, role := range []pull.Role{pull.Author, pull.Reviewer, pull.Lander} {
		if session.Skill(role) == skill {
			return role
		}
	}
	return pull.Reviewer
}
