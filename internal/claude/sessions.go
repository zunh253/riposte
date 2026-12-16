// Package claude works with Claude Code through its command line program.
package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/session"
)

// Claude is Claude Code on this computer.
type Claude struct {
	Run program.Runner
	// Elsewhere runs a program in another folder.
	Elsewhere func(folder string) program.Runner
}

// Sessions returns every session that runs in a terminal or in the background.
func (c Claude) Sessions(ctx context.Context) ([]session.Live, error) {
	out, err := c.Run(ctx, "claude", "agents", "--json")
	if err != nil {
		return nil, fmt.Errorf("ask Claude Code about its sessions: %w", err)
	}
	var answer []struct {
		SessionID  string `json:"sessionId"`
		ID         string `json:"id"`
		Name       string `json:"name"`
		Folder     string `json:"cwd"`
		Status     string `json:"status"`
		State      string `json:"state"`
		WaitingFor string `json:"waitingFor"`
	}
	if err := json.Unmarshal(out, &answer); err != nil {
		return nil, fmt.Errorf("read Claude Code's list of sessions: %w", err)
	}
	var sessions []session.Live
	for _, a := range answer {
		sessions = append(sessions, session.Live{
			ID: a.SessionID, Short: a.ID, Name: clean.Line(a.Name), Folder: clean.Line(a.Folder), Status: status(a.Status, a.State), WaitingFor: clean.Line(a.WaitingFor),
		})
	}
	return sessions, nil
}

// status combines two answers. The first is about the process, and only there while it runs. The second is about the
// task of a background session.
func status(process, task string) session.Status {
	switch s := session.Status(process); s {
	case session.Busy, session.Waiting, session.Idle:
		if task == "blocked" {
			return session.Waiting
		}
		return s
	case session.Over:
	}
	switch task {
	case "working":
		return session.Busy
	case "blocked":
		return session.Waiting
	case "done", "failed", "stopped":
		return session.Over
	}
	return session.Idle
}

// Open starts a background session. It chooses its ID by itself and only tells the start of it.
func (c Claude) Open(ctx context.Context, wish session.Wish) (session.Opened, error) {
	out, err := c.Elsewhere(wish.Folder)(ctx, "claude", "--bg", "--name", wish.Title, wish.Prompt)
	if err != nil {
		return session.Opened{}, fmt.Errorf("start Claude in %s: %w", wish.Folder, err)
	}
	match := regexp.MustCompile(`(?m)^backgrounded · ([0-9a-f]{8})\b`).FindSubmatch(out)
	if match == nil {
		return session.Opened{}, errors.New("Claude Code started, but didn't say which session it is. Look for it with `claude agents`")
	}
	return session.Opened{ID: string(match[1])}, nil
}

// Show hands this terminal over to the session.
func (c Claude) Show(_ context.Context, s session.Session) (session.Step, error) {
	return session.Step{Run: []string{"claude", "attach", s.Live.Short}}, nil
}

// Close stops a background session.
func (c Claude) Close(ctx context.Context, s session.Session) error {
	if _, err := c.Run(ctx, "claude", "stop", s.Live.Short); err != nil {
		return fmt.Errorf("stop Claude: %w", err)
	}
	return nil
}
