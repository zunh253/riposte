package hold

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/follow"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
)

const (
	// lookPause is how often the waiting process looks for your decision. It's a small read from a local file.
	lookPause = 2 * time.Second
	// renewPause is how often it shows that it's alive.
	renewPause = MaxSilence / 2
	// watchLimit only bounds one round of watching. A hold itself has no limit.
	watchLimit = 24 * time.Hour
)

// Memory is where a hold and your decision meet. They're in different processes.
type Memory interface {
	StartHold(ctx context.Context, hold Hold) (int64, error)
	Hold(ctx context.Context, id int64) (Hold, error)
	RenewHold(ctx context.Context, id int64, now time.Time) error
	EndHold(ctx context.Context, id int64, outcome Outcome, now time.Time) error
}

// Keeper waits for your decision.
type Keeper struct {
	Memory  Memory
	Watcher follow.Watcher
	// Answers end the wait like news from GitHub does.
	Answers question.Answers
}

// Result is how a hold ended.
type Result struct {
	Outcome Outcome
	// Note is your reason for SentBack.
	Note string
	// Why says what changed when it's Stale. It's empty when there's news instead, which PR then contains.
	Why string
	PR  pull.PR
}

// Keep shows the hold to you until you decide, or until the pull request changes. Whatever arrives meanwhile comes
// first, because you decided about something else then.
func (k Keeper) Keep(ctx context.Context, hold Hold, wish follow.Wish) (Result, error) {
	pr, err := k.Watcher.Source.PullRequest(ctx, hold.Ref)
	if err != nil {
		return Result{}, fmt.Errorf("check before holding: %w", err)
	}
	if why := whyStale(pr, hold.Kind, hold.Head); why != "" {
		return Result{Outcome: Stale, Why: why, PR: pr}, nil
	}

	hold.Started = k.Watcher.Now()
	id, err := k.Memory.StartHold(ctx, hold)
	if err != nil {
		return Result{}, err
	}
	result, err := k.wait(ctx, id, hold, wish)
	if err != nil {
		result.Outcome = Gone
	}
	// The end has to be written even when the context is what ended it.
	if end := k.Memory.EndHold(context.WithoutCancel(ctx), id, result.Outcome, k.Watcher.Now()); end != nil {
		return Result{}, errors.Join(err, end)
	}
	return result, err
}

func (k Keeper) wait(ctx context.Context, id int64, hold Hold, wish follow.Wish) (Result, error) {
	watching, stop := context.WithCancel(ctx)
	defer stop()
	news := k.watch(watching, wish)

	ticks := time.NewTicker(lookPause)
	defer ticks.Stop()
	renewed := k.Watcher.Now()
	for {
		select {
		case <-ctx.Done():
			return Result{}, fmt.Errorf("stopped holding: %w", context.Cause(ctx))
		case found := <-news:
			if found.err != nil {
				return Result{}, found.err
			}
			return Result{Outcome: Stale, PR: found.pr}, nil
		case <-ticks.C:
		}

		current, err := k.Memory.Hold(ctx, id)
		if err != nil {
			return Result{}, err
		}
		switch {
		case current.Outcome != StillOpen:
			return Result{Outcome: Gone, Why: "another session took over"}, nil
		case current.Decision == NotYet:
			return Result{Outcome: SentBack, Note: current.Note}, nil
		case current.Decision == Go:
			return k.check(ctx, hold)
		}
		if now := k.Watcher.Now(); now.Sub(renewed) >= renewPause {
			if err := k.Memory.RenewHold(ctx, id, now); err != nil {
				return Result{}, err
			}
			renewed = now
		}
	}
}

// check looks once more, right before Claude goes ahead.
func (k Keeper) check(ctx context.Context, hold Hold) (Result, error) {
	pr, err := k.Watcher.Source.PullRequest(ctx, hold.Ref)
	if err != nil {
		return Result{}, fmt.Errorf("check before going ahead: %w", err)
	}
	if why := whyStale(pr, hold.Kind, hold.Head); why != "" {
		return Result{Outcome: Stale, Why: why, PR: pr}, nil
	}
	return Result{Outcome: WentAhead, PR: pr}, nil
}

type found struct {
	pr  pull.PR
	err error
}

// watch reports the first news. The channel has room, so it never hangs when nobody listens any more.
func (k Keeper) watch(ctx context.Context, wish follow.Wish) <-chan found {
	out := make(chan found, 1)
	wish.Limit = watchLimit
	go func() {
		for {
			result, err := question.Watch(ctx, k.Answers, k.Watcher, wish)
			if err != nil || !result.Quiet {
				out <- found{result.PR, err}
				return
			}
		}
	}()
	return out
}
