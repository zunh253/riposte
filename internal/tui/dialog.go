package tui

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
)

type dialogKind int

const (
	confirming dialogKind = iota // "go ahead"
	refusing                     // "not yet"
	stopping
	answering
	helping
)

// dialog asks for one decision. Until it's made, nothing else can be pressed.
type dialog struct {
	kind     dialogKind
	pr       string
	hold     hold.Hold
	session  session.Session
	question question.Question
	// writing says that you answer in your own words.
	writing bool
	input   field
	scroll  scroll
}

// reasons are ready-made, because writing is hard on a phone.
func reasons() []string {
	return []string{"Wait for me", "After the release", "I want to look first"}
}

func (d *Dashboard) ask(row board.Row, q question.Question) {
	d.dialog = &dialog{kind: answering, pr: row.PR.Ref.Key(), question: q}
}

// checkDialog closes a dialog when what it's about has changed.
func (d *Dashboard) checkDialog() {
	if d.dialog == nil {
		return
	}
	still := true
	switch d.dialog.kind {
	case confirming, refusing:
		still = slices.ContainsFunc(d.claude.Holds, func(h hold.Hold) bool { return h.ID == d.dialog.hold.ID && h.Decision == hold.Undecided })
	case answering:
		still = slices.ContainsFunc(d.claude.Questions, func(q question.Question) bool { return q.ID == d.dialog.question.ID })
	case stopping:
		_, still = d.claude.session(d.dialog.session.Ref)
	case helping:
	}
	if !still {
		d.dialog = nil
		d.say("Claude doesn't wait for this any more.")
	}
}

func (d *Dashboard) dialogKey(msg tea.KeyPressMsg) tea.Cmd {
	name := msg.String()
	if d.dialog.writing {
		switch name {
		case "enter":
			return d.do(action{verb: confirm})
		case "esc":
			d.dialog.writing = false
			return nil
		}
		d.typed(msg)
		return nil
	}
	switch name {
	case "esc":
		d.dialog = nil
		return nil
	case "up", "k":
		d.dialog.scroll.by(-1)
		return nil
	case "down", "j":
		d.dialog.scroll.by(1)
		return nil
	}
	if d.dialog.kind == helping {
		d.dialog = nil
		if does, known := d.press(name); known && does.verb != help && does.verb != quit {
			return d.do(does)
		}
		return nil
	}
	for _, b := range d.dialogButtons() {
		if b.key == name && b.does.verb != back {
			return d.do(b.does)
		}
	}
	return nil
}

// dialogButtons are the possible decisions.
func (d *Dashboard) dialogButtons() []button {
	cancel := button{key: "esc", label: "Cancel", tone: plain, does: action{verb: back}}
	if d.dialog.writing {
		return []button{{key: "⏎", label: "Send", tone: good, does: action{verb: confirm}}, {key: "esc", label: "Back", tone: plain, does: action{verb: back}}}
	}
	switch d.dialog.kind {
	case confirming:
		label := "Merge"
		if d.dialog.hold.Kind == hold.Approve {
			label = "Approve"
		}
		return []button{{key: "y", label: label, tone: good, does: action{verb: confirm}}, cancel}
	case stopping:
		return []button{{key: "y", label: "Stop Claude", tone: bad, does: action{verb: confirm}}, cancel}
	case refusing:
		var out []button
		for i, reason := range reasons() {
			out = append(out, button{key: strconv.Itoa(i + 1), label: reason, tone: needs, does: action{verb: choose, n: i}})
		}
		return append(out, button{key: "r", label: "In your own words", tone: plain, does: action{verb: write}}, cancel)
	case answering:
		return append(answers(d.dialog.question), cancel)
	case helping:
	}
	return []button{{key: "esc", label: "Back", tone: plain, does: action{verb: back}}}
}

// answers are the ways to settle a question. Claude's own recommendation comes first and says so.
func answers(q question.Question) []button {
	var out []button
	for i, option := range q.Options {
		tone := needs
		if i == 0 {
			tone, option = good, option+" (recommended)"
		}
		out = append(out, button{key: strconv.Itoa(i + 1), label: option, tone: tone, long: true, does: action{verb: choose, n: i, question: q.ID}})
	}
	return append(out,
		button{key: "r", label: "Reply in your own words", tone: plain, does: action{verb: write, question: q.ID}},
		button{key: "l", label: "Let Claude decide", tone: plain, does: action{verb: leave, question: q.ID}},
	)
}

