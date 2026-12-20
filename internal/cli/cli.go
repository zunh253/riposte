// Package cli holds the commands. People and the Claude Code skills use them.
package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/alecthomas/kong"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/doctor"
	"github.com/zunh253/riposte/internal/follow"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/setup"
	"github.com/zunh253/riposte/internal/skills"
	"github.com/zunh253/riposte/internal/tui"
	"github.com/zunh253/riposte/internal/weekly"
)

// How the program ends. The skills rely on these numbers.
const (
	ExitFine        = 0
	ExitFailed      = 1
	ExitUsage       = 2
	ExitSignedOut   = 3
	ExitInterrupted = 130
)

// GitHub is what the commands read from GitHub.
type GitHub interface {
	follow.Source
	gather.Source
	weekly.Source
	Timeline(ctx context.Context, ref pull.Ref) (pull.Timeline, error)
	ForBranch(ctx context.Context, repository pull.Repository, branch string) (pull.Ref, error)
	Recent(ctx context.Context, since time.Time) ([]pull.Summary, error)
}

// Events is how the commands hear about changes.
type Events interface {
	follow.Events
	Stop(ctx context.Context, ref pull.Ref) error
}

// Memory is what the commands remember between two runs.
type Memory interface {
	Seen(ctx context.Context, ref pull.Ref, role pull.Role) (pull.Seen, bool, error)
	SaveSeen(ctx context.Context, ref pull.Ref, role pull.Role, seen pull.Seen, now time.Time) error
	Forget(ctx context.Context, ref pull.Ref) error
	HoldsOf(ctx context.Context, ref pull.Ref) ([]hold.Hold, error)
	hold.Memory
	session.Memory
	session.Linker
	gather.Memory
	weekly.Memory
	Questions
	UnlinkSession(ctx context.Context, ref pull.Ref, claude string, now time.Time) error
	Decide(ctx context.Context, id int64, decision hold.Decision, note string, now time.Time) error
	// DashboardOpen reports whether a dashboard is open. DashboardHere is its sign of life, and DashboardGone its end.
	DashboardOpen(ctx context.Context, now time.Time) (bool, error)
	DashboardHere(ctx context.Context, now time.Time) error
	DashboardGone(ctx context.Context) error
	// Announce remembers what you've been told of, and returns what's new of it.
	Announce(ctx context.Context, now alert.Known, at time.Time) (first map[string]bool, err error)
	Announced(ctx context.Context) (alert.Known, error)
	// Version changes when another process changes something.
	Version(ctx context.Context) (int64, error)
	Close() error
}

// Announcer gets your attention. It fails where you wouldn't notice.
type Announcer interface {
	Notify(ctx context.Context, it alert.Alert) error
	Play(ctx context.Context, kind alert.Kind) error
}

// Checkout is the Git folder that a command runs in.
type Checkout interface {
	Current(ctx context.Context) (pull.Repository, string, error)
}

// World is everything outside the program that commands need. What takes time or can fail is made on first use.
type World struct {
	In       io.Reader
	Out, Err io.Writer
	Version  string
	Now      func() time.Time
	Zone     *time.Location
	GitHub   func() (GitHub, error)
	Memory   func(ctx context.Context) (Memory, error)
	Events   Events
	Checkout Checkout
	// Place says where the configuration and the data are.
	Place config.Place
	// Local is what setup reads from this computer.
	Local setup.Sources
	// Parts are what doctor checks.
	Parts  doctor.Parts
	Skills skills.Skills
	// Inside is the Claude session that the command runs in.
	Inside Inside
	// Desk starts and finds Claude sessions.
	Desk func(memory session.Memory, settings config.Config) session.Desk
	// Hand gives this terminal to another program until that ends.
	Hand func(ctx context.Context, command []string) error
	// Terminal says that In and Out are a terminal, and not a file or another program.
	Terminal bool
	// Dashboard shows the dashboard until you quit it.
	Dashboard func(ctx context.Context, backend tui.Backend, options tui.Options) error
	// Browse opens a page on the device that you're using.
	Browse func(ctx context.Context, page string) error
	// Announcer gets your attention with the tools of the system.
	Announcer Announcer
	// Pen writes the sentences of a report.
	Pen weekly.Pen
	// Editor is the command that opens a text file for you.
	Editor func(path string) ([]string, error)
	// Self is the command that starts this program again.
	Self []string
	// Shortcut is nil outside of Rex.
	Shortcut Shortcut
	// Front brings a Rex tab to the front in its session, and returns the session and the window.
	Front func(ctx context.Context, tab string) (room, window string, err error)

	// answers reads In line by line. There's only one, because a reader takes more than it returns.
	answers *bufio.Reader
}

