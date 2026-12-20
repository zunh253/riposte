package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
)

// drawDetails draws the selected pull request. The buttons stay at the bottom, whatever else there is.
func (d *Dashboard) drawDetails(width, height int) *sheet {
	row, ok := d.current()
	if !ok {
		return newSheet(width).part(0, height)
	}
	side := 2
	if d.width < stacked {
		side = 1
	}
	inner := width - 2*side
	s := boxes
	switch {
	case d.width < stacked:
		s = pads
	case height < 24:
		s = slim
	}
	below := d.look.buttons(inner, s, d.buttonsFor(row, s))
	if height-below.height() < 7 {
		below = d.look.buttons(inner, slim, d.buttonsFor(row, slim))
	}
	content := newSheet(inner)
	d.describe(content, row)

	out := newSheet(inner)
	room := max(3, height-below.height()-1)
	out.below(d.details.show(content, room, 0, 0, action{verb: scrollDetails}, d.look))
	out.add("")
	out.below(below)
	return shifted(out.part(0, height), side, width)
}

func (d *Dashboard) buttonsFor(row board.Row, s shape) []button {
	var out []button
	asks := len(d.claude.questions(row.PR.Ref)) > 0
	for _, o := range d.offers(row) {
		if o.verb == mainStep && asks && s == pads {
			continue // the answers themselves are there to press
		}
		out = append(out, button{key: d.keyOf(o.verb, o.label), label: o.label, tone: o.tone, does: action{verb: o.verb, pr: row.PR.Ref.Key()}})
	}
	return out
}

func (d *Dashboard) describe(out *sheet, row board.Row) {
	l, pr := d.look, row.PR
	out.add("")
	for _, line := range wrap(pr.Title, out.width) {
		out.add(l.strong(plain, line))
	}
	whose := l.as(yours, "yours")
	if pr.MyRole() == pull.Reviewer {
		whose = l.as(others, pr.Author.Short())
	}
	dot := l.as(quiet, " · ")
	facts := []string{whose, l.link(quiet, pr.Ref.Short(), pr.Ref.URL()), l.as(quiet, "opened\u00a0"+d.day(pr.Opened))}
	if round := pr.Progress().Round; round > 0 {
		facts = append(facts, l.as(quiet, fmt.Sprintf("round\u00a0%d", round)))
	}
	out.add(append(wrap(strings.Join(facts, dot), out.width), "")...)

	busy, underway := d.errands[pr.Ref.Key()]
	if underway {
		out.add(l.symbol("⏳")+l.as(claude, busy.text), "")
	}
	for _, q := range d.claude.questions(pr.Ref) {
		if underway {
			break
		}
		d.questionText(out, q)
		out.add("")
		for _, b := range answers(q) {
			if d.width < stacked {
				out.below(l.buttons(out.width, pads, []button{b}))
				continue
			}
			if !d.answersHere() {
				b.key = "›" // its own key belongs to a team here
			}
			out.below(l.option(out.width, b))
		}
		out.add("")
	}

	const label = 9
	previous := ""
	for _, fact := range d.standing(row) {
		about := fact.about
		if about == previous {
			about = ""
		}
		previous = fact.about
		for i, line := range wrap(fact.text, out.width-label-2) {
			before := strings.Repeat(" ", label+2)
			if i == 0 {
				before = fact.mark.draw(l) + " " + l.as(quiet, fit(about, label))
			}
			out.add(before + l.as(fact.tone, line))
		}
	}

	if !underway { // or that's on top already
		d.nowText(out, row)
	}

	out.add("", strings.TrimPrefix(l.section(out.width+2, "", quiet, "History", -1), " "), "")
	d.drawHistory(out, pr)
}

// standing is what's in order on a pull request, and what isn't.
func (d *Dashboard) standing(row board.Row) []standing {
	var out []standing
	add := func(mark mark, about string, tone role, format string, args ...any) {
		out = append(out, standing{mark, about, tone, fmt.Sprintf(format, args...)})
	}
	pr := row.PR
	who := func(reviews []pull.Review) string {
		var all []string
		for _, review := range reviews {
			name := review.Author.Short()
			if review.Author.Login == pr.Me.Login {
				name = "you"
			}
			all = append(all, name)
		}
		return strings.Join(all, ", ")
	}

	if merged(row) {
		by := ""
		switch pr.MergedBy.Login {
		case "":
		case pr.Me.Login:
			by = " by you"
		default:
			by = " by " + pr.MergedBy.Short()
		}
		add(fine, "Merged", plain, "at %s%s, after %s", pr.MergedAt.In(d.options.Zone).Format("15:04"), by, board.Finished(pr, row.Team).Effort())
	}
	if pr.Draft {
		add(undecided, "State", plain, "Draft")
	}
	if approvals := pr.Approvals(); len(approvals) > 0 {
		add(fine, "Review", plain, "Approved by %s", who(approvals))
	}
	if objections := pr.Objections(); len(objections) > 0 {
		add(wrong, "Review", plain, "Changes requested by %s", who(objections))
	}
	if len(pr.Approvals())+len(pr.Objections()) == 0 {
		text := "No decision yet"
		if merged(row) {
			text = "No approval"
		}
		add(undecided, "Review", quiet, "%s", text)
	}

	failed, running, passed := pr.ChecksWith(pull.Failed), pr.ChecksWith(pull.Running), pr.ChecksWith(pull.Passed)
	switch required := pr.RequiredFailures(); {
	case len(required) > 0:
		add(wrong, "Checks", bad, "Failed: %s", strings.Join(required, ", "))
	case len(running) > 0 && !merged(row): // nobody looks at them any more after the merge
		add(undecided, "Checks", quiet, "%d still running", len(running))
	case len(passed) > 0:
		add(fine, "Checks", plain, "%d passed", len(passed))
	}
	if optional := len(failed) - len(pr.RequiredFailures()); optional > 0 {
		add(undecided, "Checks", quiet, "%d failed that nothing depends on", optional)
	}

	if progress := pr.Progress(); progress.Started() {
		mark := undecided
		if progress.Resolved == progress.Points {
			mark = fine
		}
		add(mark, "Points", plain, "%d of %d resolved", progress.Resolved, progress.Points)
	}
	if pr.Mergeable == pull.Conflicting && !merged(row) {
		add(wrong, "Merge", bad, "Conflicts with %s", pr.Base)
	}
	return out
}

