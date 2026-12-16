package main

import (
	"errors"
	"strings"
	"testing"
)

func TestRunPrintsTheVersion(t *testing.T) {
	t.Parallel()

	var out strings.Builder
	if err := run(&out, "v1.2.3"); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "riposte v1.2.3\n") {
		t.Errorf("got %q, want it to start with the version", out.String())
	}
}

func TestRunReportsAFailedWrite(t *testing.T) {
	t.Parallel()

	if err := run(brokenWriter{}, "v1.2.3"); !errors.Is(err, errBroken) {
		t.Errorf("got %v, want %v", err, errBroken)
	}
}

var errBroken = errors.New("broken")

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errBroken }
