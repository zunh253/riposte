// Riposte shows which pull requests need you, and starts the Claude Code skills that deal with them.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/doctor"
	"github.com/zunh253/riposte/internal/git"
	"github.com/zunh253/riposte/internal/github"
	"github.com/zunh253/riposte/internal/host/rex"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/setup"
	"github.com/zunh253/riposte/internal/skills"
	"github.com/zunh253/riposte/internal/store"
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
			Sessions: rex.Rex{Run: program.Run}.Sessions,
		},
		Skills: claudeSkills,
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
			InRex:   os.Getenv("REX_BLOCK") != "",
			Skills:  claudeSkills.Status,
		},
	}
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(unknown version)"
	}
	return info.Main.Version
}
