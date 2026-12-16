package tui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

// reportTime is how long writing a report may take, with reading the week first.
const reportTime = 2 * time.Minute

// weekView is the screen with the numbers of a week.
type weekView struct {
	of      week.Week
	numbers map[week.Week]week.Numbers
	reports map[week.Week]weekly.Report
	reading bool
	failure error
	scroll  scroll
}

// reminder says when it's time for the report of a week.
type reminder struct {
	week week.Week
	show bool
}

type (
	weekMsg struct {
		of      week.Week
		numbers week.Numbers
		state   weekly.State
		// asked says that this is GitHub's answer, and not only what was known.
		asked bool
		err   error
	}
	reportMsg struct {
		of      week.Week
		report  weekly.Report
		found   bool
		written bool
		err     error
	}
)

func (d *Dashboard) thisWeek() week.Week { return week.Of(d.now().In(d.settings.Calendar.Zone)) }

// inWeek translates what keys mean on this screen.
func (d *Dashboard) inWeek(a action) action {
	switch a.verb { //nolint:exhaustive // the others do nothing here
	case showWeek:
		return action{verb: back}
	case refresh:
		return action{verb: writeReport}
	case browse:
		return action{verb: openReport}
	case mainStep:
		if _, written := d.week.reports[d.week.of]; written {
			return action{verb: openReport}
		}
		return action{verb: writeReport}
	case move:
		d.week.scroll.by(a.n)
	case scrollDetails, scrollList:
		d.week.scroll.by(a.n)
	case back, help, quit, pick, otherWeek, writeReport, openReport:
		return a
	}
	return action{}
}

// openWeek shows this week, and reads what's missing.
func (d *Dashboard) openWeek() tea.Cmd {
	d.reminder.show = false // you've seen it
	d.week = &weekView{of: d.thisWeek(), numbers: make(map[week.Week]week.Numbers), reports: make(map[week.Week]weekly.Report)}
	return d.lookAtWeek()
}

// turnTo goes some weeks on or back.
func (d *Dashboard) turnTo(by int) tea.Cmd {
	if !d.hasWeek(by) {
		return nil
	}
	d.week.of, d.week.scroll, d.week.failure = d.week.of.Add(by), scroll{}, nil
	return d.lookAtWeek()
}

func (d *Dashboard) hasWeek(by int) bool {
	of, this := d.week.of.Add(by), d.thisWeek()
	return !this.Before(of) && !of.Before(this.Add(-weekly.Back))
}

func (d *Dashboard) lookAtWeek() tea.Cmd {
	of := d.week.of
	return tea.Batch(func() tea.Msg {
		numbers, state, err := d.backend.WeekSoFar(d.ctx, of)
		return weekMsg{of: of, numbers: numbers, state: state, err: err}
	}, d.lookForReport(of))
}

func (d *Dashboard) lookForReport(of week.Week) tea.Cmd {
	return func() tea.Msg {
		report, found, err := d.backend.Report(d.ctx, of)
		return reportMsg{of: of, report: report, found: found, err: err}
	}
}

// counted takes in the numbers of a week.
func (d *Dashboard) counted(msg weekMsg) tea.Cmd {
	v := d.week
	if v == nil {
		return nil
	}
	if msg.asked {
		v.reading = false
	}
	if msg.err != nil {
		if msg.of == v.of {
			v.failure = msg.err
		}
		return nil
	}
	if msg.state != weekly.Unread {
		v.numbers[msg.of] = msg.numbers
	}
	switch {
	case msg.of == v.of && msg.state == weekly.Current:
		v.failure = nil
	case msg.asked: // you went on meanwhile, and now more is known about that week too
		return d.lookAtWeek()
	case msg.of == v.of && !v.reading:
		v.reading = true
		return func() tea.Msg {
			numbers, err := d.backend.Week(d.ctx, msg.of)
			return weekMsg{of: msg.of, numbers: numbers, state: weekly.Current, asked: true, err: err}
		}
	}
	return nil
}

func (d *Dashboard) writeReport() tea.Cmd {
	of := d.week.of
	if d.writing {
		d.say("The report is on its way.")
		return nil
	}
	d.writing = true
	list := d.list
	result := make(chan reportMsg, 1)
	d.work.Go(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(d.ctx), reportTime)
		defer cancel()
		report, err := d.backend.WriteReport(ctx, of, list)
		result <- reportMsg{of: of, report: report, found: err == nil, written: true, err: err}
	})
	return func() tea.Msg { return <-result }
}

