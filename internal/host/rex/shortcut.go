package rex

import (
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zunh253/riposte/internal/disk"
)

//go:embed riposte.lua
var script string

// mark is how Riposte recognizes its own file.
const mark = "This file is from Riposte: https://github.com/zunh253/riposte"

// ErrForeign is a file in the shortcut's place that Riposte didn't write.
var ErrForeign = errors.New("there's a file that didn't come from Riposte")

// Shortcut is an action for Rex's command palette that lists what needs you. Rex only loads it when its configuration
// says so, and that's yours to change.
type Shortcut struct {
	// Config is the file that has to load it.
	Config string
	// Riposte is the path of this program.
	Riposte string
	// Env are the environment variables that it needs.
	Env map[string]string
}

// Path is the file that the action is in. Rex looks for it next to its configuration.
func (s Shortcut) Path() string { return filepath.Join(filepath.Dir(s.Config), "riposte.lua") }

func (s Shortcut) content() string {
	var env strings.Builder
	for _, name := range slices.Sorted(maps.Keys(s.Env)) {
		fmt.Fprintf(&env, "\n  %s = %s,", name, quoted(s.Env[name]))
	}
	return strings.NewReplacer("{{mark}}", mark, "{{riposte}}", quoted(s.Riposte), "{{env}}", "{"+env.String()+"\n}").Replace(script)
}

// quoted is text as Lua writes it.
func quoted(text string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(text) + `"`
}

// Current reports whether the file is there and up to date.
func (s Shortcut) Current() (bool, error) {
	text, err := os.ReadFile(s.Path())
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("read the shortcut for Rex: %w", err)
	case !strings.Contains(string(text), mark):
		return false, fmt.Errorf("%s: %w", s.Path(), ErrForeign)
	}
	return string(text) == s.content(), nil
}

// Save writes the file. Rex doesn't notice until its configuration loads the file.
func (s Shortcut) Save() error {
	if _, err := s.Current(); err != nil {
		return err
	}
	return disk.Write(s.Path(), []byte(s.content()))
}

// Loaded reports whether Rex's configuration mentions the file.
func (s Shortcut) Loaded() bool {
	text, err := os.ReadFile(s.Config)
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(text)) {
		code, _, _ := strings.Cut(line, "--")
		if strings.Contains(code, "require") && (strings.Contains(code, `"riposte"`) || strings.Contains(code, `'riposte'`)) {
			return true
		}
	}
	return false
}
