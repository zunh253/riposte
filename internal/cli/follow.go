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
	"github.com/zunh253/riposte/internal/question"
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
	result, err := question.Watch(ctx, memory, watcher, follow.Wish{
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
	past, err := past(ctx, memory, ref, timeline.Me)
	if err != nil {
		return err
	}
	lines := append(timeline.Lines(), past...)
	slices.SortStableFunc(lines, func(a, b pull.Line) int { return a.At.Compare(b.At) })
	return world.print(historyText(timeline, lines, world.Zone, world.Now()))
}

// past is what Claude asked you on a pull request, and what you said. GitHub knows nothing of it.
func past(ctx context.Context, memory Memory, ref pull.Ref, you pull.Person) ([]pull.Line, error) {
	holds, err := memory.HoldsOf(ctx, ref)
	if err != nil {
		return nil, err
	}
	questions, err := memory.QuestionsOf(ctx, ref)
	if err != nil {
		return nil, err
	}
	return append(hold.Lines(holds, you), question.Lines(questions, you)...), nil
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
	if pr.State != pull.Open {
		if err := memory.EndQuestionsOf(ctx, pr.Ref, now); err != nil {
			return err
		}
	}
	answers, err := memory.NewAnswers(ctx, pr.Ref, role)
	if err != nil {
		return err
	}
	questions, err := memory.QuestionsOf(ctx, pr.Ref)
	if err != nil {
		return err
	}
	p := &page{zone: w.Zone}
	openText(p, questions)
	if err := w.print(answersText(answers) + stateText(pr.Look(role, seen, all, now), w.Zone) + p.String()); err != nil {
		return err
	}
	if err := w.print(w.whoTells(ctx, memory)); err != nil {
		return err
	}
	w.remindOfSkills()
	if err := memory.Told(ctx, answers); err != nil {
		return err
	}
	return memory.SaveSeen(ctx, pr.Ref, role, pull.SeenFrom(pr.Signals(role, now, true)), now)
}

// whoTells says to Claude whether it should send notifications. The dashboard announces the same things, and twice is once
// too many.
func (w World) whoTells(ctx context.Context, memory Memory) string {
	if w.Inside.Claude == "" {
		return ""
	}
	open, err := memory.DashboardOpen(ctx, w.Now())
	if err != nil {
		open = false
	}
	// Without a readable configuration there's no dashboard either.
	if settings, err := w.settings(); open && err == nil && !settings.Alerts.Phone {
		return "\nNOTIFICATIONS: the dashboard is open and tells the user. Don't send any yourself.\n"
	}
	return "\nNOTIFICATIONS: yours to send, with PushNotification.\n"
}

func (w World) print(text string) error {
	if _, err := fmt.Fprint(w.Out, text); err != nil {
		return fmt.Errorf("print the answer: %w", err)
	}
	return nil
}
