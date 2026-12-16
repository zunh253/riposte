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

const barWidth = 6

// drawList draws all groups. It also returns which lines belong to the selected row.
func (d *Dashboard) drawList(width int, narrow bool) (out *sheet, top, bottom int) {
	out = newSheet(width)
	l := d.look
	rows := d.visible()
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
	}{{board.NeedsYou, "🔔", "NEEDS YOU", needs}, {board.WithClaude, "🤖", "WITH CLAUDE", claude}, {board.Waiting, "⏳", "WAITING", quiet}} {
		var members []board.Row
		for _, row := range rows {
			if row.Group == part.group {
				members = append(members, row)
			}
		}
		if len(members) == 0 {
			continue
		}
		out.add("", " "+l.symbol(part.emoji)+l.strong(part.tone, fmt.Sprintf("%s  %d", part.title, len(members))), "")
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
	d.drawDone(out)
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

func (d *Dashboard) drawRow(row board.Row, width int, narrow, chosen bool) []string {
	l := d.look
	mark := "  "
	if chosen {
		mark = l.strong(plain, "▌") + " "
	}
	if !narrow {
		mark += " "
	}
	inner := width - ansi.StringWidth(mark) - 1

	name, title := row.PR.Ref.Short(), board.Headline(row.PR.Title, row.Team)
	if chosen {
		name, title = l.strong(plain, name), l.strong(plain, title)
	} else {
		name, title = l.as(plain, name), l.as(plain, title)
	}
	if _, fresh := d.moved[row.PR.Ref.Key()]; fresh {
		title = l.chosen(plain, ansi.Strip(title))
	}
	who := l.as(yours, "you")
	if row.PR.MyRole() == pull.Reviewer {
		who = l.as(others, row.PR.Author.Short())
	}

	progress := l.progress(row.PR.Progress())
	var lines []string
	if narrow {
		lines = []string{mark + spread(name+"  "+who, progress, inner), mark + fit(title, inner)}
	} else {
		lines = []string{mark + spread(name+"  "+title, fit(" "+right(who, min(10, ansi.StringWidth(who))), min(11, ansi.StringWidth(who)+1))+"  "+progress, inner)}
	}

	age, tone := board.Age(d.now().Sub(row.Since)), quiet
	if row.Overdue {
		age, tone = "overdue, "+age, bad
	}
	parts := wrap(row.Sentence, max(10, inner-ansi.StringWidth(age)-2))
	for i, part := range parts {
		text := l.as(groupTone(row.Group), part)
		if i == len(parts)-1 {
			text = spread(text, l.as(tone, age), inner)
		}
		lines = append(lines, mark+text)
	}
	return lines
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

// progress shows how many review points are resolved, as a bar and as numbers.
func (l look) progress(p pull.Progress) string {
	if !p.Started() {
		return l.as(faint, strings.Repeat("─", barWidth)) + l.as(quiet, "   –  ")
	}
	full := barWidth * p.Resolved / p.Points
	if p.Resolved > 0 {
		full = max(1, full)
	}
	tone := quiet
	if p.Resolved == p.Points {
		tone = good
	}
	return l.as(good, strings.Repeat("━", full)) + l.as(faint, strings.Repeat("─", barWidth-full)) + l.as(tone, fit(right(fmt.Sprintf("%d/%d", p.Resolved, p.Points), 5), 6))
}

// drawDone lists what was merged today, one line each.
func (d *Dashboard) drawDone(out *sheet) {
	list := d.list
	if d.team != "" {
		list = list.Of(d.team)
	}
	if len(list.Done) == 0 || d.query.value() != "" {
		return
	}
	l := d.look
	out.add("", " "+l.symbol("🎉")+l.strong(good, fmt.Sprintf("DONE TODAY  %d", len(list.Done))), "")
	for _, done := range list.Done {
		at := done.PR.MergedAt.In(d.options.Zone).Format("15:04")
		out.add(spread("   "+l.as(quiet, done.PR.Ref.Short()+"  "+board.Headline(done.PR.Title, done.Team)), l.as(quiet, "merged "+at), out.width-1))
	}
}
