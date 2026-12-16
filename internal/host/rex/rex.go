// Package rex works with the Rex terminal through its command line program. What Rex calls a window is a tab on the
// screen, and a block is a terminal in it.
package rex

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/host"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/session"
)

// notFound is how the rex program ends when a block or session isn't there any more.
const notFound = 3

// Rex is the Rex server on this computer.
type Rex struct {
	Run program.Runner
	// Here is the block that this program runs in. It's empty outside of Rex.
	Here string
}

type place struct {
	ID      string `json:"session_id"`
	Label   string `json:"label"`
	Windows []struct {
		ID     string `json:"window_id"`
		Layers []struct {
			Blocks []struct {
				ID string `json:"block_id"`
				// Owner is the client that uses the terminal at the moment.
				Owner string `json:"owner"`
			} `json:"blocks"`
		} `json:"layers"`
	} `json:"windows"`
}

// find returns the window of a block, and the client that uses it.
func (p place) find(block string) (window, owner string) {
	for _, w := range p.Windows {
		for _, layer := range w.Layers {
			for _, b := range layer.Blocks {
				if b.ID == block {
					return w.ID, b.Owner
				}
			}
		}
	}
	return "", ""
}

// Sessions returns the names of the sessions. It never starts Rex.
func (r Rex) Sessions(ctx context.Context) ([]string, error) {
	places, err := r.places(ctx)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, p := range places {
		names = append(names, clean.Line(p.Label))
	}
	return names, nil
}

func (r Rex) places(ctx context.Context) ([]place, error) {
	var answer struct {
		Sessions []place `json:"sessions"`
	}
	if err := r.ask(ctx, &answer, "session", "ls", "--json", "--autostart=false"); err != nil {
		return nil, fmt.Errorf("list the Rex sessions: %w", err)
	}
	return answer.Sessions, nil
}

// Open starts Claude in a new tab, without taking you there. It goes through your interactive shell, so that Claude gets
// the same environment as when you start it yourself.
func (r Rex) Open(ctx context.Context, wish session.Wish) (session.Opened, error) {
	places, err := r.places(ctx)
	if err != nil {
		return session.Opened{}, err
	}
	start := []string{"--cwd", wish.Folder, "--interactive", "--json", "--", "claude", "--session-id", wish.ID, wish.Prompt}

	var created struct {
		Blocks  []string `json:"block_ids"`
		Windows []struct {
			Blocks []string `json:"block_ids"`
		} `json:"initial_windows"`
	}
	if i := slices.IndexFunc(places, func(p place) bool { return p.Label == wish.Place }); i >= 0 {
		err = r.ask(ctx, &created, append([]string{"window", "new", wish.Title, "--session", places[i].ID, "--focus=false"}, start...)...)
	} else {
		err = r.ask(ctx, &created, append([]string{"new", wish.Place, "--window", wish.Title}, start...)...)
	}
	if err != nil {
		return session.Opened{}, fmt.Errorf("open a tab in Rex: %w", err)
	}
	blocks := created.Blocks
	if len(created.Windows) > 0 {
		blocks = created.Windows[0].Blocks
	}
	if len(blocks) == 0 {
		return session.Opened{}, errors.New("open a tab in Rex: it didn't say which one it opened")
	}
	return session.Opened{ID: wish.ID, Tab: blocks[0]}, nil
}

