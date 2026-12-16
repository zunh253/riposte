package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/gather"
)

// freshEnough is how old a list may be that's printed without asking GitHub again.
const freshEnough = 30 * time.Second

type listCommand struct {
	JSON  bool   `help:"For scripts."`
	Team  string `help:"Only this team, by the key of its issues." placeholder:"KEY"`
	Known bool   `help:"Show what's known already, without asking GitHub."`
}

// Run prints the same list as the dashboard.
func (c listCommand) Run(ctx context.Context, world World) (err error) {
	settings, err := world.settings()
	if err != nil {
		return err
	}
	if c.Team != "" && !settings.Teams.Has(c.Team) {
		return &usageError{fmt.Errorf("there's no team %q in the configuration", c.Team)}
	}
	memory, err := world.Memory(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	state, failure := c.gather(ctx, world, memory, settings)
	if failure != nil {
		if state.At.IsZero() {
			return failure
		}
		failure = fmt.Errorf("this list is from %s: %w", state.At.In(world.Zone).Format(clock), failure)
	}
	// Not knowing what Claude does is no reason to show nothing.
	work, unknown := world.work(ctx, memory, settings)
	list := settings.Rules().Arrange(state.Items(), work, world.Now())
	if c.Team != "" {
		list = list.Of(strings.ToUpper(c.Team))
	}
	write := listText
	if c.JSON {
		write = listJSON
	}
	text, err := write(list, state.At, world)
	if err != nil {
		return err
	}
	return errors.Join(world.print(text), failure, unknown)
}

// gather returns the list as fresh as it should be. With an error, it's an older one.
func (c listCommand) gather(ctx context.Context, world World, memory Memory, settings config.Config) (gather.State, error) {
	known, err := memory.KnownList(ctx)
	if err != nil || c.Known || world.Now().Sub(known.At) < freshEnough {
		return known, err
	}
	github, err := world.GitHub()
	if err != nil {
		return known, err
	}
	return gather.Gatherer{Source: github, Memory: memory, Owners: settings.Owners, Zone: world.Zone, Now: world.Now}.Refresh(ctx, known)
}

// work finds out what Claude is doing. With an error, it returns what it could find out.
func (w World) work(ctx context.Context, memory Memory, settings config.Config) (map[string]board.Work, error) {
	sessions, err1 := w.Desk(memory, settings).All(ctx)
	holds, err2 := memory.OpenHolds(ctx, w.Now())
	questions, err3 := memory.OpenQuestions(ctx)
	return gather.Work(sessions, holds, questions), errors.Join(err1, err2, err3)
}

// listText has one sentence per pull request and no decoration, so that a screen reader can read it out.
func listText(list board.List, _ time.Time, world World) (string, error) {
	var b strings.Builder
	for _, part := range []struct {
		group board.Group
		title string
	}{{board.NeedsYou, "Needs you"}, {board.WithClaude, "With Claude"}, {board.Waiting, "Waiting"}} {
		rows := list.In(part.group)
		if len(rows) == 0 {
			if part.group == board.NeedsYou {
				b.WriteString("Nobody's waiting for you.\n")
			}
			continue
		}
		fmt.Fprintf(&b, "%s%s (%d)\n", gap(&b), part.title, len(rows))
		for _, row := range rows {
			whose := "yours"
			if row.PR.Author.Login != row.PR.Me.Login {
				whose = "by " + row.PR.Author.Short()
			}
			late := ""
			if row.Overdue {
				late = ", overdue"
			}
			fmt.Fprintf(&b, "%s, %s, %s: %s, %s%s.\n",
				row.PR.Ref.Short(), row.PR.Title, whose, row.Sentence, board.Age(world.Now().Sub(row.Since)), late)
		}
	}
	if len(list.Done) > 0 {
		fmt.Fprintf(&b, "%sDone today (%d)\n", gap(&b), len(list.Done))
		for _, done := range list.Done {
			fmt.Fprintf(&b, "%s, %s: merged at %s, after %s.\n",
				done.PR.Ref.Short(), done.PR.Title, done.PR.MergedAt.In(world.Zone).Format("15:04"), done.Effort())
		}
	}
	return b.String(), nil
}

func gap(b *strings.Builder) string {
	if b.Len() == 0 {
		return ""
	}
	return "\n"
}

type listedPR struct {
	PR       string       `json:"pr"`
	URL      string       `json:"url"`
	Title    string       `json:"title"`
	Author   string       `json:"author"`
	Team     string       `json:"team,omitempty"`
	Group    board.Group  `json:"group"`
	Reason   board.Reason `json:"reason"`
	Sentence string       `json:"sentence"`
	Since    time.Time    `json:"since"`
	Age      string       `json:"age"`
	Overdue  bool         `json:"overdue"`
	Claude   board.Doing  `json:"claude,omitempty"`
	Points   int          `json:"points"`
	Resolved int          `json:"resolved"`
	Round    int          `json:"round"`
}

type donePR struct {
	PR     string    `json:"pr"`
	URL    string    `json:"url"`
	Title  string    `json:"title"`
	Author string    `json:"author"`
	Team   string    `json:"team,omitempty"`
	Merged time.Time `json:"merged"`
	Rounds int       `json:"rounds"`
}

func listJSON(list board.List, at time.Time, world World) (string, error) {
	out := struct {
		At           time.Time  `json:"at"`
		PullRequests []listedPR `json:"pull_requests"`
		DoneToday    []donePR   `json:"done_today"`
	}{At: at, PullRequests: []listedPR{}, DoneToday: []donePR{}}
	for _, row := range list.Rows {
		progress := row.PR.Progress()
		out.PullRequests = append(out.PullRequests, listedPR{
			PR: row.PR.Ref.String(), URL: row.PR.Ref.URL(), Title: row.PR.Title, Author: row.PR.Author.Login, Team: row.Team,
			Group: row.Group, Reason: row.Reason, Sentence: row.Sentence, Since: row.Since, Age: board.Age(world.Now().Sub(row.Since)), Overdue: row.Overdue,
			Claude: row.Work.Doing, Points: progress.Points, Resolved: progress.Resolved, Round: progress.Round,
		})
	}
	for _, done := range list.Done {
		out.DoneToday = append(out.DoneToday, donePR{
			PR: done.PR.Ref.String(), URL: done.PR.Ref.URL(), Title: done.PR.Title, Author: done.PR.Author.Login, Team: done.Team,
			Merged: done.PR.MergedAt, Rounds: done.Rounds,
		})
	}
	text, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return "", fmt.Errorf("write the list as JSON: %w", err)
	}
	return string(text) + "\n", nil
}