type commands struct {
	Dashboard dashboardCommand `cmd:"" default:"withargs" help:"Show the dashboard. This is also what riposte does without a command."`
	List      listCommand      `cmd:"" help:"Show which pull requests need you."`
	Week      weekCommand      `cmd:"" help:"Write the report about a week."`

	State   stateCommand   `cmd:"" help:"Show what a pull request needs now, and remember it as seen."`
	Watch   watchCommand   `cmd:"" help:"Wait until there's news, then show it."`
	Hold    holdCommand    `cmd:"" help:"Wait until the user gives the go-ahead for a merge or an approval."`
	Ask     askCommand     `cmd:"" help:"Ask the user something that only a person can decide, and go on."`
	History historyCommand `cmd:"" help:"Show who did what, and when."`
	Done    doneCommand    `cmd:"" help:"Stop following a pull request."`

	Start    startCommand    `cmd:"" help:"Start Claude on a pull request: attack a teammate's, or defend your own."`
	Sessions sessionsCommand `cmd:"" help:"Show what Claude is doing."`
	Go       goCommand       `cmd:"" help:"Go to the Claude session of a pull request."`
	Stop     stopCommand     `cmd:"" help:"Stop the Claude session of a pull request."`

	Alert  alertCommand  `cmd:"" help:"Try out how an alert looks and sounds."`
	Setup  setupCommand  `cmd:"" help:"Propose a configuration, and save it if you agree."`
	Doctor doctorCommand `cmd:"" help:"Check that everything works."`
	Config configCommand `cmd:"" help:"Explain, find and check the configuration."`
	Skills skillsCommand `cmd:"" help:"The Claude Code skills that come with Riposte."`

	Palette paletteCommand `cmd:"" hidden:"" help:"What Rex's command palette shows and does."`

	Version kong.VersionFlag `help:"Show the version."`
}

// Run executes one command and returns the number to exit with.
func Run(ctx context.Context, args []string, world World) int {
	world.answers = bufio.NewReader(world.In)
	var grammar commands
	ended := false
	parser, err := kong.New(&grammar,
		kong.Name("riposte"),
		kong.Description("Know which pull requests need you, and let Claude do the rounds."),
		kong.Writers(world.Out, world.Err),
		kong.Vars{"version": "riposte " + world.Version},
		kong.ConfigureHelp(kong.HelpOptions{Compact: true}),
		kong.BindTo(ctx, (*context.Context)(nil)),
		kong.Bind(world),
		// --help and --version want to end the program right here. Ending is up to main.
		kong.Exit(func(int) { ended = true }),
	)
	if err != nil {
		return world.fail(err, ExitFailed)
	}
	command, err := parser.Parse(args)
	if ended {
		return ExitFine
	}
	if err != nil {
		return world.fail(fmt.Errorf("%w\nRun `riposte --help` to see the commands", err), ExitUsage)
	}
	err = command.Run()
	switch {
	case err == nil:
		return ExitFine
	case errors.Is(err, context.Canceled):
		return ExitInterrupted
	case errors.Is(err, pull.ErrSignedOut):
		return world.fail(err, ExitSignedOut)
	}
	if _, ok := errors.AsType[*usageError](err); ok {
		return world.fail(err, ExitUsage)
	}
	return world.fail(err, ExitFailed)
}

// settings reads the configuration.
func (w World) settings() (config.Config, error) {
	return config.Load(w.Place.Path(), w.Place.Home, w.Zone)
}

func (w World) fail(err error, code int) int {
	_, _ = fmt.Fprintln(w.Err, err)
	return code
}

// usageError says that the command was called the wrong way.
type usageError struct{ error }

func (e *usageError) Unwrap() error { return e.error }

// target is the pull request that a command is about.
type target struct {
	PR string `arg:"" optional:"" name:"pr" help:"A GitHub link or owner/repo#123. Left out, it's the pull request of the current branch."`
}

func (t target) find(ctx context.Context, world World, github GitHub) (pull.Ref, error) {
	if t.PR != "" {
		ref, err := pull.ParseRef(t.PR)
		if err != nil {
			return pull.Ref{}, &usageError{err}
		}
		return ref, nil
	}
	repository, branch, err := world.Checkout.Current(ctx)
	if err != nil {
		return pull.Ref{}, err
	}
	return github.ForBranch(ctx, repository, branch)
}

type side struct {
	Role pull.Role `required:"" enum:"author,reviewer,lander" help:"Your side: author, reviewer, or lander for a package update that you review and merge."`
}
