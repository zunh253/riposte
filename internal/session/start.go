package session

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
)

// Memory keeps the links.
type Memory interface {
	// Sessions returns every link that hasn't ended.
	Sessions(ctx context.Context) ([]Link, error)
	// ClaimSession adds a link, and returns false when there's one already.
	ClaimSession(ctx context.Context, link Link) (int64, bool, error)
	UpdateSession(ctx context.Context, link Link) error
	// NoteSession remembers what a session is doing, and since when.
	NoteSession(ctx context.Context, link Link) error
	EndSession(ctx context.Context, id int64, now time.Time) error
	// OpenHolds returns what waits for your go-ahead.
	OpenHolds(ctx context.Context, now time.Time) ([]hold.Hold, error)
}

// Wish is a Claude session that should be opened.
type Wish struct {
	// Place is the name of the Rex session to open it in.
	Place  string
	Title  string
	Folder string
	// ID is what the new session should be called by Claude Code. Not every host can choose it.
	ID     string
	Prompt string
}

// Opened says where a new session is.
type Opened struct {
	ID  string
	Tab string
}

// Step is what's left to do after showing a session.
type Step struct {
	// Run is a program that has to run in this terminal. The session is over there, and back here when it ends.
	Run []string
	// Advice is for you, when the last step isn't possible from here.
	Advice string
}

// Host is a place where sessions run.
type Host interface {
	Open(ctx context.Context, wish Wish) (Opened, error)
	Show(ctx context.Context, s Session) (Step, error)
	Close(ctx context.Context, s Session) error
}

// Desk is where you start, find and stop sessions.
type Desk struct {
	Memory  Memory
	Running func(ctx context.Context) ([]Live, error)
	// Tabs are in Rex. Background is for every other terminal.
	Tabs, Background Host
	InRex            bool
	Config           config.Config
	// Skill returns the text of an installed skill, or nothing if it isn't installed.
	Skill func(name string) (string, error)
	Now   func() time.Time
	NewID func() string
}

var (
	// ErrRunning says that Claude is on it already.
	ErrRunning = errors.New("it has a Claude session already")
	// ErrElsewhere says that the session is in a window that Riposte can't reach.
	ErrElsewhere = errors.New("this session runs in another terminal window, which only you can reach")
)

// All returns every session that isn't over, and tidies away the ones that are.
func (d Desk) All(ctx context.Context) ([]Session, error) {
	links, err := d.Memory.Sessions(ctx)
	if err != nil || len(links) == 0 {
		return nil, err
	}
	running, err := d.Running(ctx)
	if err != nil {
		return nil, err
	}
	holds, err := d.Memory.OpenHolds(ctx, d.Now())
	if err != nil {
		return nil, err
	}
	var out []Session
	for _, link := range links {
		holding := slices.ContainsFunc(holds, func(h hold.Hold) bool { return h.Ref.Same(link.Ref) && h.Kind == hold.KindFor(link.Role) })
		s := join(link, running, holding, d.Now())
		if s.Alive() {
			if s.Doing != link.Doing {
				if err := d.Memory.NoteSession(ctx, s.Link); err != nil {
					return nil, err
				}
			}
			out = append(out, s)
			continue
		}
		if err := d.Memory.EndSession(ctx, link.ID, d.Now()); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Find returns the session that works on a pull request, if there's one.
func (d Desk) Find(ctx context.Context, ref pull.Ref) (Session, bool, error) {
	all, err := d.All(ctx)
	if err != nil {
		return Session{}, false, err
	}
	i := slices.IndexFunc(all, func(s Session) bool { return s.Ref.Same(ref) })
	if i < 0 {
		return Session{}, false, nil
	}
	return all[i], true, nil
}

// Start opens a Claude session for a pull request. The role decides which skill it runs.
func (d Desk) Start(ctx context.Context, pr pull.PR, role pull.Role, finish board.Finish) (Session, error) {
	repository := pr.Ref.Repository()
	repo, known := d.Config.Repo(repository)
	if !known {
		return Session{}, fmt.Errorf("%s has no folder yet: run `riposte setup`, or add a [[repo]] to the configuration", repository)
	}
	if pr.State != pull.Open {
		return Session{}, fmt.Errorf("%s isn't open any more", pr.Ref)
	}

	if err := Fits(pr, role, d.Config.UpdateBots); err != nil {
		return Session{}, err
	}
	if err := d.fits(Skill(role), finish); err != nil {
		return Session{}, err
	}

	// Looking first ends the link of a session that died, which would be in the way.
	if _, err := d.All(ctx); err != nil {
		return Session{}, err
	}
	link := Link{Ref: pr.Ref, Role: role, Claude: d.NewID(), Started: d.Now()}
	id, ours, err := d.Memory.ClaimSession(ctx, link)
	if err != nil {
		return Session{}, err
	}
	if !ours {
		return Session{}, ErrRunning
	}
	link.ID = id

	host := d.Background
	if d.InRex {
		host = d.Tabs
	}
	opened, err := host.Open(ctx, Wish{
		Place: repo.RexSession, Title: fmt.Sprintf("#%d %s", pr.Ref.Number, pr.Ref.Repo), Folder: repo.Folder, ID: link.Claude, Prompt: prompt(pr, role, finish),
	})
	if err != nil {
		return Session{}, errors.Join(err, d.Memory.EndSession(context.WithoutCancel(ctx), id, d.Now()))
	}
	link.Claude, link.Tab = opened.ID, opened.Tab
	if err := d.Memory.UpdateSession(ctx, link); err != nil {
		return Session{}, err
	}
	link.Doing, link.Since = board.Starting, link.Started
	return Session{Link: link}, nil
}

// fits says why the installed skill can't do what you chose. A skill that doesn't know about holding would ignore the
// word and merge by itself.
func (d Desk) fits(skill string, finish board.Finish) error {
	const fix = "run `riposte skills install`"
	text, err := d.Skill(skill)
	switch {
	case err != nil:
		return err
	case text == "":
		return fmt.Errorf("/%s isn't installed for Claude Code: %s", skill, fix)
	case finish != board.Auto && !strings.Contains(text, "riposte hold"):
		return fmt.Errorf("the installed /%s can't wait for your go-ahead: %s", skill, fix)
	}
	return nil
}

// prompt is what you would type. It contains nothing from the pull request apart from its checked address.
func prompt(pr pull.PR, role pull.Role, finish board.Finish) string {
	text := "/" + Skill(role) + " " + pr.Ref.URL()
	if finish != board.Auto {
		text += " hold"
	}
	return text
}

// Show brings a session to the front, and says what's left to do.
func (d Desk) Show(ctx context.Context, s Session) (Step, error) {
	host, err := d.hostOf(s)
	if err != nil {
		return Step{}, err
	}
	return host.Show(ctx, s)
}

// Stop ends a session. Its conversation stays available in Claude Code.
func (d Desk) Stop(ctx context.Context, s Session) error {
	host, err := d.hostOf(s)
	if err != nil {
		return err
	}
	if err := host.Close(ctx, s); err != nil {
		return err
	}
	return d.Memory.EndSession(ctx, s.ID, d.Now())
}

func (d Desk) hostOf(s Session) (Host, error) {
	switch {
	// First, because a background session inherits the tab of whoever started it.
	case s.Live != nil && s.Live.Short != "":
		return d.Background, nil
	case s.Tab != "":
		return d.Tabs, nil
	}
	return nil, ErrElsewhere
}
