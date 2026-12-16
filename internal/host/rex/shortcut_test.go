package rex_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/host/rex"
)

func TestShortcut(t *testing.T) {
	t.Parallel()
	config := filepath.Join(t.TempDir(), "rex", "init.lua")
	s := rex.Shortcut{Config: config, Riposte: `/home/robin/my "tools"/riposte`, Env: map[string]string{"PATH": "/opt/bin:/bin", "GH_CONFIG_DIR": `C:\gh`}}
	current := func(want bool) {
		t.Helper()
		if got, err := s.Current(); got != want || err != nil {
			t.Errorf("current: %v, %v", got, err)
		}
	}
	current(false)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	current(true)
	text, err := os.ReadFile(s.Path())
	if err != nil || !strings.Contains(string(text), `local riposte = "/home/robin/my \"tools\"/riposte"`) ||
		!strings.Contains(string(text), "local env = {\n  GH_CONFIG_DIR = \"C:\\\\gh\",\n  PATH = \"/opt/bin:/bin\",\n}\n") || strings.Contains(string(text), "{{") {
		t.Errorf("wrote %s, %v", text, err)
	}

	s.Riposte = "/elsewhere/riposte"
	current(false)
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	current(true)

	if err := os.WriteFile(s.Path(), []byte("-- mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Current(); !errors.Is(err, rex.ErrForeign) {
		t.Errorf("somebody else's file: %v", err)
	}
	if err := s.Save(); !errors.Is(err, rex.ErrForeign) {
		t.Errorf("replaced somebody else's file: %v", err)
	}
}

func TestShortcutIsLoaded(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]bool{
		"":                                   false,
		"require(\"riposte\")\n":             true,
		"require 'riposte' -- what needs me": true,
		"-- require(\"riposte\")":            false,
		"require(\"riposte-like\")":          false,
		"rex.bind(\"cmd+u\", \"riposte\")":   false,
	} {
		config := filepath.Join(t.TempDir(), "init.lua")
		if err := os.WriteFile(config, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := (rex.Shortcut{Config: config}).Loaded(); got != want {
			t.Errorf("%q: got %v", text, got)
		}
	}
	if (rex.Shortcut{Config: filepath.Join(t.TempDir(), "init.lua")}).Loaded() {
		t.Error("loaded without a configuration")
	}
}

// Rex itself checks the script where it's installed.
func TestRexAcceptsTheShortcut(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("rex"); err != nil {
		t.Skip("Rex isn't installed")
	}
	s := rex.Shortcut{Config: filepath.Join(t.TempDir(), "init.lua"), Riposte: `/home/robin/my "tools"/riposte`, Env: map[string]string{"PATH": "/bin"}}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	out, err := exec.CommandContext(t.Context(), "rex", "config", "check", s.Path()).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "actions: 1\n") || strings.Contains(string(out), "warn") {
		t.Errorf("%v\n%s", err, out)
	}
}

func TestFront(t *testing.T) {
	t.Parallel()
	s := &screen{}
	room, window, err := rex.Rex{Run: s.run}.Front(t.Context(), "block:far")
	if room != "session:2" || window != "window:2" || err != nil {
		t.Errorf("got %s, %s, %v", room, window, err)
	}
	s.fail = map[string]error{"rex focus": errors.New("closed")}
	if _, _, err := (rex.Rex{Run: s.run}).Front(t.Context(), "block:far"); err == nil {
		t.Error("a closed tab can't be in front")
	}
}
