package tui

import (
	"strings"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

// verb is one thing that the dashboard can do. Keys, clicks and taps all end in one of these.
type verb int

const (
	nothing verb = iota
	move
	pick
	openIt
	back
	mainStep
	start
	startAuto
	fleche
	flecheAuto
	goAhead
	notYet
	goThere
	browse
	stop
	showTeam
	turnTeam
	showMore
	find
	found
	refresh
	help
	quit
	scrollList
	scrollDetails
	scrollDialog
	choose
	write
	leave
	confirm
	showWeek
	otherWeek
	writeReport
	openReport
	seenUnasked
)

// action is a verb with what it's about.
type action struct {
	verb verb
	// pr is the key of a pull request. If it's empty, the selected one is meant.
	pr string
	// n is a number of lines, rows or teams, the place of a team, or the place of an answer.
	n int
	// question is the one that an answer belongs to.
	question int64
}

// offer is something that makes sense for a pull request right now.
type offer struct {
	verb  verb
	label string
	tone  role
}

// offers lists them with the most important one first. Buttons, the footer and the keys all go by it, so nothing is
// possible in one way only.
func (d *Dashboard) offers(row board.Row) []offer {
	var out []offer
	ref := row.PR.Ref
	if _, busy := d.errands[ref.Key()]; busy {
		return []offer{{browse, "Browser", plain}}
	}
	if len(d.claude.questions(ref)) > 0 {
		out = append(out, offer{mainStep, "Answer", needs})
	}
	if merged(row) { // nothing is left to decide, but Claude may still be there
		out = append(out, offer{browse, "Browser", plain})
		if _, running := d.claude.session(ref); running {
			out = append(out, offer{goThere, "Claude", plain}, offer{stop, "Stop", bad})
		}
		return out
	}
	if h, holding := d.claude.hold(ref); holding {
		out = append(out, offer{goAhead, "Go ahead, " + strings.ReplaceAll(string(h.Kind), "-", " "), good}, offer{notYet, "Not yet", plain})
	}
	if _, running := d.claude.session(ref); running {
		tone := claude
		if row.Reason == board.ForHelp || row.Reason == board.ForHalt {
			tone = needs
		}
		return append(out, offer{goThere, "Claude", tone}, offer{browse, "Browser", plain}, offer{stop, "Stop", bad})
	}
	if len(out) == 0 || row.Reason == board.ForAnswer {
		if row.Update {
			out = append(out, d.starts(row, fleche, flecheAuto, "Flèche", claude)...)
		}
		name := "Defend"
		if row.PR.MyRole() == pull.Reviewer {
			name = "Attack"
		}
		tone := claude
		if row.Update { // Flèche is the one that fits best, and only the main button stands out
			tone = plain
		}
		out = append(out, d.starts(row, start, startAuto, name, tone)...)
	}
	return append(out, offer{browse, "Browser", plain})
}

// starts are the two ways to start a skill, the team's default first.
func (d *Dashboard) starts(row board.Row, hold, auto verb, name string, tone role) []offer {
	first, second := offer{hold, name, tone}, offer{auto, name + ", auto", plain}
	if d.finish(row) == board.Auto {
		first, second = offer{auto, name + ", auto", tone}, offer{hold, name, plain}
	}
	return []offer{first, second}
}

// finish is who does the last step unless you say otherwise.
func (d *Dashboard) finish(row board.Row) board.Finish {
	team, _ := d.settings.Teams.Of(row.PR.Title, row.PR.Ref.Repository())
	return team.Finish
}

// possible says whether a verb makes sense for a pull request right now.
func (d *Dashboard) possible(row board.Row, v verb) bool {
	for _, o := range d.offers(row) {
		if o.verb == v {
			return true
		}
	}
	return false
}

// whyNot explains why a verb does nothing for a pull request right now.
func (d *Dashboard) whyNot(row board.Row, v verb) string {
	name := row.PR.Ref.Short()
	if busy, ok := d.errands[row.PR.Ref.Key()]; ok {
		return busy.text
	}
	if merged(row) && v != goThere && v != stop {
		return name + " is merged already."
	}
	_, running := d.claude.session(row.PR.Ref)
	switch v { //nolint:exhaustive // the others are always possible
	case goAhead, notYet:
		return "Claude doesn't wait for a go-ahead on " + name + "."
	case goThere, stop:
		return "Claude isn't running on " + name + "."
	case start, startAuto, fleche, flecheAuto:
		if running {
			return "Claude is already on " + name + "."
		}
		if (v == fleche || v == flecheAuto) && !row.Update {
			return "Flèche is only for package updates by bots, and " + name + " isn't one."
		}
		return "Claude waits for your go-ahead on " + name + "."
	}
	return ""
}

// main is what Enter does. It never gives the go-ahead.
func (d *Dashboard) main(row board.Row) verb {
	for _, o := range d.offers(row) {
		if o.verb != goAhead && o.verb != notYet {
			return o.verb
		}
	}
	return nothing
}
