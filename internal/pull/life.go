package pull

import (
	"slices"
	"time"
)

// Author is who opened it.
func (t Timeline) Author() Person {
	for _, event := range t.Events {
		if event.Kind == Opened {
			return event.Who
		}
	}
	return Ghost()
}

// Mine reports whether it's your own.
func (t Timeline) Mine() bool { return t.Author().Login == t.Me.Login }

// MergedAt is when it was merged. It's zero if it wasn't.
func (t Timeline) MergedAt() time.Time {
	for _, event := range t.Events {
		if event.Kind == MergedInto {
			return event.At
		}
	}
	return time.Time{}
}

// Stretch is the time from one moment to another.
type Stretch struct{ From, To time.Time }

// Reviewable returns when it could be reviewed until some moment: while it was open and no draft.
func (t Timeline) Reviewable(until time.Time) []Stretch {
	var out []Stretch
	var since time.Time
	draft, closed := t.openedAsDraft(), false
	turn := func(at time.Time) {
		switch ready := !draft && !closed; {
		case ready && since.IsZero():
			since = at
		case !ready && !since.IsZero():
			out = append(out, Stretch{since, at})
			since = time.Time{}
		}
	}
	for _, event := range t.inOrder() {
		if event.At.After(until) {
			break
		}
		switch event.Kind { //nolint:exhaustive // the others don't change whether it can be reviewed
		case Opened:
		case MadeReady:
			draft = false
		case MadeDraft:
			draft = true
		case ClosedIt, MergedInto:
			closed = true
		case ReopenedIt:
			closed = false
		default:
			continue
		}
		turn(event.At)
	}
	if !since.IsZero() && until.After(since) {
		out = append(out, Stretch{since, until})
	}
	return out
}

// openedAsDraft goes by what happened first, because GitHub doesn't tell how it began.
func (t Timeline) openedAsDraft() bool {
	for _, event := range t.inOrder() {
		switch event.Kind { //nolint:exhaustive // the others say nothing about drafts
		case MadeReady:
			return true
		case MadeDraft:
			return false
		}
	}
	return false
}

func (t Timeline) inOrder() []Event {
	events := slices.Clone(t.Events)
	slices.SortStableFunc(events, func(a, b Event) int { return a.At.Compare(b.At) })
	return events
}

// Looks are the reviews by some people, without bots and the author. Reviews that follow each other closely count as one.
func (t Timeline) Looks(by func(Person) bool) []Event {
	var out []Event
	for _, event := range t.inOrder() {
		if event.Kind != Reviewed || event.isNoise(false) || event.Who.Bot || event.Who.Login == t.Author().Login || !by(event.Who) {
			continue
		}
		if len(out) > 0 && event.continues(out[len(out)-1]) {
			last := &out[len(out)-1]
			last.At, last.Points = event.At, last.Points+event.Points
			if event.Verdict != Commented {
				last.Verdict = event.Verdict
			}
			continue
		}
		out = append(out, event)
	}
	return out
}

// Turn is one round: somebody raised points, and the author did something about them.
type Turn struct {
	Raised time.Time
	// Answered is zero as long as the author did nothing.
	Answered time.Time
}

// Turns are the rounds, in order. Remarks by bots count as well, because they take the same work.
func (t Timeline) Turns() []Turn {
	var out []Turn
	author := t.Author().Login
	for _, event := range t.inOrder() {
		open := len(out) > 0 && out[len(out)-1].Answered.IsZero()
		switch {
		case event.Who.Login == author:
			switch event.Kind { //nolint:exhaustive // the others are no answers
			case Committed, ForcePushed, Replied, Remarked, Requested:
				if open {
					out[len(out)-1].Answered = event.At
				}
			}
		case event.Kind == Reviewed && (event.Points > 0 || event.Verdict == ChangesRequested) && !open:
			out = append(out, Turn{Raised: event.At})
		}
	}
	return out
}

// Asked is when somebody was asked for a review.
func (t Timeline) Asked(who Person) []time.Time {
	var out []time.Time
	for _, event := range t.inOrder() {
		if event.Kind == Requested && event.Subject.Login == who.Login {
			out = append(out, event.At)
		}
	}
	return out
}

// WithoutTexts leaves out the headlines of commits. The numbers don't need them, so there's no reason to store them.
func (t Timeline) WithoutTexts() Timeline {
	t.Events = slices.Clone(t.Events)
	for i := range t.Events {
		t.Events[i].Text = ""
	}
	return t
}

// Last is when the last thing happened.
func (t Timeline) Last() time.Time {
	var last time.Time
	for _, event := range t.Events {
		if event.At.After(last) {
			last = event.At
		}
	}
	return last
}
