package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/skills"
)

type skillsCommand struct {
	Install installCommand `cmd:"" help:"Install or update the skills for Claude Code."`
	Status  statusCommand  `cmd:"" help:"Show whether the installed skills match this program."`
}

type installCommand struct {
	Replace bool `help:"Replace skills that you edited, without asking. A copy of the old one is kept."`
}

// Run asks about everything first and only then writes, so that a no leaves nothing half done.
func (c installCommand) Run(ctx context.Context, world World) error {
	all, err := world.Skills.Status()
	if err != nil {
		return err
	}
	var todo []skills.Skill
	for _, skill := range all {
		switch {
		case skill.State == skills.Current:
			if err := world.print(skillLine(skill)); err != nil {
				return err
			}
			continue
		case skill.Protected() && !c.Replace:
			if err := world.print(changesText(skill)); err != nil {
				return err
			}
			yes, answered := world.confirm(ctx, "Replace it? A copy of the old one is kept.")
			switch {
			case ctx.Err() != nil:
				return fmt.Errorf("ask before replacing: %w", ctx.Err())
			case !answered:
				return fmt.Errorf("/%s isn't what Riposte wrote, and nobody is here to ask. Nothing was changed. Run this in a terminal, or with --replace", skill.Name)
			case !yes:
				continue
			}
		}
		todo = append(todo, skill)
	}
	return world.install(todo)
}

func (w World) install(todo []skills.Skill) error {
	for _, skill := range todo {
		backup, err := w.Skills.Install(skill, w.Now())
		if err != nil {
			return err
		}
		text := fmt.Sprintf("✅ /%s is installed\n", skill.Name)
		if backup != "" {
			text += "   The old one is in " + backup + "\n"
		}
		if err := w.print(text); err != nil {
			return err
		}
	}
	return nil
}

type statusCommand struct{}

func (statusCommand) Run(world World) error {
	all, err := world.Skills.Status()
	if err != nil {
		return err
	}
	var b strings.Builder
	for _, skill := range all {
		b.WriteString(skillLine(skill))
	}
	return world.print(b.String())
}

const updateHint = "`riposte skills install`"

func skillLine(skill skills.Skill) string {
	name, version := "/"+skill.Name, clean.Line(skill.Version)
	switch skill.State {
	case skills.Missing:
		return fmt.Sprintf("❌ %s isn't installed. Run %s.\n", name, updateHint)
	case skills.Outdated:
		return fmt.Sprintf("💡 %s is from %s. Update it with %s.\n", name, version, updateHint)
	case skills.Edited:
		if skill.Stale {
			return fmt.Sprintf("💡 %s has your own changes and is based on %s. See what's new with %s.\n", name, version, updateHint)
		}
		return fmt.Sprintf("✅ %s is up to date, with your own changes\n", name)
	case skills.Foreign:
		return fmt.Sprintf("💡 %s didn't come from Riposte. Compare it with %s.\n", name, updateHint)
	case skills.Current:
	}
	return fmt.Sprintf("✅ %s is up to date\n", name)
}

// changesText shows what would change. A skill from somewhere else can differ in every line, so it stops at some point.
func changesText(skill skills.Skill) string {
	const most = 80
	lines := skill.Changes()
	why := "has your own changes"
	if skill.State == skills.Foreign {
		why = "didn't come from Riposte"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "/%s %s (%s). Installing would change this:\n\n", skill.Name, why, skill.Path)
	b.WriteString(clean.Text(strings.Join(lines[:min(most, len(lines))], "\n")) + "\n")
	if more := len(lines) - most; more > 0 {
		fmt.Fprintf(&b, "… and %d more lines\n", more)
	}
	return b.String()
}

// offerSkills is the last step of the setup.
func (w World) offerSkills(ctx context.Context, yes bool) error {
	all, err := w.Skills.Status()
	if err != nil {
		return err
	}
	var todo []skills.Skill
	for _, skill := range all {
		switch {
		case skill.Protected() && skill.Stale:
			if err := w.print(skillLine(skill)); err != nil {
				return err
			}
		case skill.State == skills.Missing, skill.State == skills.Outdated:
			todo = append(todo, skill)
		}
	}
	if len(todo) == 0 {
		return nil
	}
	var names []string
	for _, skill := range todo {
		names = append(names, "/"+skill.Name)
	}
	if !yes {
		yes, _ = w.confirm(ctx, fmt.Sprintf("Install %s for Claude Code?", board.And(names)))
	}
	if !yes {
		return errors.Join(ctx.Err(), w.print("You can do it later with "+updateHint+".\n"))
	}
	return w.install(todo)
}

// remindOfSkills tells a session that its skill is from another version of the program. Nothing depends on it, so a
// problem here doesn't matter.
func (w World) remindOfSkills() {
	all, err := w.Skills.Status()
	if err != nil {
		return
	}
	for _, skill := range all {
		if skill.State != skills.Missing && skill.State != skills.Foreign && skill.Stale {
			_, _ = fmt.Fprintf(w.Out, "\nNote for the user: the installed skills don't match this version of Riposte. %s updates them.\n", updateHint)
			return
		}
	}
}