// reported takes in whether there's a report, or that a new one is ready.
func (d *Dashboard) reported(msg reportMsg) {
	if msg.written {
		d.writing = false
		if msg.err != nil {
			d.say("The report isn't written. " + sentence(msg.err))
			return
		}
		d.say(d.look.symbol("📝") + "The report about week " + strconv.Itoa(msg.of.Number) + " is ready.")
	}
	if msg.err != nil {
		return // there's one or there isn't: writing a new one works in any case
	}
	if d.week != nil && msg.found {
		d.week.reports[msg.of] = msg.report
	}
	if msg.of == d.reminder.week {
		d.reminder.show = !msg.found && d.week == nil
	}
}

func (d *Dashboard) openReport() tea.Cmd {
	report, written := d.week.reports[d.week.of]
	if !written {
		d.say("There's no report about this week yet.")
		return nil
	}
	editor, err := d.backend.Editor(report.Path)
	if err != nil {
		d.say(sentence(err))
		return nil
	}
	return tea.Exec(&handover{func() error { return d.backend.Hand(d.ctx, editor) }}, func(err error) tea.Msg { return doneMsg{err: err} })
}

// remind finds out once a week whether the report is due and not written yet.
func (d *Dashboard) remind() tea.Cmd {
	this := d.thisWeek()
	if !d.settings.Calendar.ReportDue(d.now()) {
		d.reminder = reminder{}
		return nil
	}
	if d.reminder.week == this {
		return nil
	}
	d.reminder = reminder{week: this}
	return d.lookForReport(this)
}

// drawWeek fills the whole screen.
func (d *Dashboard) drawWeek() *sheet {
	out := d.weekHeader()
	below := d.weekFooter()
	out.below(d.week.scroll.show(d.weekText(), d.height-out.height()-below.height(), 0, 0, action{verb: scrollDetails}, d.look))
	out.below(below)
	return out
}

func (d *Dashboard) weekHeader() *sheet {
	l, v := d.look, d.week
	out := newSheet(d.width)
	title := " " + l.strong(plain, fmt.Sprintf("WEEK %d", v.of.Number)) + "  " + l.as(quiet, v.of.Days())
	turn := func(by int) string {
		if !d.hasWeek(by) {
			return ""
		}
		number := strconv.Itoa(v.of.Add(by).Number)
		if by < 0 {
			return "  " + l.strong(plain, "‹") + " " + l.as(plain, number) + "  "
		}
		return "  " + l.as(plain, number) + " " + l.strong(plain, "›") + "  "
	}
	before, after := turn(-1), turn(1)
	line := &strip{}
	line.put(fit(title, d.width-ansi.StringWidth(before)-ansi.StringWidth(after)))
	line.putFor(action{verb: otherWeek, n: -1}, before)
	line.putFor(action{verb: otherWeek, n: 1}, after)
	line.onto(out, "")
	out.add(d.rule())
	return out
}

func (d *Dashboard) weekFooter() *sheet {
	l := d.look
	out := newSheet(d.width)
	if d.notice != "" && d.now().Before(d.until) {
		for _, line := range wrap(d.notice, d.width-2) {
			out.addFor(action{verb: back}, " "+l.as(plain, line))
		}
	}
	_, written := d.week.reports[d.week.of]
	again := button{key: d.keyOf(refresh, ""), label: "Write the report", tone: claude, does: action{verb: writeReport}}
	var all []button
	if written {
		all = append(all, button{key: d.keyOf(browse, ""), label: "Open the report", tone: claude, does: action{verb: openReport}})
		again.label, again.tone = "Write it again", plain
	}
	if !d.writing {
		all = append(all, again)
	}
	all = append(all, button{key: "esc", label: "Back", tone: plain, does: action{verb: back}})
	s := boxes
	switch {
	case d.width < stacked:
		s = pads
	case d.height < 30:
		s = slim
	}
	out.below(shifted(l.buttons(d.width-2, s, all), 1, d.width))
	return out
}

