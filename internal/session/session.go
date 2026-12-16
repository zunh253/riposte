// Package session starts the Claude sessions that work on pull requests, and knows what they're doing.
package session

import (
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

// Link says which Claude session works on a pull request.
type Link struct {
	ID   int64
	Ref  pull.Ref
	Role pull.Role
	// Claude is Claude Code's ID of the session, or the start of it.
	Claude string
	// Tab is where it runs in Rex. It's empty outside of Rex.
	Tab     string
	Started time.Time
	// Touched is when a Riposte command last ran in this session. The ones that wait renew it while they do.
	Touched time.Time
}

// Live is a running session, as Claude Code describes it.
type Live struct {
	// ID is the full one.
	ID string
	// Short is the ID of a background session, and empty for one in a terminal.
	Short  string
	Name   string
	Folder string
	Status Status
	// WaitingFor is Claude Code's word for what it needs from you.
	WaitingFor string
}

// Status is what Claude Code says about a session.
type Status string

// Claude Code's own words, plus Over for a background session that has ended.
const (
	Busy    Status = "busy"
	Waiting Status = "waiting"
	Idle    Status = "idle"
	Over    Status = "over"
)

// Doing is what a session is up to, as far as you're concerned.
type Doing string

// What a session can be doing. Asking means that Claude can't go on without an answer, Holding that it's ready and waits
// for your go-ahead, and Halted that it ended its turn and nothing will wake it.
const (
	Starting Doing = "starting"
	Working  Doing = "working"
	Watching Doing = "watching"
	Asking   Doing = "asking"
	Holding  Doing = "holding"
	Halted   Doing = "halted"
	Ended    Doing = "ended"
)

const (
	// maxSilence is how long after the last Riposte command an idle session still counts as watching. Claude needs a moment
	// between the end of a wait and its next turn, and that isn't standing still.
	maxSilence = 75 * time.Second
	// TouchPause is how often a waiting command shows that it's still there.
	TouchPause = 30 * time.Second
	// startTime is how long Claude may take to show up after it was started.
	startTime = 90 * time.Second
)

// Session is a pull request's Claude session.
type Session struct {
	Link

	// Live is nil when Claude Code doesn't know the session any more.
	Live  *Live
	Doing Doing
}

// Alive reports whether there's still a session to go to.
func (s Session) Alive() bool { return s.Doing != Ended }

// Asks puts into words what Claude needs. It's empty unless the session is asking.
func (s Session) Asks() string {
	if s.Doing != Asking {
		return ""
	}
	switch s.Live.WaitingFor {
	case "permission prompt", "sandbox request", "worker request":
		return "Claude asks for permission"
	case "input needed":
		return "Claude has a question"
	}
	return "Claude is waiting for you"
}

// Skill is the name of the skill that fits your side of a pull request.
func Skill(role pull.Role) string {
	if role == pull.Reviewer {
		return "attack"
	}
	return "defend"
}

// join finds out what a linked session is doing.
func join(link Link, running []Live, holding bool, now time.Time) Session {
	s := Session{Link: link, Doing: Ended}
	for _, live := range running {
		if link.Claude != "" && strings.HasPrefix(live.ID, link.Claude) {
			s.Live = &live
			break
		}
	}
	fresh := link.Touched.IsZero() && now.Sub(link.Started) < startTime
	switch {
	case s.Live == nil:
		if fresh {
			s.Doing = Starting
		}
	case s.Live.Status == Over:
	case holding:
		s.Doing = Holding
	case s.Live.Status == Busy:
		s.Doing = Working
	case s.Live.Status == Waiting:
		s.Doing = Asking
	case now.Sub(link.Touched) < maxSilence:
		s.Doing = Watching
	case fresh: // it's up, but hasn't begun to work on its first prompt
		s.Doing = Starting
	default:
		s.Doing = Halted
	}
	return s
}