// decide takes in what you chose, in a dialog or directly next to a question.
func (d *Dashboard) decide(a action) tea.Cmd {
	if d.dialog == nil {
		i := slices.IndexFunc(d.claude.Questions, func(q question.Question) bool { return q.ID == a.question })
		if i < 0 {
			return nil
		}
		d.dialog = &dialog{kind: answering, pr: d.claude.Questions[i].Ref.Key(), question: d.claude.Questions[i]}
	}
	open := d.dialog
	if a.verb == write {
		open.writing = true
		return nil
	}
	written := strings.TrimSpace(open.input.value())
	switch {
	case open.writing && written == "":
		return nil
	case open.writing && open.kind == refusing:
		return d.decided(open.hold, hold.NotYet, written)
	case open.writing:
		return d.answered(open.question, question.Answered, written)
	case open.kind == confirming && a.verb == confirm:
		return d.decided(open.hold, hold.Go, "")
	case open.kind == refusing && a.verb == choose && a.n < len(reasons()):
		return d.decided(open.hold, hold.NotYet, reasons()[a.n])
	case open.kind == answering && a.verb == choose && a.n < len(open.question.Options):
		return d.answered(open.question, question.Answered, open.question.Options[a.n])
	case open.kind == answering && a.verb == leave:
		return d.answered(open.question, question.Left, "")
	case open.kind == stopping && a.verb == confirm:
		s := open.session
		d.dialog = nil
		return d.run("", "Claude is stopped on "+s.Ref.Short()+". The conversation is still there: `claude --resume`", func() error { return d.backend.Stop(d.ctx, s) })
	}
	return nil
}

// drawDialog returns the dialog, and where it goes: in the middle, or over everything if there's little room.
func (d *Dashboard) drawDialog() (top *sheet, x, y int) {
	whole := d.width < stacked
	width := min(76, d.width-4)
	if whole {
		width = d.width
	}
	inner, height := width-6, d.height-4
	if whole {
		inner, height = width-2, d.height
	}

	text := d.dialogText(inner)
	s := boxes
	switch {
	case whole:
		s = pads
	case d.height < 30:
		s = slim
	}
	all := d.dialogButtons()
	if s != pads && (d.dialog.kind == answering || d.dialog.kind == refusing) && !d.dialog.writing {
		s = slim
	}
	below := newSheet(inner)
	if d.dialog.writing {
		below.add("", d.look.as(needs, "› ")+d.dialog.input.draw(d.look, inner-4))
	}
	below.add("")
	if s == slim && d.dialog.kind != confirming && d.dialog.kind != stopping {
		for _, b := range all { // options can be long, so each one gets its own lines
			below.below(d.look.option(inner, b))
		}
	} else {
		below.below(d.look.buttons(inner, s, all))
	}

	room := height - below.height() - 2
	visible := d.dialog.scroll.show(text, min(text.height(), max(3, room)), 0, 0, action{verb: scrollDialog}, d.look)
	visible.below(below)
	if whole {
		out := newSheet(width)
		out.below(shifted(visible.part(0, max(visible.height(), height)), 1, width))
		return out, 0, 0
	}
	out := d.look.framed(visible, width)
	return out, (d.width - width) / 2, max(0, (d.height-out.height())/2)
}

// option is a possible answer with its key. It wraps, because an answer that's cut off can't be chosen.
func (l look) option(width int, b button) *sheet {
	out := newSheet(width)
	var lines []string
	for i, part := range wrap(b.label, width-6) {
		key := strings.Repeat(" ", 6)
		if i == 0 {
			key = l.strong(b.tone, fit(" "+b.key, 5)) + " "
		}
		lines = append(lines, key+l.as(b.tone, part))
	}
	out.addFor(b.does, lines...)
	return out
}

