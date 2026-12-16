// Package alert decides what's worth an interruption. There are three reasons and no more: a new pull request, Claude
// needs a person, and merged.
package alert

import (
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

// Kind is one of the three reasons.
type Kind string

// The kinds, the most important one first.
const (
	Needed Kind = "needed"
	New    Kind = "new"
	Merged Kind = "merged"
)

// Reason is something worth an alert, for as long as it's true.
type Reason struct {
	Kind Kind
	PR   pull.Ref
	// Key tells two reasons on the same pull request apart, such as a second question from the first.
	Key string
	// Title and Text are what the alert says.
	Title string
	Text  string
	// Prompt says that Claude Code itself is asking. If its tab can tell you, that's enough.
	Prompt bool
}

// ID is the same for the same reason, also after a restart.
func (r Reason) ID() string { return r.PR.Key() + " " + r.Key }

// Reasons finds everything in the list that's worth an alert. It takes the whole list, whatever the screen shows of it.
func Reasons(list board.List) []Reason {
	var out []Reason
	for _, row := range list.Rows {
		about := func(kind Kind, key, title, text string) {
			out = append(out, Reason{Kind: kind, PR: row.PR.Ref, Key: key, Title: title, Text: text})
		}
		name, headline := row.PR.Ref.Short(), board.Headline(row.PR.Title, row.Team)
		if row.PR.Author.Login != row.PR.Me.Login {
			about(New, "new", "New from "+row.PR.Author.Short(), name+" "+headline)
		}
		for _, question := range row.Work.Questions {
			about(Needed, since("question", question.Asked), "Claude asks about "+name, question.Text)
		}
		switch row.Reason { //nolint:exhaustive // the others are for the list only
		case board.ForGoAhead:
			about(Needed, since("go-ahead", row.Since), row.Sentence+": "+name, headline)
		case board.ForHelp:
			about(Needed, since("help", row.Since), row.Sentence+": "+name, headline)
			out[len(out)-1].Prompt = true
		case board.ForHalt:
			about(Needed, since("halted", row.Since), row.Sentence+": "+name, headline)
		}
	}
	for _, done := range list.Done {
		out = append(out, Reason{
			Kind: Merged, PR: done.PR.Ref, Key: "merged", Title: "Merged: " + done.PR.Ref.Short(), Text: board.Headline(done.PR.Title, done.Team),
		})
	}
	return out
}

func since(what string, at time.Time) string { return fmt.Sprintf("%s@%d", what, at.Unix()) }

// Known are the reasons that you've been told of, by their ID.
type Known map[string]State

// State is what's known about a reason.
type State struct {
	// Looked says that a new pull request was on the screen while you were there.
	Looked bool
}

// Moment is what matters about right now.
type Moment struct {
	// Looking says that you're at the dashboard.
	Looking bool
	// Shown are the keys of the pull requests that a filter doesn't hide.
	Shown map[string]bool
	// Quiet says that nothing may make itself heard.
	Quiet bool
}

// Decide returns what to announce now, and what's known afterwards. A reason that's gone is forgotten, so it counts as a
// new one when it comes back.
func Decide(reasons []Reason, known Known, now Moment) (announce []Reason, after Known) {
	after = make(Known, len(reasons))
	for _, reason := range reasons {
		state, told := known[reason.ID()]
		switch {
		case told, now.Looking:
		case !now.Quiet:
			announce = append(announce, reason)
		case reason.Kind != Merged: // what still waits for you after the quiet hours is announced then
			continue
		}
		state.Looked = state.Looked || now.Looking && now.Shown[reason.PR.Key()]
		after[reason.ID()] = state
	}
	return announce, after
}

// Waiting counts the pull requests that Claude needs you for, and the new ones that you haven't looked at.
func Waiting(reasons []Reason, known Known) int {
	waiting := map[string]bool{}
	for _, reason := range reasons {
		if reason.Kind == Needed || reason.Kind == New && !known[reason.ID()].Looked {
			waiting[reason.PR.Key()] = true
		}
	}
	return len(waiting)
}

// Alert is what you get to see and hear.
type Alert struct {
	Kind  Kind
	Title string
	Text  string
	// For has the IDs of its reasons.
	For []string
}

// Bundle makes one alert of everything that came up at the same time.
func Bundle(reasons []Reason) (Alert, bool) {
	switch len(reasons) {
	case 0:
		return Alert{}, false
	case 1:
		r := reasons[0]
		return Alert{Kind: r.Kind, Title: r.Title, Text: r.Text, For: []string{r.ID()}}, true
	}
	out := Alert{}
	var parts, names []string
	seen := map[string]bool{} // each pull request counts once, for the most important reason
	for _, kind := range []Kind{Needed, New, Merged} {
		before := len(names)
		for _, reason := range reasons {
			if reason.Kind != kind {
				continue
			}
			out.For = append(out.For, reason.ID())
			if !seen[reason.PR.Key()] {
				seen[reason.PR.Key()] = true
				names = append(names, reason.PR.Short())
			}
		}
		n := len(names) - before
		if n == 0 {
			continue
		}
		if out.Kind == "" {
			out.Kind = kind
		}
		parts = append(parts, kind.count(n, len(parts) == 0))
	}
	out.Title, out.Text = strings.Join(parts, ", "), strings.Join(names, ", ")
	return out, true
}

// count says how many there are: 3 pull requests need you, 1 is new.
func (k Kind) count(n int, first bool) string {
	what, one, many := "", "needs you", "need you"
	switch k {
	case Needed:
	case New:
		one, many = "is new", "are new"
	case Merged:
		one, many = "was merged", "were merged"
	}
	if first {
		what = " pull requests"
	}
	if n == 1 {
		return "1" + strings.TrimSuffix(what, "s") + " " + one
	}
	return fmt.Sprintf("%d%s %s", n, what, many)
}
