// Riposte shows which pull requests need you, and starts the Claude Code skills that deal with them.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/charmbracelet/x/term"
	"github.com/google/uuid"

	"github.com/zunh253/riposte/internal/claude"
	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/doctor"
	"github.com/zunh253/riposte/internal/git"
	"github.com/zunh253/riposte/internal/github"
	"github.com/zunh253/riposte/internal/host"
	"github.com/zunh253/riposte/internal/host/rex"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/setup"
	"github.com/zunh253/riposte/internal/skills"
	"github.com/zunh253/riposte/internal/store"
	"github.com/zunh253/riposte/internal/tui"
	content "github.com/zunh253/riposte/skills"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "find your home folder:", err)
		os.Exit(cli.ExitFailed)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	code := cli.Run(ctx, os.Args[1:], world(config.Place{Home: home, Env: os.Getenv}))
	stop()
	os.Exit(code)
}

// world connects the commands to the real GitHub, database and programs.
func world(place config.Place) cli.World {
	checkout := git.Checkout{Run: program.Run}
	claudeSkills := skills.Skills{
		Content: content.Content, Folder: place.ClaudeSkills(), Backups: filepath.Join(place.Data(), "old-skills"), Version: buildVersion(),
	}
	terminal := rex.Rex{Run: program.Run, Here: os.Getenv("REX_BLOCK")}
	var shortcut cli.Shortcut
	if path := self(); terminal.Here != "" && len(path) > 0 {
		shortcut = rex.Shortcut{Config: place.Rex(), Riposte: path[0], Env: surroundings(os.Getenv)}
	}
	remote := os.Getenv("SSH_CONNECTION") != ""
	browser := host.Browser{Run: program.Run, System: runtime.GOOS, Remote: remote}
	if terminal.Here != "" {
		browser.Device = terminal.Browse
	}
	assistant := claude.Claude{Run: program.Run, Elsewhere: program.In}
	return cli.World{
		In: os.Stdin, Out: os.Stdout, Err: os.Stderr,
		Version: buildVersion(),
		Now:     time.Now,
		Zone:    time.Local,
		GitHub:  func() (cli.GitHub, error) { return github.New() },
		Memory: func(ctx context.Context) (cli.Memory, error) {
			return store.Open(ctx, filepath.Join(place.Data(), "riposte.db"))
		},
		Events: github.Events{Run: program.Run},

		Checkout: checkout,
		Place:    place,
		Local: setup.Sources{
			Folders:  func(ctx context.Context) []git.Folder { return checkout.Folders(ctx, ".", place.Home) },
			Sessions: terminal.Sessions,
		},
		Skills: claudeSkills,
		Inside: cli.Inside{Claude: os.Getenv("CLAUDE_CODE_SESSION_ID"), Tab: terminal.Here},
		Desk: func(memory session.Memory, settings config.Config) session.Desk {
			return session.Desk{
				Memory: memory, Running: assistant.Sessions, Tabs: terminal, Background: assistant,
				InRex: terminal.Here != "", Config: settings, Now: time.Now, NewID: uuid.NewString,
				Skill: claudeSkills.Installed,
			}
		},
		Hand:      program.Hand,
		Terminal:  term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd()),
		Dashboard: tui.Run,
		Browse:    browser.Open,
		Self:      self(),
		Shortcut:  shortcut,
		Announcer: host.Announcer{
			Run: program.Run, System: runtime.GOOS, Remote: remote, Folder: filepath.Join(place.Data(), "sounds"),
		},
		Pen:    claude.Pen{Feed: program.Feed, Folder: os.TempDir()},
		Editor: host.Editor{Env: os.Getenv, System: runtime.GOOS, Remote: remote}.Command,
		Front:  terminal.Front,
		Parts: doctor.Parts{
			Viewer: func(ctx context.Context) (pull.Person, error) {
				client, err := github.New()
				if err != nil {
					return pull.Person{}, err
				}
				return client.Viewer(ctx)
			},
			Run:     program.Run,
			Config:  func() (config.Config, error) { return config.Load(place.Path(), place.Home, time.Local) },
			Origin:  checkout.Origin,
			Private: []string{place.Path(), place.Data()},
			InRex:   terminal.Here != "",
			Skills:  claudeSkills.Status,
		},
	}
}

// surroundings are the parts of your shell's environment that Riposte needs when Rex starts it. Secrets aren't among them.
func surroundings(getenv func(string) string) map[string]string {
	env := map[string]string{"PATH": program.Folders("gh", "claude", "rex", "git")}
	for _, name := range []string{"CLAUDE_CONFIG_DIR", "GH_CONFIG_DIR", "XDG_CONFIG_HOME", "XDG_DATA_HOME"} {
		if value := getenv(name); value != "" {
			env[name] = value
		}
	}
	return env
}

// self is the command that brings the dashboard back after a restart of the terminal.
func self() []string {
	path, err := os.Executable()
	if err != nil {
		return nil // then it doesn't come back by itself
	}
	return []string{program.Lasting(path)}
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(unknown version)"
	}
	return info.Main.Version
}
