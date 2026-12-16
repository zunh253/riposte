package cli

import (
	"context"
	"errors"
	"regexp"

	"github.com/zunh253/riposte/docs"
)

type configCommand struct {
	Docs  configDocsCommand  `cmd:"" help:"Explain every setting."`
	Path  configPathCommand  `cmd:"" help:"Show where the file is."`
	Check configCheckCommand `cmd:"" help:"Check the file and the folders in it, without changing anything."`
}

type configDocsCommand struct{}

// Run prints the page that belongs to this version. Its links have to work outside of the repository.
func (configDocsCommand) Run(world World) error {
	const pages = "https://github.com/zunh253/riposte/blob/main/docs/"
	return world.print(regexp.MustCompile(`\]\(([a-z]+\.md)`).ReplaceAllString(docs.Configuration, "]("+pages+"$1"))
}

type configPathCommand struct{}

func (configPathCommand) Run(world World) error { return world.print(world.Place.Path() + "\n") }

type configCheckCommand struct{}

func (configCheckCommand) Run(ctx context.Context, world World) error {
	text, problems := findingsText(world.Parts.Configuration(ctx))
	if err := world.print(text); err != nil {
		return err
	}
	if problems > 0 {
		return errors.New("the configuration needs fixing")
	}
	return nil
}
