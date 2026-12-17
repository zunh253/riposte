package tui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

const (
	barWidth = 6
	ageWidth = 8 // as in "23 d 4 h"
	// doneAtFirst is how many of today's merged pull requests are shown until you ask for all.
	doneAtFirst = 5
)

// drawList draws all groups. It also returns which lines belong to the selected row.
func (d *Dashboard) drawList(width int, narrow bool) (out *sheet, top, bottom int) {
	out = newSheet(width)
	l := d.look
	rows := d.visible()
	if d.reminder.show {
		out.addFor(action{verb: showWeek}, spread(" "+l.symbol("📝")+l.as(plain, "It's time for this week's report"), l.as(quiet, d.hint(showWeek))+" ", width))
	}
	if query := d.query.value(); query != "" && !d.finding {
		out.addFor(action{verb: back}, " "+l.symbol("🔎")+l.strong(plain, query)+l.as(quiet, fmt.Sprintf("   %d found, esc shows all", len(rows))))
	}
	if d.offline != nil {
		out.add("")
		for _, line := range wrap(sentence(d.offline), width-4) {
			out.add("  " + l.as(needs, line))
		}
	}
	switch {
	case len(d.list.Rows) == 0 && d.state.At.IsZero() && d.offline != nil: // nothing to show, and the reason is there
	case len(d.list.Rows) == 0 && d.state.At.IsZero():
		out.add("", l.as(quiet, "  Looking for your pull requests…"))
	case len(d.list.Rows) == 0:
		out.add("", l.as(plain, "  No open pull requests."))
	case len(rows) == 0 && d.query.value() != "":
		out.add("", l.as(plain, "  Nothing found."))
	default:
		if needing(rows) == 0 {
			out.add("", "  "+l.symbol("✨")+l.strong(plain, "Nobody's waiting for you."))
		}
	}

	for _, part := range []struct {
		group board.Group
		emoji string
		title string
		tone  role
	}{{board.NeedsYou, "🔔", "Needs you", needs}, {board.WithClaude, "🤖", "With Claude", claude}, {board.Waiting, "⏳", "Waiting", quiet}} {
		var members []board.Row
		for _, row := range rows {
			if row.Group == part.group {
				members = append(members, row)
			}
		}
		if len(members) == 0 {
			continue
		}
		out.add("", l.section(width, part.emoji, part.tone, part.title, len(members)), "")
		for i, row := range members {
			if i > 0 {
				out.add("")
			}
			chosen := row.PR.Ref.Key() == d.selected
			if chosen {
				top = out.height()
				if i == 0 {
					top -= 2 // its title should be visible too
				}
			}
			out.addFor(action{verb: pick, pr: row.PR.Ref.Key()}, d.drawRow(row, width, narrow, chosen)...)
			if chosen {
				bottom = out.height()
			}
		}
	}
	if from, to, chosen := d.drawDone(out, narrow); chosen {
		top, bottom = from, to
	}
	out.add("")
	return out, top, bottom
}

// sentence makes a message for people out of an error.
func sentence(err error) string {
	text := strings.Join(strings.Fields(err.Error()), " ")
	if text == "" {
		return ""
	}
	first, size := utf8.DecodeRuneInString(text)
	text = string(unicode.ToUpper(first)) + text[size:]
	if !strings.ContainsAny(text[len(text)-1:], ".!?`") {
		text += "."
	}
	return text
}

func needing(rows []board.Row) int {
	n := 0
	for _, row := range rows {
		if row.Group == board.NeedsYou {
			n++
		}
	}
	return n
}

// drawRow draws a card: the title, what it waits for, and whose it is. Where there's room, the last two share a line.
func (d *Dashboard) drawRow(row board.Row, width int, narrow, chosen bool) []string {
	l := d.look
	mark, air := " ", "  "
	if chosen {
		mark = l.strong(plain, "▌")
	}
	if narrow {
		air = " "
	}
	mark += air
	inner := width - ansi.StringWidth(mark) - 1

	title := board.Headline(row.PR.Title, row.Team)
	switch _, moved := d.moved[row.PR.Ref.Key()]; {
	case moved:
		title = l.chosen(plain, title)
	case chosen:
		title = l.strong(plain, title)
	default:
		title = l.as(plain, title)
	}
	tone := quiet
	if row.Overdue {
		tone = bad
	}
	age := right(l.as(tone, board.Age(d.now().Sub(row.Since))), ageWidth)

	var lines []string
	if narrow {
		lines = append([]string{title}, l.waits(row, inner)...)
		lines = append(lines, l.origin(row.PR, inner, age))
	} else {
		if progress := l.progress(row.PR.Progress(), true); progress != "" {
			age = progress + " " + age
		}
		lines = []string{spread(title, age, inner)}
		whose := l.whose(row.PR, inner/2)
		for i, line := range l.waits(row, inner-ansi.StringWidth(whose)-2) {
			if i == 0 {
				line = spread(line, whose, inner)
			}
			lines = append(lines, line)
		}
	}
	for i, line := range lines {
		lines[i] = fit(mark+fit(line, inner), width)
		if chosen {
			lines[i] = l.onRaised(lines[i])
		}
	}
	return lines
}

