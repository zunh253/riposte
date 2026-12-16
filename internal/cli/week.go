package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/tui"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

// weekly connects the numbers and the report with everything that they need. Without GitHub, it knows what it knew before.
func (w World) weekly(github weekly.Source, memory Memory, settings config.Config) weekly.Writer {
	return weekly.Writer{
		Source: github, Memory: memory, Owners: settings.Owners, Teams: settings.Teams, Calendar: settings.Calendar, Now: w.Now,
		Pen: w.Pen, Folder: filepath.Join(w.Place.Data(), "reports"),
	}
}

func (b *backend) WeekSoFar(ctx context.Context, of week.Week) (week.Numbers, weekly.State, error) {
	return b.world.weekly(nil, b.memory, b.current()).Numbers(ctx, of)
}

func (b *backend) Week(ctx context.Context, of week.Week) (week.Numbers, error) {
	github, err := b.source()
	if err != nil {
		return week.Numbers{}, err
	}
	return b.world.weekly(github, b.memory, b.current()).Read(ctx, of)
}

func (b *backend) Report(ctx context.Context, of week.Week) (weekly.Report, bool, error) {
	return b.world.weekly(nil, b.memory, b.current()).Latest(ctx, of)
}

func (b *backend) WriteReport(ctx context.Context, of week.Week, list board.List) (weekly.Report, error) {
	github, err := b.source()
	if err != nil {
		return weekly.Report{}, err
	}
	return b.world.weekly(github, b.memory, b.current()).Write(ctx, of, list)
}

func (b *backend) Editor(path string) ([]string, error) { return b.world.Editor(path) }

type weekCommand struct {
	Week string `arg:"" optional:"" help:"Such as 2026-W51. Left out, it's this week."`
}

// Run writes the report about a week, and says where it is.
func (c weekCommand) Run(ctx context.Context, world World) (err error) {
	settings, err := world.settings()
	if err != nil {
		return err
	}
	this := week.Of(world.Now().In(settings.Calendar.Zone))
	of := this
	if c.Week != "" {
		if of, err = week.Parse(c.Week); err != nil {
			return &usageError{err}
		}
	}
	switch {
	case this.Before(of):
		return &usageError{fmt.Errorf("%s is still to come", of)}
	case of.Before(this.Add(-weekly.Back)):
		return &usageError{fmt.Errorf("%s is too long ago. The earliest is %s", of, this.Add(-weekly.Back))}
	}
	memory, err := world.Memory(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()
	github, err := world.GitHub()
	if err != nil {
		return err
	}
	if err := world.print(fmt.Sprintf("Writing the report about week %d, %s…\n", of.Number, of.Days())); err != nil {
		return err
	}

	state, err := listCommand{}.gather(ctx, world, memory, settings)
	if err != nil {
		return err
	}
	claude, _ := world.claude(ctx, memory, settings, tui.Claude{}) // what it does right now isn't in the report
	report, err := world.weekly(github, memory, settings).Write(ctx, of, settings.Rules().Arrange(state.Items(), claude.Work(), world.Now()))
	if err != nil {
		return err
	}
	return world.print(aboutReport(report))
}

func aboutReport(report weekly.Report) string {
	var b strings.Builder
	b.WriteString("📝 " + report.Path + "\n")
	switch {
	case report.Plain != "":
		b.WriteString("It has only the facts, because Claude couldn't be asked: " + report.Plain + ".\n")
	case report.Doubts == 1:
		b.WriteString("One place is marked for you to check.\n")
	case report.Doubts > 1:
		fmt.Fprintf(&b, "%d places are marked for you to check.\n", report.Doubts)
	}
	return b.String()
}
