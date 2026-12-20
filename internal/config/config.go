// Package config reads the one file that holds everything that differs between people.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/disk"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
)

// ErrMissing says that there's no file yet.
var ErrMissing = errors.New("there's no configuration yet: run `riposte setup`")

// Config is the content of the file, checked and with defaults filled in.
type Config struct {
	// Owners are the people and organizations whose repositories count.
	Owners []string
	// UpdateBots open package updates, besides Renovate and Dependabot.
	UpdateBots pull.UpdateBots
	Teams      board.Teams
	Repos      []Repo

	Calendar week.Calendar
	// RespondWithin is how much working time may pass before something is overdue.
	RespondWithin time.Duration

	Alerts Alerts
	Look   Look
	Keys   Keys
}

// Repo is a repository that sessions can work in.
type Repo struct {
	Name pull.Repository
	// Folder is the checkout, as an absolute path.
	Folder string
	// RexSession is the Rex session where new tabs open.
	RexSession string
}

// Alerts says how to get your attention.
type Alerts struct {
	Notify bool
	Sound  bool
	// Phone lets Claude send its own notifications while the dashboard is open. They reach your phone as well.
	Phone bool
	// Quiet is the part of the day without notifications and sounds. It's empty if there's none.
	Quiet week.Span
}

// Look says how the dashboard looks.
type Look struct {
	Emoji  bool
	Motion bool
}

// Rules are the parts that decide what needs you.
func (c Config) Rules() board.Rules {
	return board.Rules{Teams: c.Teams, Calendar: c.Calendar, RespondWithin: c.RespondWithin, UpdateBots: c.UpdateBots}
}

// Repo finds a repository's settings.
func (c Config) Repo(name pull.Repository) (Repo, bool) {
	for _, repo := range c.Repos {
		if repo.Name.Same(name) {
			return repo, true
		}
	}
	return Repo{}, false
}

// Place says where files are. It follows the XDG rules, which tools on the command line share.
type Place struct {
	Home string
	// Env reads an environment variable.
	Env func(string) string
}

// Path is where the configuration is.
func (p Place) Path() string {
	return filepath.Join(p.folder("XDG_CONFIG_HOME", ".config"), "config.toml")
}

// Data is the folder for the database and the reports.
func (p Place) Data() string { return p.folder("XDG_DATA_HOME", ".local", "share") }

// ClaudeSkills is where Claude Code finds skills for every project.
func (p Place) ClaudeSkills() string {
	base := p.Env("CLAUDE_CONFIG_DIR")
	if !filepath.IsAbs(base) {
		base = filepath.Join(p.Home, ".claude")
	}
	return filepath.Join(base, "skills")
}

// Rex is where Rex reads its configuration.
func (p Place) Rex() string {
	if path := p.Env("REX_CONFIG"); filepath.IsAbs(path) {
		return path
	}
	base := p.Env("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		base = filepath.Join(p.Home, ".config")
	}
	return filepath.Join(base, "rex", "init.lua")
}

func (p Place) folder(variable string, fallback ...string) string {
	base := p.Env(variable)
	if !filepath.IsAbs(base) { // the XDG rules say to ignore a relative path
		base = filepath.Join(append([]string{p.Home}, fallback...)...)
	}
	return filepath.Join(base, "riposte")
}

// Load reads and checks the file.
func Load(path, home string, zone *time.Location) (Config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // G304: the path is the program's own
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, ErrMissing
	}
	if err != nil {
		return Config{}, fmt.Errorf("read the configuration: %w", err)
	}
	config, err := Parse(data, home, zone)
	if err != nil {
		return Config{}, fmt.Errorf("%s has a mistake:\n%w", path, err)
	}
	return config, nil
}

// Create writes the first configuration. It fails when there's a file already.
func Create(path, text, home string) error {
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s is there already", path)
	}
	return save(path, []byte(text), home)
}

// Append adds settings to the end of the file and leaves everything else as it is.
func Append(path, text, home string) error {
	current, err := os.ReadFile(path) //nolint:gosec // G304: the path is the program's own
	if err != nil {
		return fmt.Errorf("read the configuration: %w", err)
	}
	if len(current) > 0 && !bytes.HasSuffix(current, []byte("\n")) {
		current = append(current, '\n')
	}
	return save(path, append(current, text...), home)
}

func save(path string, data []byte, home string) error {
	if _, err := Parse(data, home, time.UTC); err != nil {
		return fmt.Errorf("nothing was saved, because the file would have a mistake:\n%w", err)
	}
	return disk.Write(path, data)
}

// expand turns ~/code into an absolute path.
func expand(folder, home string) (string, error) {
	if folder == "~" || strings.HasPrefix(folder, "~/") {
		folder = filepath.Join(home, folder[1:])
	}
	if !filepath.IsAbs(folder) {
		return "", fmt.Errorf("%q has to start with / or ~/", folder)
	}
	return filepath.Clean(folder), nil
}