// Show brings the tab to the front. If it's in another session, the device you're using has to switch there, which Rex
// only allows with Remote Control.
func (r Rex) Show(ctx context.Context, s session.Session) (session.Step, error) {
	there, err := r.front(ctx, s.Tab)
	if err != nil {
		return session.Step{}, err
	}
	if r.Here == "" {
		return session.Step{Advice: fmt.Sprintf("Its tab is in front in the Rex session %q.", clean.Line(there.Label))}, nil
	}
	here, err := r.sessionOf(ctx, r.Here)
	if err != nil {
		return session.Step{}, err
	}
	if here.ID == there.ID {
		return session.Step{}, nil
	}
	// Several devices can show this terminal. Its owner is the one you're typing on.
	if _, device := here.find(r.Here); device != "" {
		window, _ := there.find(s.Tab)
		if _, err := r.Run(ctx, "rex", "--client", device, "do", "session.select", "session_id="+there.ID, "window_id="+window); err == nil {
			return session.Step{}, nil
		}
	}
	return session.Step{Advice: fmt.Sprintf("Open the Rex session %q. Its tab is in front there.\nWith Remote Control in Rex's settings, Riposte can take you there.", clean.Line(there.Label))}, nil
}

// Front brings the tab to the front in its session, and says where that is. Going there is up to the device.
func (r Rex) Front(ctx context.Context, tab string) (room, window string, err error) {
	there, err := r.front(ctx, tab)
	if err != nil {
		return "", "", err
	}
	window, _ = there.find(tab)
	return there.ID, window, nil
}

func (r Rex) front(ctx context.Context, tab string) (place, error) {
	there, err := r.sessionOf(ctx, tab)
	if err != nil {
		return place{}, err
	}
	if _, err := r.Run(ctx, "rex", "focus", "--session", tab, tab); err != nil {
		return place{}, fmt.Errorf("bring the tab to the front: %w", gone(err))
	}
	return there, nil
}

// Browse opens a page on the device that you're using at the moment. That needs Remote Control too.
func (r Rex) Browse(ctx context.Context, page string) error {
	here, err := r.sessionOf(ctx, r.Here)
	if err != nil {
		return err
	}
	_, device := here.find(r.Here)
	if device == "" {
		return errors.New("no device shows this terminal")
	}
	if _, err := r.Run(ctx, "rex", "--client", device, "do", "client.url.open", "url="+page); err != nil {
		if r.elsewhere(ctx, device) {
			return host.ErrElsewhere
		}
		return fmt.Errorf("open the page on your device: %w", err)
	}
	return nil
}

// elsewhere says whether a device is certainly not this computer: the app on this computer uses a local socket.
func (r Rex) elsewhere(ctx context.Context, device string) bool {
	var answer struct {
		Clients []struct {
			ID   string `json:"client_id"`
			From struct {
				Transport string `json:"transport"`
			} `json:"principal"`
		} `json:"clients"`
	}
	if r.ask(ctx, &answer, "client", "ls", "--json") != nil {
		return false
	}
	for _, client := range answer.Clients {
		if client.ID == device {
			return client.From.Transport != "" && client.From.Transport != "unix"
		}
	}
	return false
}

func (r Rex) sessionOf(ctx context.Context, block string) (place, error) {
	var answer place
	if err := r.ask(ctx, &answer, "session", "inspect", block, "--json"); err != nil {
		return place{}, fmt.Errorf("find the Rex session: %w", gone(err))
	}
	return answer, nil
}

// Close closes the terminal that Claude runs in, and the tab with it if there's nothing else in it.
func (r Rex) Close(ctx context.Context, s session.Session) error {
	_, err := r.Run(ctx, "rex", "block", "close", "--session", s.Tab, s.Tab)
	if failed, ok := errors.AsType[*program.Error](err); ok && failed.Code == notFound {
		return nil // somebody was faster
	}
	if err != nil {
		return fmt.Errorf("close the tab in Rex: %w", err)
	}
	return nil
}

func (r Rex) ask(ctx context.Context, answer any, args ...string) error {
	out, err := r.Run(ctx, "rex", args...)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(out, answer); err != nil {
		return fmt.Errorf("read the answer of Rex: %w", err)
	}
	return nil
}

func gone(err error) error {
	if failed, ok := errors.AsType[*program.Error](err); ok && failed.Code == notFound {
		return errors.New("its tab isn't there any more")
	}
	return err
}