// waits says what a pull request waits for. It's never cut.
func (l look) waits(row board.Row, width int) []string {
	const late = "overdue"
	text := row.Sentence
	if row.Overdue {
		text += ", " + late
	}
	lines := wrap(text, width)
	for i, line := range lines {
		before, isLate := line, false
		if row.Overdue && i == len(lines)-1 {
			before, isLate = strings.CutSuffix(line, late)
		}
		lines[i] = l.as(groupTone(row.Group), before)
		if isLate {
			lines[i] += l.strong(bad, late)
		}
	}
	return lines
}

// whose names the author, if that isn't you, and the pull request. The author gives way when there's little room, and the
// repository after that.
func (l look) whose(pr pull.PR, room int) string {
	ref := l.as(quiet, pr.Ref.Short())
	if pr.MyRole() == pull.Reviewer {
		if both := l.as(others, pr.Author.Short()) + l.as(quiet, " · ") + ref; ansi.StringWidth(both) <= room {
			return both
		}
	}
	if ansi.StringWidth(ref) <= room {
		return ref
	}
	return l.as(quiet, fmt.Sprintf("#%d", pr.Ref.Number))
}

// origin is the last line of a card on a phone. The bar gives way first, because its numbers say the same.
func (l look) origin(pr pull.PR, width int, age string) string {
	end := age
	for _, bar := range []bool{true, false} {
		if progress := l.progress(pr.Progress(), bar); progress != "" {
			end = progress + " " + age
		}
		if room := width - ansi.StringWidth(end) - 1; ansi.StringWidth(l.whose(pr, width)) <= room {
			break
		}
	}
	return spread(l.whose(pr, width-ansi.StringWidth(end)-1), end, width)
}

func groupTone(group board.Group) role {
	switch group {
	case board.NeedsYou:
		return needs
	case board.WithClaude:
		return claude
	case board.Waiting:
	}
	return quiet
}

// progress shows how many review points are resolved. It's empty until somebody has reviewed.
func (l look) progress(p pull.Progress, bar bool) string {
	if !p.Started() {
		return ""
	}
	full := barWidth * p.Resolved / p.Points
	if p.Resolved > 0 {
		full = max(1, full)
	}
	tone := quiet
	if p.Resolved == p.Points {
		tone = good
	}
	numbers := l.as(tone, fmt.Sprintf("%d/%d", p.Resolved, p.Points))
	if !bar {
		return numbers
	}
	return l.as(good, strings.Repeat("━", full)) + l.as(faint, strings.Repeat("─", barWidth-full)) + right(numbers, 5)
}

// drawDone lists what was merged today. After a busy day that's a lot, so only the newest are there at first. It also
// returns which lines belong to the selected one, if it's here.
func (d *Dashboard) drawDone(out *sheet, narrow bool) (top, bottom int, chosen bool) {
	shown, more := d.done()
	if len(shown) == 0 {
		return 0, 0, false
	}
	l := d.look
	out.add("", l.section(out.width, "🎉", good, "Done today", len(shown)+more), "")
	for i, done := range shown {
		this := done.PR.Ref.Key() == d.selected
		if this {
			top, chosen = out.height(), true
			if i == 0 {
				top -= 2 // its title should be visible too
			}
		}
		lines := d.drawDoneRow(done, out.width, narrow, this)
		if narrow && i < len(shown)-1 {
			lines = append(lines, "") // a finger may miss a little
		}
		out.addFor(action{verb: pick, pr: done.PR.Ref.Key()}, lines...)
		if this {
			bottom = out.height()
		}
	}
	if len(shown)+more > doneAtFirst {
		before, label := "   "+l.strong(plain, d.keyOf(showMore, ""))+"  ", "Show fewer"
		if narrow {
			before = "  "
		}
		if more > 0 {
			label = fmt.Sprintf("Show %d more", more)
		}
		out.addFor(action{verb: showMore}, "", before+l.as(plain, label))
	}
	return top, bottom, chosen
}

// drawDoneRow draws one line, because it's calmer than what's still open. On a phone it takes two, for the finger.
func (d *Dashboard) drawDoneRow(done board.Done, width int, narrow, chosen bool) []string {
	l := d.look
	mark, title := "   ", l.as(quiet, board.Headline(done.PR.Title, done.Team))
	if narrow {
		mark = "  "
	}
	if chosen {
		mark, title = l.strong(plain, "▌")+mark[1:], l.strong(plain, board.Headline(done.PR.Title, done.Team))
	}
	inner := width - ansi.StringWidth(mark) - 1
	at := l.as(quiet, right(done.PR.MergedAt.In(d.options.Zone).Format("15:04"), ageWidth))
	lines := []string{spread(title, l.link(quiet, done.PR.Ref.Short(), done.PR.Ref.URL())+" "+at, inner)}
	if narrow {
		lines = []string{title, spread(l.whose(done.PR, inner-ageWidth-1), at, inner)}
	}
	for i, line := range lines {
		lines[i] = fit(mark+fit(line, inner), width)
		if chosen {
			lines[i] = l.onRaised(lines[i])
		}
	}
	return lines
}
