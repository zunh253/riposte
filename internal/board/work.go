package board

import "time"

// Doing is what Claude is up to on a pull request, as far as you're concerned.
type Doing string

// What Claude can be doing. Asking means that it can't go on without an answer, Holding that it's ready and waits for
// your go-ahead, and Halted that it ended its turn and nothing will wake it.
const (
	Starting Doing = "starting"
	Working  Doing = "working"
	Watching Doing = "watching"
	Asking   Doing = "asking"
	Holding  Doing = "holding"
	Halted   Doing = "halted"
	Ended    Doing = "ended"
)

// Work is Claude's part in a pull request. Its zero value means that Claude isn't on it.
type Work struct {
	Doing Doing
	// Since is when Claude began doing that.
	Since time.Time
	// Needs says in words what Claude asks for. It's only there while it's Asking.
	Needs string
	// Prepared says in words what happens after your go-ahead, such as "approve and merge". It's only there while it's
	// Holding.
	Prepared string
	// Questions wait for your answer, the oldest first. They stay open when the session ends.
	Questions []Question
}

// Question is the part of a question that the list shows.
type Question struct {
	Text  string
	Asked time.Time
}
