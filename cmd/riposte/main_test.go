package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/cli"
)

func TestTheDatabaseFollowsTheXDGRules(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	for given, want := range map[string]string{
		"":           filepath.Join(home, ".local", "share", "riposte", "riposte.db"),
		"relative":   filepath.Join(home, ".local", "share", "riposte", "riposte.db"),
		"/srv/share": "/srv/share/riposte/riposte.db",
	} {
		t.Setenv("XDG_DATA_HOME", given)
		if got, err := databasePath(); err != nil || got != want {
			t.Errorf("%q: got %s, %v", given, got, err)
		}
	}
}

func TestEverythingIsConnected(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out strings.Builder
	w := world()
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
}
