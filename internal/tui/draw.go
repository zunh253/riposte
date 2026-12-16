package tui

import (
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

// The sizes at which the layout changes.
const (
	sideBySide = 110
	stacked    = 70
	stackedMin = 34 // rows
	smallest   = 38
	smallestUp = 16
)

// roomForOne says that the list and the details don't fit at the same time.
func (d *Dashboard) roomForOne() bool {
	return d.width < stacked || (d.width < sideBySide && d.height < stackedMin)
}

// answersHere says that the details fill the screen, so the number keys are for answers and not for teams.
func (d *Dashboard) answersHere() bool { return d.open && d.roomForOne() }

// tooSmall says that there's no room for anything. Before the size is known, nobody can say that.
func (d *Dashboard) tooSmall() bool {
	return d.width > 0 && (d.width < smallest || d.height < smallestUp)
}

// draw makes the next frame.
func (d *Dashboard) draw() {
	if d.width == 0 {
		return
	}
	if d.tooSmall() {
		out := newSheet(d.width)
		for _, line := range wrap(fmt.Sprintf("Riposte needs %d columns and %d rows.", smallest, smallestUp), d.width) {
			out.add(line)
		}
		d.frame = out.part(0, d.height)
		return
	}
	out := d.drawUnasked()
	if d.week != nil {
		out.below(d.drawWeek(d.height - out.height()))
	} else {
		out.below(d.header())
		below := d.footer()
		out.below(d.body(d.height - out.height() - below.height()))
		out.below(below)
	}
	if d.dialog != nil {
		top, x, y := d.drawDialog()
		out.cover(top, x, y)
	}
	d.frame = out.part(0, d.height)
}

// drawUnasked says for what Claude now finishes without asking. It's on top of every screen, because an instruction to
// Claude can't prevent that change, so you have to see it. All of it is one target for a finger.
func (d *Dashboard) drawUnasked() *sheet {
	out := newSheet(d.width)
	d.escConfirms = len(d.unasked) > 0 && d.nothingToClose()
	if len(d.unasked) == 0 {
		return out
	}
	l := d.look
	ok := l.strong(plain, "OK") + " "
	if d.escConfirms && d.width >= stacked {
		ok = l.as(quiet, "esc") + "  " + ok
	}
	lines := wrap("Claude now merges and approves by itself for "+board.And(d.unasked)+".", d.width-ansi.StringWidth(ok)-3)
	for i, line := range lines {
		lines[i] = " " + l.strong(needs, line)
	}
	lines[0] = spread(lines[0], ok, d.width)
	out.addFor(action{verb: seenUnasked}, lines...)
	return out
}

func (d *Dashboard) body(height int) *sheet {
	if d.roomForOne() {
		if d.open {
			out := newSheet(d.width)
			out.addFor(action{verb: back}, "", " "+d.look.strong(plain, "‹ Back"))
			out.below(d.drawDetails(d.width, height-2))
			return out
		}
		return d.listPart(d.width, height, d.width < stacked)
	}
	if d.width >= sideBySide {
		left := d.listWidth()
		return beside(d.listPart(left, height, false), d.drawDetails(d.width-left-1, height), d.look.as(faint, "│"))
	}
	top := height * 11 / 20
	out := d.listPart(d.width, top, false)
	out.add(d.rule())
	out.below(d.drawDetails(d.width, height-top-1))
	return out
}

func (d *Dashboard) listPart(width, height int, narrow bool) *sheet {
	content, top, bottom := d.drawList(width, narrow)
	return d.rows.show(content, height, top, bottom, action{verb: scrollList}, d.look)
}

// overDetails says whether a place on the screen belongs to the details.
func (d *Dashboard) overDetails(x, y int) bool {
	switch {
	case d.roomForOne():
		return d.open
	case d.width >= sideBySide:
		return x > d.listWidth()
	}
	return y > d.height*11/20
}

func (d *Dashboard) rule() string { return d.look.as(faint, strings.Repeat("─", d.width)) }

// listWidth is how much the list gets when the details are next to it.
func (d *Dashboard) listWidth() int { return max(60, min(92, d.width*58/100)) }

// joined connects the rules above and below with the line between the list and the details.
func (d *Dashboard) joined(sign string) string {
	if d.width < sideBySide {
		return d.rule()
	}
	left := d.listWidth()
	return d.look.as(faint, strings.Repeat("─", left)+sign+strings.Repeat("─", d.width-left-1))
}

// header has the teams, each with how much needs you there, and how fresh the list is.
func (d *Dashboard) header() *sheet {
	out := newSheet(d.width)
	l := d.look
	type tab struct {
		name, count string
		width       int
		chosen      bool
		does        action
	}
	var tabs []tab
	wanted := 0
	add := func(n int, name string, team string, list board.List) {
		t := tab{name: " " + name + " ", chosen: d.team == team, does: action{verb: showTeam, n: n}}
		if n := needing(list.Rows); n > 0 {
			t.count = fmt.Sprintf("%d ", n)
		}
		t.width = len([]rune(t.name)) + len(t.count)
		wanted += t.width + 1
		tabs = append(tabs, t)
	}
	if len(d.settings.Teams) > 1 {
		add(0, "All", "", d.list)
		for i, team := range d.settings.Teams {
			add(i+1, team.Key, team.Key, d.list.Of(team.Key))
		}
	}

	fresh := l.freshness(d) + " "
	line := &strip{}
	line.put(" " + l.symbol(sign) + l.strong(plain, "Riposte") + "   ")
	if narrow := d.width < stacked; narrow || line.width+wanted+ansi.StringWidth(fresh) > d.width { // the teams get a line of their own
		line.onto(out, fresh)
		line, fresh = &strip{}, ""
	}
	gap := " "
	if d.width < stacked && line.width+wanted+len(tabs) < d.width {
		gap = "  " // some distance for fingers
	}
	several := wanted > d.width
	from, to := 0, 0 // where the chosen one is
	for _, t := range tabs {
		if line.width+t.width > d.width {
			line.onto(out, "")
			line = &strip{}
		}
		switch {
		case t.chosen && several:
			line.putFor(t.does, l.chosen(plain, t.name+t.count))
		case t.chosen:
			from, to = line.width, line.width+t.width
			line.putFor(t.does, l.strong(plain, t.name)+l.strong(needs, t.count))
		default:
			line.putFor(t.does, l.as(quiet, t.name)+l.as(needs, t.count))
		}
		line.put(gap)
	}
	if len(tabs) > 0 || fresh != "" {
		line.onto(out, fresh)
	}
	rule := d.joined("┬")
	if to > from {
		rule = ansi.Cut(rule, 0, from) + l.strong(plain, strings.Repeat("━", to-from)) + ansi.Cut(rule, to, d.width)
	}
	out.add(rule)
	return out
}

// hint is the key for a verb, where there's a keyboard.
func (d *Dashboard) hint(v verb) string {
	if d.width < stacked {
		return "›"
	}
	return d.keyOf(v, "")
}

func (l look) freshness(d *Dashboard) string {
	at := d.state.At.In(d.options.Zone)
	switch age := d.now().Sub(d.state.At); {
	case errors.Is(d.offline, pull.ErrSignedOut):
		return l.strong(needs, "signed out of GitHub")
	case d.offline != nil:
		return l.strong(needs, "offline since "+d.offlineAt.In(d.options.Zone).Format("15:04"))
	case d.state.At.IsZero():
		return l.as(quiet, "loading")
	case d.refreshing && age > unfresh:
		return l.as(quiet, "from "+d.day(at)+" "+at.Format("15:04"))
	case d.saving:
		return l.as(quiet, "updated "+board.Age(age)+" ago, saving requests")
	case age < unfresh/5:
		return l.as(quiet, "up to date")
	}
	return l.as(quiet, "updated "+board.Age(d.now().Sub(d.state.At))+" ago")
}

// footer names the keys that work right now, or shows a message. On a phone there are no keys to name.
func (d *Dashboard) footer() *sheet {
	out := newSheet(d.width)
	l := d.look
	switch {
	case d.finding:
		out.add(d.joined("┴"))
		line := &strip{}
		line.put(fit(" "+l.symbol("🔎")+l.strong(plain, "Find: ")+d.query.draw(l, d.width-22), d.width-8))
		line.putFor(action{verb: found}, "  "+l.strong(plain, "Done")+"  ")
		line.onto(out, "")
		return out
	case d.saying():
		out.add(d.joined("┴"))
		for _, line := range wrap(d.notice, d.width-2) {
			out.addFor(action{verb: back}, " "+l.as(plain, line))
		}
		return out
	case d.width < stacked:
		if d.open {
			return out
		}
		out.add(d.rule())
		line, third := &strip{}, d.width/3
		line.putFor(action{verb: refresh}, fit("   "+l.as(quiet, "Refresh"), third))
		line.putFor(action{verb: showWeek}, fit("   "+l.as(quiet, "Week"), third))
		line.putFor(action{verb: help}, fit("   "+l.as(quiet, "More"), d.width-2*third))
		line.onto(out, "")
		return out
	}

	type hint struct {
		key, label string
		does       action
	}
	var hints []hint
	if row, ok := d.current(); ok && d.roomForOne() && !d.open { // elsewhere, there are buttons with the keys on them
		for _, o := range d.offers(row) {
			hints = append(hints, hint{d.keyOf(o.verb, o.label), o.label, action{verb: o.verb}})
		}
	}
	answering := d.answersHere() && len(d.claude.questions(d.ref())) > 0 // then some keys are for the answers
	if len(d.settings.Teams) > 1 {
		hints = append(hints, hint{d.keysOf(turnTeam), "Team", action{verb: turnTeam, n: 1}})
	}
	for _, general := range []struct {
		verb  verb
		label string
	}{{find, "Find"}, {showWeek, "Week"}, {refresh, "Refresh"}, {quit, "Quit"}} {
		if general.verb == refresh && answering {
			continue
		}
		hints = append(hints, hint{d.keyOf(general.verb, ""), general.label, action{verb: general.verb}})
	}
	last := hint{d.keyOf(help, ""), "All keys", action{verb: help}}
	width := func(h hint) int { return ansi.StringWidth(h.key + " " + h.label) }

	line := &strip{}
	line.put(" ")
	put := func(h hint) {
		line.putFor(h.does, l.strong(plain, h.key)+l.as(quiet, " "+h.label))
		line.put("   ")
	}
	for _, h := range hints {
		if line.width+width(h)+3+width(last) > d.width {
			break
		}
		put(h)
	}
	put(last)
	out.add(d.joined("┴"))
	line.onto(out, "")
	return out
}