// standing is one line of what's in order: a mark, what it's about, and how it stands.
type standing struct {
	mark  mark
	about string
	tone  role
	text  string
}

// mark says at a glance whether something is in order.
type mark int

const (
	undecided mark = iota
	fine
	wrong
)

func (m mark) draw(l look) string {
	switch m {
	case fine:
		return l.strong(good, "✓")
	case wrong:
		return l.strong(bad, "✗")
	case undecided:
	}
	return l.as(quiet, "○")
}

func (d *Dashboard) questionText(out *sheet, q question.Question) {
	l := d.look
	out.add(l.symbol("🙋")+l.strong(needs, "Claude asks")+l.as(quiet, "  "+board.Age(d.now().Sub(q.Asked))), "")
	for _, line := range wrap(q.Text, out.width) {
		out.add(l.strong(plain, line))
	}
	if q.Context != "" {
		for _, line := range wrap(q.Context, out.width) {
			out.add(l.as(plain, line))
		}
	}
}

// nowText says what Claude waits for, or what it does.
func (d *Dashboard) nowText(out *sheet, row board.Row) {
	if h, holding := d.claude.hold(row.PR.Ref); holding && !merged(row) {
		out.add("")
		d.holdText(out, h, row.PR)
	} else if work, doing := d.doingNow(row); doing {
		out.add("", d.look.symbol("🤖")+d.look.as(claude, work))
	}
}

func (d *Dashboard) holdText(out *sheet, h hold.Hold, pr pull.PR) {
	l := d.look
	what := "Ready to merge " + h.Head[:min(7, len(h.Head))] + " into " + pr.Base
	switch h.Kind {
	case hold.Approve:
		what = "Ready to approve " + h.Head[:min(7, len(h.Head))] + " with this text"
	case hold.ApproveToMerge:
		what = "Ready to approve and merge " + h.Head[:min(7, len(h.Head))]
	case hold.Merge:
	}
	out.add(l.symbol("🤖") + l.strong(needs, what))
	for _, line := range wrap(h.Text, out.width-3) {
		out.add("   " + l.as(plain, line))
	}
}

// doingNow says what Claude does besides a question or a hold.
func (d *Dashboard) doingNow(row board.Row) (string, bool) {
	s, running := d.claude.session(row.PR.Ref)
	if !running {
		return "", false
	}
	age := board.Age(d.now().Sub(s.Since))
	switch s.Doing {
	case board.Starting:
		return "Claude is starting", true
	case board.Working:
		return "Claude is working, " + age, true
	case board.Watching:
		return "Claude is waiting for news, " + age, true
	case board.Asking:
		return s.Asks() + ", " + age, true
	case board.Halted:
		return "Claude stopped, " + age, true
	case board.Holding, board.Ended:
	}
	return "", false
}

func emojiOf(mark board.Mark) string {
	switch mark {
	case board.Began:
		return "🌱"
	case board.Asked:
		return "🔔"
	case board.Changed:
		return "🔧"
	case board.Talked:
		return "💬"
	case board.Looked:
		return "👀"
	case board.Agreed:
		return "✅"
	case board.Objected:
		return "❌"
	case board.Merged:
		return "🚀"
	case board.Claude:
	}
	return "🤖"
}

// drawHistory shows the newest on top, because that's what you want to know.
func (d *Dashboard) drawHistory(out *sheet, pr pull.PR) {
	moments := board.Story(pr)
	for _, line := range d.past[pr.Ref.Key()] {
		moments = append(moments, board.Moment{At: line.At, Mark: board.Claude, Text: line.Who + " " + line.Text})
	}
	slices.SortStableFunc(moments, func(a, b board.Moment) int { return b.At.Compare(a.At) })
	l, previous := d.look, ""
	for _, moment := range moments {
		day := d.day(moment.At)
		shown := day
		if day == previous {
			shown = ""
		}
		previous = day
		before := l.as(quiet, fit(shown, 7)+moment.At.In(d.options.Zone).Format("15:04")+"  ")
		for i, line := range wrap(moment.Text, out.width-17) {
			if i > 0 {
				before = strings.Repeat(" ", 14+len(l.symbol("  ")))
				out.add(before + l.as(plain, line))
				continue
			}
			out.add(before + l.symbol(emojiOf(moment.Mark)) + l.as(plain, line))
		}
	}
}

// day names a day the short way: today, Mon, or 2 Dec when it's longer ago.
func (d *Dashboard) day(at time.Time) string {
	at, now := at.In(d.options.Zone), d.now().In(d.options.Zone)
	switch {
	case at.Format(time.DateOnly) == now.Format(time.DateOnly):
		return "today"
	case now.Sub(at) < 6*24*time.Hour:
		return at.Format("Mon")
	}
	return at.Format("2 Jan")
}
