package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/doctor"
	"github.com/zunh253/riposte/internal/setup"
)

type setupCommand struct {
	Yes bool `help:"Save without asking."`
}

func (c setupCommand) Run(ctx context.Context, world World) error {
	path, home := world.Place.Path(), world.Place.Home
	var current *config.Config
	switch settings, err := config.Load(path, home, world.Zone); {
	case err == nil:
		current = &settings
	case !errors.Is(err, config.ErrMissing):
		return err
	}
	github, err := world.GitHub()
	if err != nil {
		return err
	}
	sources := world.Local
	sources.Recent = github.Recent
	_, _ = fmt.Fprintln(world.Err, "🔎 Looking at your pull requests and folders…")
	proposal, err := setup.Propose(ctx, sources, current, home, world.Now())
	if err != nil {
		return err
	}
	if err := world.print(proposalText(proposal, path)); err != nil {
		return err
	}
	if proposal.Text != "" {
		if err := c.save(ctx, world, proposal, path); err != nil {
			return err
		}
	}
	if err := world.offerSkills(ctx, c.Yes); err != nil {
		return err
	}
	return world.offerShortcut(ctx, c.Yes)
}

func (c setupCommand) save(ctx context.Context, world World, proposal setup.Proposal, path string) error {
	if !c.Yes {
		yes, _ := world.confirm(ctx, "Save this?")
		if ctx.Err() != nil {
			return fmt.Errorf("ask before saving: %w", ctx.Err())
		}
		if !yes {
			return world.print("Nothing was saved.\n")
		}
	}
	save := config.Create
	if proposal.Addition {
		save = config.Append
	}
	if err := save(path, proposal.Text, world.Place.Home); err != nil {
		return err
	}
	return world.print("✅ Saved. `riposte doctor` checks that everything works.\n")
}

func proposalText(proposal setup.Proposal, path string) string {
	var b strings.Builder
	switch {
	case proposal.Text == "":
		fmt.Fprintf(&b, "✅ %s has everything already.\n", path)
	case proposal.Addition:
		fmt.Fprintf(&b, "This would go to the end of %s:\n\n%s\n", path, strings.TrimPrefix(proposal.Text, "\n"))
	default:
		fmt.Fprintf(&b, "This would be your %s:\n\n%s\n", path, proposal.Text)
	}
	for _, note := range proposal.Notes {
		fmt.Fprintf(&b, "💡 %s\n", note)
	}
	return b.String()
}

// confirm asks a question. Only a clear yes counts, and a closed input is no answer at all.
func (w World) confirm(ctx context.Context, question string) (yes, answered bool) {
	_, _ = fmt.Fprintf(w.Out, "\n%s [y/N] ", question)
	answer := make(chan string, 1)
	go func() {
		line, _ := w.answers.ReadString('\n')
		answer <- line
	}()
	select {
	case line := <-answer:
		text := strings.ToLower(strings.TrimSpace(line))
		return text == "y" || text == "yes", line != ""
	case <-ctx.Done(): // reading can't be interrupted, so leave it behind
		return false, false
	}
}

type doctorCommand struct{}

func (doctorCommand) Run(ctx context.Context, world World) error {
	_, _ = fmt.Fprintln(world.Err, "🔎 Checking…")
	findings := doctor.Check(ctx, world.Parts)
	text, problems := findingsText(findings)
	if err := world.print(text); err != nil {
		return err
	}
	if problems > 0 {
		return fmt.Errorf("%d of %d parts need fixing", problems, len(findings))
	}
	return nil
}

// findingsText has a line for each finding, and one below it for how to fix it.
func findingsText(findings []doctor.Finding) (text string, problems int) {
	width := 0
	for _, f := range findings {
		width = max(width, len(f.Part))
		if f.Level == doctor.Problem {
			problems++
		}
	}
	var b strings.Builder
	for _, f := range findings {
		mark := map[doctor.Level]string{doctor.Good: "✅", doctor.Hint: "💡", doctor.Problem: "❌"}[f.Level]
		indent := strings.Repeat(" ", width+5)
		fmt.Fprintf(&b, "%s %-*s  %s\n", mark, width, f.Part, strings.ReplaceAll(f.Text, "\n", "\n"+indent))
		if f.Fix != "" {
			fmt.Fprintf(&b, "%s%s\n", indent, f.Fix)
		}
	}
	return b.String(), problems
}
