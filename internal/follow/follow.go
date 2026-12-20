// Package follow waits for news on one pull request, for hours if needed.
package follow

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

const (
	// fullLook is how often the whole state is read even when events arrive. They cover neither top-level comments nor
	// resolved threads.
	fullLook = 5 * time.Minute
	// fallback is the pause between looks when listening isn't possible.
	fallback = 90 * time.Second
	// listenTries is how often listening may fail in a row before the fallback takes over for good.
	listenTries = 3
	// afterEvent lets GitHub finish what it just announced.
	afterEvent = 3 * time.Second

	retryPause  = time.Minute
	giveUpAfter = 30 * time.Minute
)

// settle is how long it has to be quiet before a burst counts as complete. A review arrives as many separate comments,
// and an author pushes first and replies afterwards.
func settle(role pull.Role) time.Duration {
	switch role {
	case pull.Author:
		return 60 * time.Second
	case pull.Reviewer, pull.Lander:
		return 150 * time.Second
	}
	return fallback
}

// Source reads a pull request.
type Source interface {
	PullRequest(ctx context.Context, ref pull.Ref) (pull.PR, error)
}

// Events waits until something happens on a pull request or the time is up.
type Events interface {
	Listen(ctx context.Context, ref pull.Ref, limit time.Duration) error
}

// Watcher waits for news.
type Watcher struct {
	Source Source
	Events Events
	Now    func() time.Time
}

// Wish says what to wait for.
type Wish struct {
	Ref  pull.Ref
	Role pull.Role
	// Seen is what was reported before. It's read once, when waiting starts: another session that looks at the same pull
	// request must not make this one miss its news.
	Seen pull.Seen
	// Checks wakes a reviewer for finished checks too.
	Checks bool
	// Limit is how long to wait without any news.
	Limit time.Duration
}

// Result is how the waiting ended.
type Result struct {
	PR pull.PR
	// Quiet says that the time was up and there was no news.
	Quiet bool
}

// UnreachableError says that GitHub gave no answer for too long.
type UnreachableError struct {
	For  time.Duration
	Last error
}

func (e *UnreachableError) Error() string {
	return fmt.Sprintf("WATCH FAILED: GitHub has not answered for %d minutes. Last error: %v", int(e.For.Minutes()), e.Last)
}

func (e *UnreachableError) Unwrap() error { return e.Last }

// Watch returns when there's news that has settled, when the pull request is merged or closed, or when the time is up.
func (w Watcher) Watch(ctx context.Context, wish Wish) (Result, error) {
	start := w.Now()
	var settling pull.Seen
	listenFailures := 0
	for {
		pr, err := w.Read(ctx, wish.Ref)
		if err != nil {
			return Result{}, err
		}
		news := wish.Seen.Unseen(pr.Signals(wish.Role, w.Now(), wish.Checks))
		if pr.State != pull.Open {
			return Result{PR: pr}, nil
		}
		if len(news) > 0 {
			keys := pull.SeenFrom(news)
			if !hasBurst(news) || maps.Equal(keys, settling) {
				return Result{PR: pr}, nil
			}
			settling = keys
			if err := sleep(ctx, settle(wish.Role)); err != nil {
				return Result{}, err
			}
			continue
		}
		settling = nil

		if w.Now().Sub(start) >= wish.Limit {
			return Result{PR: pr, Quiet: true}, nil
		}
		if listenFailures < listenTries {
			err := w.Events.Listen(ctx, wish.Ref, fullLook)
			if ctx.Err() != nil {
				return Result{}, stopped(ctx)
			}
			if err == nil {
				listenFailures = 0
				if err := sleep(ctx, afterEvent); err != nil {
					return Result{}, err
				}
				continue
			}
			listenFailures++
		}
		if err := sleep(ctx, fallback); err != nil {
			return Result{}, err
		}
	}
}

// Read returns the state and keeps trying through an outage. A refused login or a missing pull request won't fix itself, but GitHub has
// answered both by mistake before, so it takes two in a row.
func (w Watcher) Read(ctx context.Context, ref pull.Ref) (pull.PR, error) {
	start, final := w.Now(), 0
	for {
		pr, err := w.Source.PullRequest(ctx, ref)
		if err == nil {
			return pr, nil
		}
		if ctx.Err() != nil {
			return pull.PR{}, stopped(ctx)
		}
		if errors.Is(err, pull.ErrSignedOut) || errors.Is(err, pull.ErrNotFound) {
			if final++; final == 2 {
				return pull.PR{}, err
			}
		} else {
			final = 0
		}
		if failing := w.Now().Sub(start); failing >= giveUpAfter {
			return pull.PR{}, &UnreachableError{For: failing, Last: err}
		}
		if err := sleep(ctx, retryPause); err != nil {
			return pull.PR{}, err
		}
	}
}

func hasBurst(signals []pull.Signal) bool {
	for _, signal := range signals {
		if signal.Burst {
			return true
		}
	}
	return false
}

func sleep(ctx context.Context, pause time.Duration) error {
	timer := time.NewTimer(pause)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return stopped(ctx)
	case <-timer.C:
		return nil
	}
}

func stopped(ctx context.Context) error { return fmt.Errorf("stopped waiting: %w", context.Cause(ctx)) }
