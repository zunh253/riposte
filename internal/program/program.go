// Package program starts other programs. It's the only place that does, and it never uses a shell.
package program

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"time"

	"github.com/zunh253/riposte/internal/clean"
)

// Runner starts a program, waits for it and returns what it printed. Tests replace it.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// ErrNotInstalled says that there is no such program.
var ErrNotInstalled = errors.New("isn't installed, or not in your PATH")

// Error says that a program ran and failed.
type Error struct {
	Name    string
	Code    int
	Message string
}

func (e *Error) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("%s ended with code %d", e.Name, e.Code)
	}
	return e.Name + ": " + e.Message
}

// Run is the real Runner.
func Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	var out, problems bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // G204: no shell, and callers pass only checked names and numbers
	cmd.Stdout, cmd.Stderr = &out, &problems
	// A grandchild that keeps the output open must not keep us waiting.
	cmd.WaitDelay = 2 * time.Second

	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out.Bytes(), nil
	case ctx.Err() != nil:
		return nil, fmt.Errorf("run %s: %w", name, context.Cause(ctx))
	case errors.Is(err, exec.ErrNotFound):
		return nil, fmt.Errorf("%s %w", name, ErrNotInstalled)
	case errors.As(err, &exit):
		return nil, &Error{Name: name, Code: exit.ExitCode(), Message: shorten(clean.Line(problems.String()))}
	}
	return nil, fmt.Errorf("run %s: %w", name, err)
}

func shorten(message string) string {
	const limit = 600
	if runes := []rune(message); len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return message
}
