package week

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

// Entry is one pull request in a report.
type Entry struct {
	Ref   pull.Ref
	Title string
	Team  string
	// Note says what's to say about it.
	Note string
}

// Facts is everything that a report may contain. Whoever writes it, nothing else belongs there.
type Facts struct {
	Week     Week
	Shipped  []Entry
	Reviewed []Entry
	// Stuck and Next are about the moment when the facts were collected. For a week that's long over, they're empty.
	Stuck []Entry
	Next  []Entry
	// Numbers are the rows of the table, as sentences.
	Numbers []string
}

// Facts collects what happened in a week.
func (c Calendar) Facts(past Past, n Numbers) Facts {
	out := Facts{Week: n.Week}
	for _, story := range inOrder(past.Stories) {
		entry := Entry{Ref: story.Ref, Title: story.Title, Team: story.Team}
		if !story.Mine() {
			if entry.Note = c.reviewed(story, n.Week); entry.Note != "" {
				out.Reviewed = append(out.Reviewed, entry)
			}
			continue
		}
		if merged := story.MergedAt(); n.Week.Contains(merged, c.Zone) {
			entry.Note = fmt.Sprintf("Merged on %s, after %s", merged.In(c.Zone).Weekday(), c.Took(c.reviewable(story, merged)))
			if rounds := len(story.Turns()); rounds > 0 {
				entry.Note += " and " + plural(rounds, "round")
			}
			out.Shipped = append(out.Shipped, entry)
		}
	}
	for _, row := range c.Table(n) {
		if row.Value == unknown {
			continue
		}
		text := fmt.Sprintf("%s: %s: %s", row.Part, row.Label, row.Value)
		if row.Word != "" {
			text += " (" + row.Word + ")"
		}
		if row.Detail != "" {
			text += ". " + row.Detail
		}
		out.Numbers = append(out.Numbers, text)
	}
	return out
}

// reviewed says what you did on somebody else's pull request in a week. It's empty if that was nothing.
func (c Calendar) reviewed(story Story, w Week) string {
	n, verdict := 0, ""
	for _, look := range story.Looks(func(who pull.Person) bool { return who.Login == story.Me.Login }) {
		if !w.Contains(look.At, c.Zone) {
			continue
		}
		n++
		switch look.Verdict {
		case pull.Approved:
			verdict = " and approved"
		case pull.ChangesRequested:
			verdict = " and asked for changes"
		case pull.Commented, pull.Dismissed, pull.Pending:
		}
	}
	if n == 0 {
		return ""
	}
	return "You reviewed " + times(n) + verdict
}

// inOrder sorts by team, and then by what happened first.
func inOrder(stories []Story) []Story {
	out := slices.Clone(stories)
	slices.SortStableFunc(out, func(a, b Story) int { return a.last().Compare(b.last()) })
	return out
}

func (s Story) last() time.Time {
	if merged := s.MergedAt(); !merged.IsZero() {
		return merged
	}
	return s.Last()
}

// Title is the first line of a report.
func (f Facts) Title() string {
	return fmt.Sprintf("# Week %d, %s %d", f.Week.Number, f.Week.Days(), f.Week.Year)
}

// Text is the report as plain lists.
func (f Facts) Text() string {
	var b strings.Builder
	b.WriteString(f.Title() + "\n")
	section := func(heading, none string, entries []Entry) {
		b.WriteString("\n## " + heading + "\n\n")
		if len(entries) == 0 {
			b.WriteString(none + "\n")
		}
		b.WriteString(list(entries))
	}
	section("Shipped", "Nothing was merged.", f.Shipped)
	section("Reviewed", "No reviews.", f.Reviewed)
	if len(f.Stuck) > 0 {
		section("Stuck", "", f.Stuck)
	}
	if len(f.Next) > 0 {
		section("Next", "", f.Next)
	}
	b.WriteString("\n" + f.numbers())
	return b.String()
}

func (f Facts) numbers() string {
	return "## Numbers\n\n- " + strings.Join(f.Numbers, "\n- ") + "\n\nTimes count your working hours only.\n"
}

// list groups by team. With only one team, there's no need for headings.
func list(entries []Entry) string {
	var teams []string
	for _, entry := range entries {
		if !slices.Contains(teams, entry.Team) {
			teams = append(teams, entry.Team)
		}
	}
	slices.SortFunc(teams, func(a, b string) int {
		if a == "" || b == "" { // the rest comes last
			return len(b) - len(a)
		}
		return strings.Compare(a, b)
	})
	var b strings.Builder
	for i, team := range teams {
		if len(teams) > 1 {
			if i > 0 {
				b.WriteString("\n")
			}
			n := 0
			for _, entry := range entries {
				if entry.Team == team {
					n++
				}
			}
			fmt.Fprintf(&b, "### %s (%d)\n\n", teamName(team), n)
		}
		for _, entry := range entries {
			if entry.Team == team {
				fmt.Fprintf(&b, "- %s %s. %s.\n", entry.link(), harmless(entry.Title), entry.Note)
			}
		}
	}
	return b.String()
}

func (e Entry) link() string { return "[" + e.Ref.Short() + "](" + e.Ref.URL() + ")" }

// harmless makes sure that a title stays a title, whatever its author put into it.
func harmless(title string) string {
	return strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`).Replace(title)
}