// shifted moves a sheet to the right inside a wider one.
func shifted(s *sheet, by, width int) *sheet {
	out := newSheet(width)
	for _, line := range s.lines {
		out.add(strings.Repeat(" ", by) + line)
	}
	for _, z := range s.zones {
		z.x += by
		out.zones = append(out.zones, z)
	}
	return out
}

// framed draws a border around a sheet, with some air inside.
func (l look) framed(s *sheet, width int) *sheet {
	inner := shifted(s, 2, width-2)
	out := newSheet(width)
	line := strings.Repeat("─", width-2)
	edge := l.as(quiet, "│")
	out.add(l.as(quiet, "╭"+line+"╮"), edge+strings.Repeat(" ", width-2)+edge)
	for _, z := range inner.zones {
		z.x++
		z.y += out.height()
		out.zones = append(out.zones, z)
	}
	for _, text := range inner.lines {
		out.add(edge + text + edge)
	}
	out.add(edge+strings.Repeat(" ", width-2)+edge, l.as(quiet, "╰"+line+"╯"))
	return out
}

func (d *Dashboard) dialogText(width int) *sheet {
	out := newSheet(width)
	l, open := d.look, d.dialog
	row, _ := d.row(open.pr)
	paragraph := func(r role, text string) {
		for _, line := range wrap(text, width) {
			out.add(l.as(r, line))
		}
	}
	title := func(text string) {
		for _, line := range wrap(text, width) {
			out.add(l.strong(plain, line))
		}
	}
	switch open.kind {
	case helping:
		d.helpText(out)
	case answering:
		title(row.PR.Title)
		out.add(l.as(quiet, row.PR.Ref.Short()), "")
		d.questionText(out, open.question)
	case stopping:
		title("Stop Claude on " + row.PR.Ref.Short() + "?")
		out.add("")
		paragraph(plain, row.PR.Title)
		paragraph(quiet, "The conversation stays, and you can start again at any time.")
	case confirming, refusing:
		h := open.hold
		what := fmt.Sprintf("Merge %s into %s?", row.PR.Ref.Short(), row.PR.Base)
		if h.Kind == hold.Approve {
			what = "Approve " + row.PR.Ref.Short() + "?"
		}
		if open.kind == refusing {
			what = "What should Claude wait for?"
		}
		title(what)
		out.add("")
		paragraph(plain, row.PR.Title)
		paragraph(quiet, strings.Join(facts(row.PR, h), " · "))
		if h.Text != "" && open.kind == confirming {
			out.add("")
			paragraph(plain, l.symbol("🤖")+h.Text)
		}
	}
	return out
}

// facts are what a go-ahead relies on.
func facts(pr pull.PR, h hold.Hold) []string {
	out := []string{h.Head[:min(7, len(h.Head))]}
	if h.Kind == hold.Merge {
		if approvals := pr.Approvals(); len(approvals) > 0 {
			var who []string
			for _, review := range approvals {
				who = append(who, review.Author.Short())
			}
			out = append(out, "approved by "+strings.Join(who, " and "))
		}
	}
	if passed := len(pr.ChecksWith(pull.Passed)); passed > 0 {
		out = append(out, plural(passed, "check")+" passed")
	}
	return out
}

func (d *Dashboard) helpText(out *sheet) {
	l := d.look
	out.add(l.strong(plain, "Keys"), "")
	line := func(does action, key, about string) {
		out.addFor(does, l.strong(needs, fit(key, 10))+l.as(plain, about))
	}
	for _, b := range d.bindings {
		keys := make([]string, len(b.keys))
		for i, key := range b.keys {
			keys[i] = key
			if sign := short()[key]; sign != "" {
				keys[i] = sign
			}
		}
		line(b.does, strings.Join(keys, " "), b.about)
	}
	line(action{verb: showTeam}, "1-9, 0", "One team, all teams")
	line(action{verb: scrollDetails, n: 5}, "pgup pgdn", "Scroll the details")
	line(action{verb: back}, "esc", "Back")
	out.add("")
	for _, text := range wrap("Everything can also be clicked or tapped. The keys can be changed in the configuration, under [keys].", out.width) {
		out.add(l.as(quiet, text))
	}
}

func plural(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}
