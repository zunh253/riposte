package setup

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/git"
	"github.com/zunh253/riposte/internal/pull"
)

// lookBack is how far back pull requests say something about what you work on now.
const lookBack = 90 * 24 * time.Hour

// Sources is where the proposal comes from.
type Sources struct {
	Recent   func(ctx context.Context, since time.Time) ([]pull.Summary, error)
	Folders  func(ctx context.Context) []git.Folder
	Sessions func(ctx context.Context) ([]string, error)
}

// Proposal is what setup would save.
type Proposal struct {
	// Text is the whole file, or what to add to an existing one. It's empty when nothing is missing.
	Text string
	// Addition says that the text goes to the end of the existing file.
	Addition bool
	// Notes are worth knowing before saving.
	Notes []string
}

// ErrNothingFound says that there's nothing to propose from.
var ErrNothingFound = errors.New("you have no pull requests from the last 90 days to learn from. Write the file by hand: https://github.com/zunh253/riposte/blob/main/docs/architecture.md#configuration")

// Propose works out the configuration. Pass the current one, or nil if there's none.
func Propose(ctx context.Context, sources Sources, current *config.Config, home string, now time.Time) (Proposal, error) {
	work, err := sources.Recent(ctx, now.Add(-lookBack))
	if err != nil {
		return Proposal{}, err
	}
	sessions, err := sources.Sessions(ctx)
	if err != nil {
		sessions = nil // there's no Rex here, and that's fine
	}

	if current == nil {
		if len(work) == 0 {
			return Proposal{}, ErrNothingFound
		}
		found := makeGuess(work, sources.Folders(ctx), sessions)
		return Proposal{Text: found.file(home), Notes: found.missingNote()}, nil
	}

	isYours := func(owner string) bool {
		return slices.ContainsFunc(current.Owners, func(o string) bool { return strings.EqualFold(o, owner) })
	}
	var notes []string
	for _, owner := range makeGuess(work, nil, nil).owners {
		if !isYours(owner) {
			notes = append(notes, fmt.Sprintf("You also have pull requests in %s. Add it to owners to see them.", owner))
		}
	}
	work = slices.DeleteFunc(work, func(pr pull.Summary) bool { return !isYours(pr.Ref.Owner) })
	found := makeGuess(work, sources.Folders(ctx), sessions)
	found.missing = slices.DeleteFunc(found.missing, func(r pull.Repository) bool { _, known := current.Repo(r); return known })
	return Proposal{Text: found.additions(*current, home), Addition: true, Notes: append(notes, found.missingNote()...)}, nil
}

func (g guess) missingNote() []string {
	if len(g.missing) == 0 {
		return nil
	}
	var names []string
	for _, repository := range g.missing {
		names = append(names, repository.String())
	}
	return []string{"No folder found for " + strings.Join(names, ", ") + ". You'll see their pull requests, but can't start sessions there."}
}
