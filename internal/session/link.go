package session

import (
	"context"
	"sync"
	"time"
)

// Linker is the part of the memory that a command inside a session needs.
type Linker interface {
	// LinkSession adds or updates a link. A different session on the same pull request in the same role ends.
	LinkSession(ctx context.Context, link Link) error
}

// Stay links a session and keeps showing that a command waits in it. The caller has to stop it before it closes the memory.
func Stay(ctx context.Context, memory Linker, link Link, now func() time.Time) (stop func(), err error) {
	link.Started, link.Touched = now(), now()
	if err := memory.LinkSession(ctx, link); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	var group sync.WaitGroup
	group.Go(func() {
		ticks := time.NewTicker(TouchPause)
		defer ticks.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticks.C:
				link.Touched = now()
				// Missing one sign of life does no harm, and the wait itself matters more.
				_ = memory.LinkSession(ctx, link)
			}
		}
	})
	return func() {
		cancel()
		group.Wait()
	}, nil
}