// weekText is everything between the header and the buttons.
func (d *Dashboard) weekText() *sheet {
	l, v := d.look, d.week
	out := newSheet(d.width)
	paragraph := func(r role, text string) {
		for _, line := range wrap(text, d.width-2) {
			out.add(" " + l.as(r, line))
		}
	}
	numbers, known := v.numbers[v.of]
	switch {
	case v.failure != nil:
		paragraph(needs, sentence(v.failure))
		if known {
			paragraph(quiet, "The newest changes are missing here.")
		}
		out.add("")
	case !known:
		paragraph(quiet, "Reading your weeks from GitHub. The first time takes about 20 seconds.")
		return out
	}
	if known {
		d.table(out, numbers)
	}
	if v.of == d.thisWeek() {
		out.add(" " + l.symbol("🧊") + l.strong(plain, "STUCK"))
		d.stuck(out)
		out.add("")
	}
	if report, written := v.reports[v.of]; written || d.writing {
		out.add(" " + l.symbol("📝") + l.strong(plain, "REPORT"))
		d.aboutReport(out, report, written)
		out.add("")
	}
	if known {
		paragraph(quiet, fmt.Sprintf("Times count your working hours only. A day has %g of them.", d.settings.Calendar.Day().Hours()))
	}
	return out
}

func symbolOf(part week.Part) string {
	return map[week.Part]string{week.YourPRs: "🚀", week.YourReviews: "👀", week.ClaudeShare: "🤖"}[part]
}

// table shows the numbers, with eight weeks of each.
func (d *Dashboard) table(out *sheet, numbers week.Numbers) {
	l := d.look
	const label, value, oneLine = 34, 9, 80
	var part week.Part
	for _, row := range d.settings.Calendar.Table(numbers) {
		if row.Part != part {
			if part != "" {
				out.add("")
			}
			part = row.Part
			out.add(" " + l.symbol(symbolOf(part)) + l.strong(plain, strings.ToUpper(string(part))))
		}
		tone := quiet
		switch row.Verdict {
		case week.Better:
			tone = good
		case week.Worse:
			tone = plain
		case week.NoVerdict:
		}
		trend := l.bars(row.Heights) + "   " + l.as(tone, row.Word)
		if d.width >= oneLine {
			out.add("    " + fit(l.as(plain, row.Label), label) + right(l.strong(plain, row.Value), value) + "   " + trend)
		} else {
			out.add(spread("  "+l.as(plain, row.Label), l.strong(plain, row.Value)+" ", d.width), "    "+trend)
		}
		if row.Detail != "" {
			for _, line := range wrap(row.Detail, d.width-5) {
				out.add("    " + l.as(quiet, line))
			}
		}
	}
	out.add("")
}

// bars draw a trend. The last one is the week itself.
func (l look) bars(heights []int) string {
	const marks = "·▁▂▃▄▅▆▇█"
	var out strings.Builder
	for i, height := range heights {
		tone := quiet
		if i == len(heights)-1 {
			tone = plain
		}
		out.WriteString(l.as(tone, string([]rune(marks)[height])))
	}
	return out.String()
}

// stuck lists what hasn't moved for too long. Each leads to its details.
func (d *Dashboard) stuck(out *sheet) {
	l := d.look
	some := false
	for _, row := range d.list.Rows {
		if !row.Stuck {
			continue
		}
		some = true
		why := row.Sentence
		if row.Group == board.NeedsYou {
			why = "Waiting for you: " + why
		}
		why += ", for " + d.settings.Calendar.Took(d.settings.Calendar.Between(row.Since, d.now()))
		lines := []string{"    " + l.as(quiet, row.PR.Ref.Short()) + "  " + l.as(plain, board.Headline(row.PR.Title, row.Team))}
		for _, line := range wrap(why, d.width-7) {
			lines = append(lines, "      "+l.as(quiet, line))
		}
		out.addFor(action{verb: pick, pr: row.PR.Ref.Key()}, lines...)
	}
	if !some {
		out.add("    " + l.as(quiet, "Nothing"))
	}
}

func (d *Dashboard) aboutReport(out *sheet, report weekly.Report, written bool) {
	l := d.look
	paragraph := func(r role, text string) {
		for _, line := range wrap(text, d.width-5) {
			out.add("    " + l.as(r, line))
		}
	}
	if d.writing {
		paragraph(claude, "Claude is writing. This takes a few seconds.")
		return
	}
	if !written {
		return
	}
	at := report.Written.In(d.options.Zone)
	paragraph(plain, "Written "+d.day(at)+" at "+at.Format("15:04")+". It's yours to correct, and it isn't sent anywhere.")
	switch {
	case report.Plain != "":
		paragraph(needs, "Claude couldn't be asked, so it has only the facts. "+sentence(errors.New(report.Plain)))
	case report.Doubts == 1:
		paragraph(needs, "One place is marked for you to check.")
	case report.Doubts > 1:
		paragraph(needs, fmt.Sprintf("%d places are marked for you to check.", report.Doubts))
	}
	paragraph(quiet, report.Path)
}
