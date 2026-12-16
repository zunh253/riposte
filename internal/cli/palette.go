package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
)

const (
	// oldForPalette is when the palette's list is read again. An open dashboard keeps it younger than that, and then the
	// palette opens at once.
	oldForPalette = 6 * time.Minute
	// patience is how long the palette may take to open.
	patience = 8 * time.Second
)

// paletteCommand has what Rex's command palette shows and does. The script for Rex only passes it on, so that it rarely
// has to change.
type paletteCommand struct {
	List   paletteList   `cmd:"" help:"What to choose from."`
	Choose paletteChoice `cmd:"" help:"What to do with the chosen one."`
}

// picker is the list in the words of rex.ui.pick.
type picker struct {
	Title       string `json:"title"`
	Placeholder string `json:"placeholder"`
	Items       []pick `json:"items"`
}

type pick struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Icon     string `json:"icon"`
	Detail   string `json:"detail"`
}

type paletteList struct{}

func (paletteList) Run(ctx context.Context, world World) (err error) {
	settings, err := world.settings()
	if err != nil {
		return err
	}
	memory, err := world.Memory(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	state, err := world.recent(ctx, memory, settings)
	if err != nil {
		return err
	}
	// Not knowing what Claude does is no reason to show nothing.
	claude, _ := world.claude(ctx, memory, settings, tui.Claude{})
	now := world.Now()
	rows := settings.Rules().Arrange(state.Items(), claude.Work(), now).In(board.NeedsYou)

	list := picker{Title: "What needs you", Placeholder: "Find a pull request", Items: []pick{}}
	if len(rows) == 0 {
		list.Title = "Nothing needs you"
	}
	if now.Sub(state.At) > oldForPalette {
		list.Title += ", as of " + state.At.In(world.Zone).Format(clock)
	}
	for _, row := range rows {
		item := pick{
			ID: row.PR.Ref.Key(), Title: board.Headline(row.PR.Title, row.Team), Subtitle: row.Sentence,
			Icon: "branch", Detail: row.PR.Ref.Short() + ", " + board.Age(now.Sub(row.Since)),
		}
		if row.PR.Author.Login != row.PR.Me.Login {
			item.Icon = "person"
		}
		if row.Overdue {
			item.Detail = row.PR.Ref.Short() + ", overdue"
		}
		list.Items = append(list.Items, item)
	}
	return world.printJSON(list)
}

// recent returns a list that's fresh enough for a quick look. When GitHub doesn't answer in time, it's the last one.
func (w World) recent(ctx context.Context, memory Memory, settings config.Config) (gather.State, error) {
	known, err := memory.KnownList(ctx)
	if err != nil || w.Now().Sub(known.At) < oldForPalette {
		return known, err
	}
	github, err := w.GitHub()
	if err == nil {
		var fresh gather.State
		soon, cancel := context.WithTimeout(ctx, patience)
		defer cancel()
		if fresh, err = w.gatherer(github, memory, settings).Refresh(soon, known); err == nil {
			return fresh, nil
		}
	}
	if known.At.IsZero() {
		return known, err
	}
	return known, nil
}

// step is either one of Rex's own actions or a command for a new tab.
type step struct {
	Action  string         `json:"action,omitempty"`
	Args    map[string]any `json:"args,omitempty"`
	Command []string       `json:"command,omitempty"`
}

type paletteChoice struct {
	PR string `arg:"" name:"pr"`
}

// Run leads to the session, or to the page when there's none.
func (c paletteChoice) Run(ctx context.Context, world World) (err error) {
	ref, err := pull.ParseRef(c.PR)
	if err != nil {
		return &usageError{err}
	}
	memory, err := world.Memory(ctx)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, memory.Close()) }()

	page := step{Action: "client.url.open", Args: map[string]any{"url": ref.URL()}}
	s, found, err := world.Desk(memory, config.Config{}).Find(ctx, ref)
	if err != nil || !found {
		return world.printJSON(page)
	}
	return world.printJSON(world.wayTo(ctx, s, page))
}

func (w World) wayTo(ctx context.Context, s session.Session, otherwise step) step {
	if s.Tab == "" {
		if len(w.Self) == 0 {
			return otherwise
		}
		return step{Command: append(append([]string{}, w.Self...), "go", s.Ref.Key())}
	}
	room, window, err := w.Front(ctx, s.Tab)
	if err != nil { // somebody closed the tab
		return otherwise
	}
	return step{Action: "session.select", Args: map[string]any{"session_id": room, "window_id": window}}
}

func (w World) printJSON(value any) error {
	text, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}
	return w.print(string(text) + "\n")
}
