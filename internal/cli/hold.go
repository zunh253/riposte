package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/follow"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
)

// largestText is more than GitHub takes for a review.
const largestText = 70_000

type holdCommand struct {
	target
	side

	Head     string `required:"" help:"The full ID of the commit you're ready to merge or approve."`
	TextFile string `required:"" type:"existingfile" help:"A file that says what the merge does, or the approval word for word."`
}

// Run waits for the decision.
func (c holdCommand) Run(ctx context.Context, world World) (err error) {
	if !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(c.Head) {
		return &usageError{fmt.Errorf("--head needs the full ID of a commit, not %q", clean.Line(c.Head))}
	}
	text, err := readText(c.TextFile)
	if err != nil {
		return &usageError{err}
	}
	github, memory, err := world.open(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	ref, err := c.find(ctx, world, github)
	if err != nil {
		return err
	}
	stop, err := world.link(ctx, memory, ref, c.Role)
	if err != nil {
		return err
	}
	defer stop()
	seen, _, err := memory.Seen(ctx, ref, c.Role)
	if err != nil {
		return err
	}
	keeper := hold.Keeper{Memory: memory, Answers: memory, Watcher: follow.Watcher{Source: github, Events: world.Events, Now: world.Now}}
	result, err := keeper.Keep(ctx, hold.Hold{Ref: ref, Kind: hold.KindFor(c.Role), Head: c.Head, Text: text}, follow.Wish{Ref: ref, Role: c.Role, Seen: seen})
	if err != nil {
		return err
	}
	return world.answer(ctx, memory, result, c, seen)
}

// answer tells Claude what to do now. The first word is what the skills go by.
func (w World) answer(ctx context.Context, memory Memory, result hold.Result, c holdCommand, seen pull.Seen) error {
	switch result.Outcome {
	case hold.WentAhead:
		next := "Merge exactly this commit."
		switch hold.KindFor(c.Role) {
		case hold.Approve:
			next = "Post the approval with exactly the text you passed."
		case hold.ApproveToMerge:
			next = "Post the approval word for word as you passed it, without the line about the merge, then merge exactly this commit."
		case hold.Merge:
		}
		return w.print(fmt.Sprintf("GO %s\nThe user gave the go-ahead in Riposte. %s\n", c.Head, next))
	case hold.SentBack:
		return w.print(fmt.Sprintf("NOT YET\nThe user says: %s\n", result.Note))
	case hold.Stale:
		why := result.Why
		if why == "" {
			why = "there's news"
		}
		if err := w.print(fmt.Sprintf("STALE: %s. Nothing was decided.\n\n", why)); err != nil {
			return err
		}
		return w.show(ctx, memory, result.PR, c.Role, seen, false)
	case hold.Gone, hold.StillOpen:
	}
	return w.print(fmt.Sprintf("GONE: %s. Don't go on here.\n", result.Why))
}

func readText(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("read the text: %w", err)
	}
	if info.Size() > largestText {
		return "", fmt.Errorf("the text in %s is too long", path)
	}
	data, err := os.ReadFile(path) //nolint:gosec // G304: Claude's own file
	if err != nil {
		return "", fmt.Errorf("read the text: %w", err)
	}
	text := strings.TrimSpace(clean.Text(string(data)))
	if text == "" {
		return "", fmt.Errorf("%s is empty: say what will happen", path)
	}
	return text, nil
}
