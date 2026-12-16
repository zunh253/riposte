package tui_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/demo"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
)

// attached is a world where going to Claude means running another program in this terminal.
type attached struct {
	*demo.World
	ran chan []string
}

func (*attached) Show(context.Context, session.Session) (session.Step, error) {
	return session.Step{Run: []string{"claude", "attach", "5f0c"}}, nil
}

func (a *attached) Hand(_ context.Context, command []string) error {
	a.ran <- command
	return nil
}

// screen collects what the program writes.
type screen struct {
	mu   sync.Mutex
	text strings.Builder
}

func (s *screen) Write(data []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.text.Write(data)
}

// This one runs for real: with Bubble Tea, and in real time.
func TestRun(t *testing.T) {
	t.Parallel()
	keyboard, keys := io.Pipe()
	w, out := &attached{World: demo.New(time.Now), ran: make(chan []string, 1)}, &screen{}
	ended := make(chan error, 1)
	options := tui.Options{Settings: demo.Settings(time.UTC), Now: time.Now, Zone: time.UTC, In: keyboard, Out: out}
	go func() { ended <- tui.Run(t.Context(), w, options) }()

	defer func() { _ = keyboard.Close() }()
	// Nobody may be listening any more, so don't wait for that.
	press := func(key string) { go func() { _, _ = io.WriteString(keys, key) }() }
	for waiting := true; waiting; { // until the first list is there
		press("kkkkt") // the one on top has a session
		select {
		case command := <-w.ran:
			if strings.Join(command, " ") != "claude attach 5f0c" {
				t.Errorf("ran %v", command)
			}
			waiting = false
		case <-time.After(50 * time.Millisecond):
		case <-t.Context().Done():
			t.Fatal("it never went to Claude")
		}
	}
	for {
		press("q")
		select {
		case err := <-ended:
			if err != nil {
				t.Error(err)
			}
			if !strings.Contains(out.text.String(), "Riposte") {
				t.Error("it never drew anything")
			}
			return
		case <-time.After(50 * time.Millisecond):
		}
	}
}

func TestRunEndsWithItsContext(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	keyboard, _ := io.Pipe()
	err := tui.Run(ctx, demo.New(time.Now), tui.Options{Settings: demo.Settings(time.UTC), Now: time.Now, Zone: time.UTC, In: keyboard, Out: io.Discard})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("ended with %v", err)
	}
}
