// Package rex works with the Rex terminal through its command line program.
package rex

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/program"
)

// Rex is the Rex server on this computer.
type Rex struct {
	Run program.Runner
}

// Sessions returns the names of the sessions. It never starts Rex.
func (r Rex) Sessions(ctx context.Context) ([]string, error) {
	out, err := r.Run(ctx, "rex", "session", "ls", "--json", "--autostart=false")
	if err != nil {
		return nil, fmt.Errorf("list the Rex sessions: %w", err)
	}
	var answer struct {
		Sessions []struct {
			Label string `json:"label"`
		} `json:"sessions"`
	}
	if err := json.Unmarshal(out, &answer); err != nil {
		return nil, fmt.Errorf("read the list of Rex sessions: %w", err)
	}
	var names []string
	for _, session := range answer.Sessions {
		names = append(names, clean.Line(session.Label))
	}
	return names, nil
}
