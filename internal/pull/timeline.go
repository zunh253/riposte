package pull

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// burst is how close together two events of the same kind and person count as one.
const burst = 15 * time.Minute

// EventKind is what happened.
type EventKind string

// The kinds of events in a timeline.
const (
	Opened       EventKind = "opened"
	Committed    EventKind = "committed"
	BaseMergedIn EventKind = "base-merged-in"
	ForcePushed  EventKind = "force-pushed"
	Reviewed     EventKind = "reviewed"
	Replied      EventKind = "replied"
	Remarked     EventKind = "remarked"
	Requested    EventKind = "requested"
	Retracted    EventKind = "retracted"
	MadeReady    EventKind = "made-ready"
	MadeDraft    EventKind = "made-draft"
	MergedInto   EventKind = "merged-into"
	ClosedIt     EventKind = "closed-it"
	ReopenedIt   EventKind = "reopened-it"
)

// Event is one thing that happened on a pull request.
type Event struct {
	At   time.Time
	Who  Person
	Kind EventKind
	// Subject is the person it was about: who was asked for a review, or whose review was dismissed.
	Subject Person
	// Text is the commit's ID and headline, or the branch that it was merged into.
	Text string

	// Verdict, Points, HasText and Dismissed describe a review. Verdict is what it said before it was dismissed.
	Verdict   Verdict
	Points    int
	HasText   bool
	Dismissed bool
}

// Timeline is everything that happened on a pull request.
type Timeline struct {
	Ref    Ref
	Title  string
	Me     Person
	Events []Event
}

// Line is one readable line of the history.
type Line struct {
	At   time.Time
	Who  string
	Text string
}

// Lines tells the story with one line per burst, oldest first and without noise.
func (t Timeline) Lines() []Line {
	merged := slices.ContainsFunc(t.Events, func(e Event) bool { return e.Kind == MergedInto })
	events := filter(t.Events, func(e Event) bool { return !e.isNoise(merged) })
	slices.SortStableFunc(events, func(a, b Event) int { return a.At.Compare(b.At) })

	var groups [][]Event
	for _, event := range events {
		if len(groups) > 0 {
			group := groups[len(groups)-1]
			if event.continues(group[len(group)-1]) {
				groups[len(groups)-1] = append(group, event)
				continue
			}
		}
		groups = append(groups, []Event{event})
	}

	lines := make([]Line, len(groups))
	for i, group := range groups {
		last := group[len(group)-1]
		who := last.Who.String()
		if last.Kind == Retracted {
			who = "GitHub"
		}
		lines[i] = Line{At: last.At, Who: who, Text: describe(group)}
	}
	return lines
}

func (e Event) isNoise(merged bool) bool {
	switch e.Kind {
	case Remarked:
		return e.Who.Bot
	case Reviewed:
		// GitHub wraps a single reply in a review of its own.
		return e.Verdict == Pending || (e.Verdict == Commented && e.Points == 0 && !e.HasText)
	case ClosedIt:
		return merged
	case Opened, Committed, BaseMergedIn, ForcePushed, Replied, Requested, Retracted, MadeReady, MadeDraft, MergedInto, ReopenedIt:
		return false
	}
	return false
}

func (e Event) continues(previous Event) bool {
	return e.Kind == previous.Kind && e.Who.Login == previous.Who.Login && e.At.Sub(previous.At) < burst
}

// describe puts events of one kind by one person into words.
func describe(group []Event) string {
	last := group[len(group)-1]
	switch last.Kind {
	case Opened:
		return "opened the PR"
	case Committed:
		return "committed " + strings.Join(texts(group), "; ")
	case BaseMergedIn:
		return "merged the base branch in (" + last.Text + ")"
	case ForcePushed:
		return "force-pushed" + times(group)
	case Reviewed:
		return describeReviews(group)
	case Replied:
		return fmt.Sprintf("replied in review threads (%d)", len(group))
	case Remarked:
		return "commented on the PR" + times(group)
	case Requested:
		return "requested a review from " + subjects(group)
	case Retracted:
		return "dismissed the review of " + subjects(group)
	case MadeReady:
		return "marked it ready for review"
	case MadeDraft:
		return "turned it into a draft"
	case MergedInto:
		return "MERGED it into " + last.Text
	case ClosedIt:
		return "closed it"
	case ReopenedIt:
		return "reopened it"
	}
	return string(last.Kind)
}

func describeReviews(group []Event) string {
	var verdicts []string
	points := 0
	for _, review := range group {
		points += review.Points
		verdict := string(review.Verdict)
		if review.Dismissed {
			verdict += " (dismissed later)"
		}
		if review.Verdict != Commented || review.Dismissed {
			verdicts = append(verdicts, verdict)
		}
	}
	if len(verdicts) == 0 {
		verdicts = []string{string(Commented)}
	}
	return fmt.Sprintf("reviewed: %s, %d inline comment(s)", strings.Join(verdicts, ", "), points)
}

func texts(group []Event) []string {
	out := make([]string, len(group))
	for i, event := range group {
		out[i] = event.Text
	}
	return out
}

func subjects(group []Event) string {
	var names []string
	for _, event := range group {
		if name := event.Subject.String(); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

func times(group []Event) string {
	if len(group) == 1 {
		return ""
	}
	return fmt.Sprintf(" (%d times)", len(group))
}
