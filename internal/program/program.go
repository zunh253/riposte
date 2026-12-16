// Package program starts other programs. It's the only place that does, and it never uses a shell.
package program

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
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
	return run(ctx, "", nil, name, args...)
}

// In returns a Runner that starts programs in a folder.
func In(folder string) Runner {
	return func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return run(ctx, folder, nil, name, args...)
	}
}

// Feeder starts a program in a folder and gives it something to read. Other users of the computer can see what a program
// is started with, but not what it reads.
type Feeder func(ctx context.Context, folder, input, name string, args ...string) ([]byte, error)

// Feed is the real Feeder.
func Feed(ctx context.Context, folder, input, name string, args ...string) ([]byte, error) {
	return run(ctx, folder, strings.NewReader(input), name, args...)
}

// Hand gives this terminal to a program and waits until it ends. What you type goes to that program, Ctrl+C included, so
// it isn't stopped from here.
func Hand(ctx context.Context, command []string) error {
	cmd := exec.CommandContext(context.WithoutCancel(ctx), command[0], command[1:]...) //nolint:gosec // G204: no shell, and the caller names the program
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run %s: %w", command[0], err)
	}
	return nil
}

// Folders returns a PATH in which these programs are found, for places that don't have yours. It has the system's own
// folders as well.
func Folders(names ...string) string {
	var out []string
	add := func(folder string) {
		if !slices.Contains(out, folder) {
			out = append(out, folder)
		}
	}
	for _, name := range names {
		if path, err := exec.LookPath(name); err == nil && filepath.IsAbs(path) {
			add(filepath.Dir(path))
		}
	}
	add("/usr/bin")
	add("/bin")
	return strings.Join(out, string(filepath.ListSeparator))
}

func run(ctx context.Context, folder string, input io.Reader, name string, args ...string) ([]byte, error) {
	var out, problems bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // G204: no shell, and callers pass only checked names and numbers
	cmd.Stdin, cmd.Stdout, cmd.Stderr, cmd.Dir = input, &out, &problems, folder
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
