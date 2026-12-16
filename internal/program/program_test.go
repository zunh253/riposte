package program_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/program"
)

// The test program plays the other program: it's the only one that's surely there on every system.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "play" {
		play(os.Args[2], os.Args[3:])
	}
	os.Exit(m.Run())
}

func play(part string, args []string) {
	switch part {
	case "echo":
		_, _ = os.Stdout.WriteString(strings.Join(args, "|"))
		os.Exit(0)
	case "fail":
		_, _ = os.Stderr.WriteString("\x1b[31mno\x1b[0m\nway\n")
		os.Exit(8)
	case "fail at length":
		_, _ = os.Stderr.WriteString(strings.Repeat("ä", 5000))
		os.Exit(1)
	case "sleep":
		time.Sleep(time.Minute)
	}
}

func self(t *testing.T) string {
	t.Helper()
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunPassesArgumentsUnchanged(t *testing.T) {
	t.Parallel()
	hostile := []string{"$(id)", "`id`", "a; rm -rf /", "a b", "", "*", "'\"\\"}
	got, err := program.Run(t.Context(), self(t), append([]string{"play", "echo"}, hostile...)...)
	if err != nil || string(got) != strings.Join(hostile, "|") {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestRunReportsFailures(t *testing.T) {
	t.Parallel()
	_, err := program.Run(t.Context(), self(t), "play", "fail")
	var failed *program.Error
	if !errors.As(err, &failed) || failed.Code != 8 || failed.Message != "no way" {
		t.Errorf("got %v", err)
	}
	_, err = program.Run(t.Context(), self(t), "play", "fail at length")
	if !errors.As(err, &failed) || len([]rune(failed.Message)) != 601 {
		t.Errorf("got %d characters", len([]rune(failed.Message)))
	}
	if _, err = program.Run(t.Context(), "surely-not-installed"); err == nil || !strings.Contains(err.Error(), "isn't installed") {
		t.Errorf("got %v", err)
	}
	if got := (&program.Error{Name: "gh", Code: 4}).Error(); got != "gh ended with code 4" {
		t.Errorf("got %q", got)
	}
}

func TestRunStopsWhenAsked(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := program.Run(ctx, self(t), "play", "sleep"); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got %v", err)
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Errorf("took %v", took)
	}
}
