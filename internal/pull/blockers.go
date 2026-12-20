package pull

import (
	"fmt"
	"strings"
)

// Blockers lists everything that keeps an open pull request from being merged, in plain words. Empty means ready.
func (p PR) Blockers() []string { return p.blockers(true) }

// BlockersOnceApproved leaves out the missing approval, which whoever lands an update gives on the way to the merge.
func (p PR) BlockersOnceApproved() []string { return p.blockers(false) }

func (p PR) blockers(approval bool) []string {
	var out []string
	add := func(format string, args ...any) { out = append(out, fmt.Sprintf(format, args...)) }

	if p.Draft {
		add("it is a draft")
	}
	if p.Mergeable == Conflicting {
		add("conflicts with %s", p.Base)
	}
	if objections := p.Objections(); len(objections) > 0 {
		add("changes requested by %s", join(objections, func(r Review) string { return r.Author.String() }))
	}
	switch {
	case !approval:
	case len(p.Approvals()) == 0:
		add("no approval yet")
	case p.Decision == DecisionReviewRequired:
		add("approved, but the rules still want another approval (code owner, or someone other than the last pusher)")
	}
	if open := len(p.OpenThreads()); open > 0 {
		add("%d unresolved thread(s)", open)
	}
	if failed := required(p.ChecksWith(Failed)); len(failed) > 0 {
		add("required CI failed: %s", checkNames(failed))
	}
	if running := required(p.ChecksWith(Running)); len(running) > 0 {
		add("required CI running: %s", checkNames(running))
	}
	if p.Status == StatusBehind {
		add("behind %s", p.Base)
	}
	// Without an approval GitHub says that it blocks, and that's the one reason that doesn't count here.
	waitsForReview := !approval && p.Status == StatusBlocked && p.Decision == DecisionReviewRequired
	if len(out) == 0 && !p.Status.Allows() && !waitsForReview {
		add("GitHub says %s (a required check that never started?)", p.Status)
	}
	return out
}

func required(checks []Check) []Check {
	return filter(checks, func(c Check) bool { return c.Required })
}

func checkNames(checks []Check) string {
	return join(checks, func(c Check) string { return c.Name })
}

func join[T any](items []T, text func(T) string) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = text(item)
	}
	return strings.Join(parts, ", ")
}

// RequiredFailures names the failed checks without which nothing can be merged.
func (p PR) RequiredFailures() []string {
	var names []string
	for _, check := range required(p.ChecksWith(Failed)) {
		names = append(names, check.Name)
	}
	return names
}
