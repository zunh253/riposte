package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/config"
)

func TestEverythingIsConnected(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	var out strings.Builder
	w := world(config.Place{Home: home, Env: func(string) string { return "" }})
	w.Out = &out
	if code := cli.Run(t.Context(), []string{"--version"}, w); code != cli.ExitFine || !strings.HasPrefix(out.String(), "riposte ") {
		t.Errorf("ended with %d: %s", code, out.String())
	}
	memory, err := w.Memory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := memory.Close(); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(home, ".local", "share", "riposte", "riposte.db")); err != nil {
		t.Error(err)
	}
}
