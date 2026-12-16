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
	"github.com/zunh253/riposte/internal/git"
	"github.com/zunh253/riposte/internal/github"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	code := cli.Run(ctx, os.Args[1:], world())
	stop()
	os.Exit(code)
}

// world connects the commands to the real GitHub, database and programs.
func world() cli.World {
	return cli.World{
		Out: os.Stdout, Err: os.Stderr,
		Version: buildVersion(),
		Now:     time.Now,
		Zone:    time.Local,
		GitHub:  func() (cli.GitHub, error) { return github.New() },
		Memory: func(ctx context.Context) (cli.Memory, error) {
			path, err := databasePath()
			if err != nil {
				return nil, err
			}
			return store.Open(ctx, path)
		},
		Events:   github.Events{Run: program.Run},
		Checkout: git.Checkout{Run: program.Run},
	}
}

func databasePath() (string, error) {
	folder := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(folder) { // the XDG rules say to ignore a relative path
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find the place for the database: %w", err)
		}
		folder = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(folder, "riposte", "riposte.db"), nil
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" {
		return "(unknown version)"
	}
	return info.Main.Version
}
