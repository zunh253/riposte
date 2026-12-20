package cli

import (
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

const clock = "Mon 02 Jan 15:04"

// page collects lines of text.
type page struct {
	strings.Builder
	zone *time.Location
}

func (p *page) line(format string, args ...any) {
	fmt.Fprintf(p, format+"\n", args...)
}

func (p *page) at(moment time.Time) string { return moment.In(p.zone).Format(clock) }

func (p *page) indented(text string) {
	for line := range strings.Lines(strings.TrimSpace(text)) {
		p.line("%s", strings.TrimRight("    "+line, " \t\n"))
	}
}

// stateText is the answer of `state` and `watch`. Claude reads it, so it's complete and names every ID that's needed to
// answer.
func stateText(look pull.Look, zone *time.Location) string {
	p := &page{zone: zone}
	summary(p, look.PR, look.Role)
	if !look.All {
		p.line("")
		if len(look.News) == 0 {
			p.line("New since the last look: nothing")
		} else {
			p.line("New since the last look: %d", len(look.News))
		}
		for _, signal := range look.News {
			p.line("  - %s", signal.Text)
		}
	}
	remarks(p, look)
	threads(p, look)
	return p.String()
}

func summary(p *page, pr pull.PR, role pull.Role) {
	p.line("%s", pr.Title)
	p.line("%s", pr.Ref.URL())

	draft, base := "", ""
	if pr.Draft {
		draft = " (draft)"
	}
	if pr.Base != pr.DefaultBranch {
		base = " (NOT the default branch)"
	}
	p.line("%s%s by %s · %s → %s%s · head %s, committed %s", pr.State, draft, pr.Author, pr.HeadBranch, pr.Base, base, pr.Head, p.at(pr.PushedAt))

	switch blockers := pr.Blockers(); {
	case pr.State == pull.Merged:
		p.line("Merged %s by %s", p.at(pr.MergedAt), pr.MergedBy)
	case pr.State == pull.Closed:
	case len(blockers) > 0 && role == pull.Lander && len(pr.BlockersOnceApproved()) == 0:
		p.line("Merge: READY once approved, allowed methods: %s", strings.Join(pr.Methods, ", "))
	case len(blockers) > 0:
		p.line("Merge: blocked by: %s", strings.Join(blockers, " · "))
	default:
		p.line("Merge: READY, allowed methods: %s", strings.Join(pr.Methods, ", "))
	}
	for _, r := range pr.Opinions {
		p.line("Review: %s %s, %s, at %s", r.Author, r.Verdict, p.at(r.At), shortCommit(r.Commit))
	}
	if len(pr.Requested) > 0 {
		names := make([]string, len(pr.Requested))
		for i, person := range pr.Requested {
			names[i] = person.String()
		}
		p.line("Requested: %s", strings.Join(names, ", "))
	}
	if progress := pr.Progress(); progress.Started() {
		p.line("Points: %d of %d resolved, round %d", progress.Resolved, progress.Points, progress.Round)
	}
	failed := pr.ChecksWith(pull.Failed)
	p.line("Checks: %d ok, %d failed, %d running", len(pr.ChecksWith(pull.Passed)), len(failed), len(pr.ChecksWith(pull.Running)))
	for _, c := range failed {
		required := ""
		if c.Required {
			required = " (required)"
		}
		p.line("  FAILED%s: %s %s", required, c.Name, c.URL)
	}
}

func remarks(p *page, look pull.Look) {
	p.line("")
	p.line("== Reviews and top-level comments%s", unless(look.All, " (new ones)"))
	for _, r := range look.Remarks {
		kind := "comment"
		if r.Verdict != "" {
			kind = "review " + string(r.Verdict)
		}
		p.line("")
		p.line("[%s] %s, %s %s", kind, r.Author, p.at(r.At), r.URL)
		p.indented(r.Body)
	}
}

func threads(p *page, look pull.Look) {
	p.line("")
	p.line("== Threads: unresolved%s", unless(look.All, ", or with something new"))
	for _, t := range look.Threads {
		notes := ""
		if t.Outdated {
			notes += " (outdated)"
		}
		if t.Resolved {
			notes += " (resolved by " + t.ResolvedBy.Login + ")"
		}
		p.line("")
		p.line("[thread %s · first comment %d] %s:%d%s", t.ID, t.Comments[0].ID, t.Path, t.Line, notes)
		for _, c := range t.Comments {
			p.line("  %s, %s:", c.Author, p.at(c.At))
			p.indented(c.Body)
		}
	}
	if read := len(look.PR.Threads); look.PR.ThreadCount > read {
		p.line("")
		p.line("Only the last %d of %d threads are shown.", read, look.PR.ThreadCount)
	}
}

func historyText(timeline pull.Timeline, lines []pull.Line, zone *time.Location, now time.Time) string {
	p := &page{zone: zone}
	p.line("%s", timeline.Title)
	p.line("%s", timeline.Ref.URL())
	p.line("You are %s. Times are local (%s).", timeline.Me.Login, now.In(zone).Format("MST"))
	p.line("")
	for _, line := range lines {
		p.line("%s  %s %s", p.at(line.At), line.Who, line.Text)
	}
	return p.String()
}

func unless(condition bool, text string) string {
	if condition {
		return ""
	}
	return text
}

func shortCommit(commit string) string {
	if commit == "" {
		return "?"
	}
	return commit[:min(7, len(commit))]
}
