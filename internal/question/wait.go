package question

import (
	"context"
	"errors"
	"time"

	"github.com/zunh253/riposte/internal/follow"
	"github.com/zunh253/riposte/internal/pull"
)

// lookPause is how often a waiting session looks for your answer. It's a small read from a local file.
const lookPause = 2 * time.Second

// errAnswered ends the waiting for news.
var errAnswered = errors.New("there's an answer")

// Answers is where your answers arrive.
type Answers interface {
	// NewAnswers returns what you've answered and Claude hasn't been told yet.
	NewAnswers(ctx context.Context, ref pull.Ref, role pull.Role) ([]Question, error)
}

// Watch waits for news on the pull request like the watcher does, and for your answers as well. After an answer, the
// result isn't quiet and contains the latest state.
func Watch(ctx context.Context, answers Answers, watcher follow.Watcher, wish follow.Wish) (follow.Result, error) {
	watching, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticks := time.NewTicker(lookPause)
		defer ticks.Stop()
		for {
			// A failed look isn't the end. The next one is two seconds away.
			if found, err := answers.NewAnswers(watching, wish.Ref, wish.Role); err == nil && len(found) > 0 {
				stop(errAnswered)
				return
			}
			select {
			case <-watching.Done():
				return
			case <-ticks.C:
			}
		}
	}()
	result, err := watcher.Watch(watching, wish)
	stop(nil)
	<-done
	if !errors.Is(err, errAnswered) {
		return result, err
	}
	pr, err := watcher.Read(ctx, wish.Ref)
	return follow.Result{PR: pr}, err
}
