// Package doctor checks that all the parts Riposte relies on work together.
package doctor

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/skills"
)

// Level says how bad a finding is.
type Level int

// The levels. Only a Problem makes the check fail.
const (
	Good Level = iota
	Hint
	Problem
)

// Finding is the result of one check.
type Finding struct {
	Level Level
	Part  string
	Text  string
	// Fix says what to do about it. Only a good result has none.
	Fix string
}

// Parts are what gets checked.
type Parts struct {
	Viewer func(ctx context.Context) (pull.Person, error)
	Run    program.Runner
	Config func() (config.Config, error)
	Origin func(ctx context.Context, folder string) (pull.Repository, error)
	// Private are files and folders that nobody else should be able to read. They don't have to exist.
	Private []string
	InRex   bool
	Skills  func() ([]skills.Skill, error)
}

// Check runs all the checks at the same time and returns the results in a fixed order.
func Check(ctx context.Context, parts Parts) []Finding {
	checks := []func(context.Context) []Finding{parts.github, parts.gh, parts.claude, parts.skills, parts.terminal, parts.Configuration, parts.private}
	results := make([][]Finding, len(checks))
	var group sync.WaitGroup
	for i, check := range checks {
		group.Go(func() { results[i] = check(ctx) })
	}
	group.Wait()

	var all []Finding
	for _, findings := range results {
		all = append(all, findings...)
	}
	return all
}

func (p Parts) github(ctx context.Context) []Finding {
	const part = "GitHub"
	me, err := p.Viewer(ctx)
	switch {
	case errors.Is(err, pull.ErrSignedOut):
		return one(Problem, part, "you're signed out", "Run `gh auth login`.")
	case err != nil:
		return one(Problem, part, err.Error(), "Nothing works without GitHub.")
	}
	return one(Good, part, "signed in as "+me.Login, "")
}

func (p Parts) gh(ctx context.Context) []Finding {
	const part = "GitHub CLI"
	version, err := p.version(ctx, "gh")
	if err != nil {
		return one(Problem, part, err.Error(), "The skills need it: https://cli.github.com")
	}
	if _, err := p.Run(ctx, "gh", "event", "--help"); err != nil {
		return one(Hint, part, version+" can't listen for events, so news arrives a few minutes late", "Update it, for instance with `brew upgrade gh`.")
	}
	return one(Good, part, version, "")
}

func (p Parts) claude(ctx context.Context) []Finding {
	const part = "Claude Code"
	version, err := p.version(ctx, "claude")
	if err != nil {
		return one(Problem, part, err.Error(), "It does the reviews and fixes: https://claude.com/claude-code")
	}
	if _, err := p.Run(ctx, "claude", "agents", "--json"); err != nil {
		return one(Problem, part, version+" can't list its sessions, so Riposte wouldn't know what Claude is doing", "Update it with `claude update`.")
	}
	return one(Good, part, version, "")
}

func (p Parts) skills(context.Context) []Finding {
	const part, fix = "Skills", "Run `riposte skills install`."
	all, err := p.Skills()
	if err != nil {
		return one(Problem, part, err.Error(), fix)
	}
	var names, missing, old []string
	level := Hint
	for _, skill := range all {
		name := "/" + skill.Name
		names = append(names, name)
		switch {
		case skill.State == skills.Missing:
			missing = append(missing, name)
			if skill.Name != skills.Helper {
				level = Problem
			}
		case skill.Stale:
			old = append(old, name)
		}
	}
	var wrong []string
	if len(missing) > 0 {
		wrong = append(wrong, board.And(missing)+" missing")
	}
	if len(old) > 0 {
		wrong = append(wrong, board.And(old)+" from another version")
	}
	switch {
	case len(wrong) > 0:
		return one(level, part, strings.Join(wrong, ", "), fix)
	case len(names) == 1:
		return one(Good, part, names[0]+" is up to date", "")
	}
	return one(Good, part, board.And(names)+" are up to date", "")
}

func (p Parts) terminal(ctx context.Context) []Finding {
	const part = "Terminal"
	if p.InRex {
		return one(Good, part, "Rex, so sessions open as tabs", "")
	}
	if _, err := p.version(ctx, "rex"); err == nil {
		return one(Hint, part, "Rex is installed, but this isn't it", "Open Riposte in Rex to get sessions as tabs.")
	}
	return one(Hint, part, "sessions will run in the background", "With Rex they open as tabs: https://www.superlogical.com/rex")
}

// Configuration checks the file and the folders in it. It also says for whom Claude finishes by itself, because that
// shouldn't happen without you knowing.
func (p Parts) Configuration(ctx context.Context) []Finding {
	const part = "Configuration"
	settings, err := p.Config()
	switch {
	case errors.Is(err, config.ErrMissing):
		return one(Problem, part, "there's none yet", "Run `riposte setup`.")
	case err != nil:
		return one(Problem, part, err.Error(), "Correct it in an editor.")
	}
	text := count(len(settings.Teams), "team", "teams") + ", " + count(len(settings.Repos), "repository", "repositories")
	if auto := settings.Teams.Auto(); len(auto) > 0 {
		text += ". Claude merges and approves by itself for " + board.And(auto)
	}
	out := one(Good, part, text, "")
	for _, repo := range settings.Repos {
		if text := p.folder(ctx, repo); text != "" {
			out = append(out, Finding{Hint, repo.Name.String(), text, "Correct its folder in the configuration to start sessions there."})
		}
	}
	return out
}

// folder says what's wrong with a repository's folder, or nothing.
func (p Parts) folder(ctx context.Context, repo config.Repo) string {
	if info, err := os.Stat(repo.Folder); err != nil || !info.IsDir() {
		return repo.Folder + " isn't there"
	}
	origin, err := p.Origin(ctx, repo.Folder)
	switch {
	case err != nil:
		return repo.Folder + " is no clone from GitHub"
	case !origin.Same(repo.Name):
		return fmt.Sprintf("%s is a clone of %s", repo.Folder, origin)
	}
	return ""
}

func (p Parts) private(context.Context) []Finding {
	const part = "Privacy"
	var open []string
	for _, path := range p.Private {
		info, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil || info.Mode().Perm()&0o077 != 0 {
			open = append(open, path)
		}
	}
	if len(open) > 0 {
		return one(Hint, part, "others on this computer may read "+strings.Join(open, " and "), "Run `chmod go= "+strings.Join(open, " ")+"`.")
	}
	return one(Good, part, "only you can read Riposte's files", "")
}

// version returns the first line of what a program says about its version.
func (p Parts) version(ctx context.Context, name string) (string, error) {
	out, err := p.Run(ctx, name, "--version")
	if err != nil {
		return "", err
	}
	first, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return clean.Line(first), nil
}

func one(level Level, part, text, fix string) []Finding { return []Finding{{level, part, text, fix}} }

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
