package board

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

// Group is one of the three parts of the list.
type Group string

// The groups, in the order of the list.
const (
	NeedsYou   Group = "needs-you"
	WithClaude Group = "with-claude"
	Waiting    Group = "waiting"
)

// Reason is why a pull request is where it is. Every one has exactly one.
type Reason string

// The reasons, in the order in which they count: the first that's true wins.
const (
	// Claude needs you.
	ForAnswer  Reason = "answer"
	ForGoAhead Reason = "go-ahead"
	ForHelp    Reason = "help"
	ForHalt    Reason = "halted"
	// Claude is on it.
	ForClaude Reason = "claude"
	// Your own pull request needs you.
	ForPoints   Reason = "points"
	ForLook     Reason = "look-again"
	ForChecks   Reason = "checks"
	ForConflict Reason = "conflict"
	ForMerge    Reason = "merge"
	// A teammate's pull request needs you.
	ForReview Reason = "review"
	ForReset  Reason = "reset"
	ForNews   Reason = "news"
	// Somebody or something else has to move.
	ForOthers Reason = "others"
	ForDraft  Reason = "draft"
)

// Group says where a pull request with this reason belongs.
func (r Reason) Group() Group {
	switch r {
	case ForClaude:
		return WithClaude
	case ForOthers, ForDraft:
		return Waiting
	case ForAnswer, ForGoAhead, ForHelp, ForHalt, ForPoints, ForLook, ForChecks, ForConflict, ForMerge, ForReview, ForReset, ForNews:
	}
	return NeedsYou
}

// Item is a pull request with what can't be seen on it.
type Item struct {
	PR pull.PR
	// Requested says that your review is requested, from you or from a group that you belong to.
	Requested bool
	// Conflict is when the conflict was noticed. GitHub doesn't tell.
	Conflict time.Time
	// Update says that a bot opened it to update packages. Nobody else will merge it.
	Update bool
}

// wait is what a pull request waits for.
type wait struct {
	reason   Reason
	sentence string
	since    time.Time
}

func (i Item) wait(work Work, now time.Time) wait {
	if len(work.Questions) > 0 {
		first, more := work.Questions[0], ""
		if n := len(work.Questions) - 1; n > 0 {
			more = fmt.Sprintf(" (and %d more)", n)
		}
		return wait{ForAnswer, "Claude asks: " + first.Text + more, first.Asked}
	}
	without := i.withoutClaude(now)
	switch work.Doing {
	case Holding:
		what := work.Prepared
		if what == "" {
			what = "merge"
			if i.PR.MyRole() == pull.Reviewer {
				what = "approve"
			}
		}
		return wait{ForGoAhead, "Ready to " + what, work.Since}
	case Asking:
		return wait{ForHelp, work.Needs, work.Since}
	case Halted:
		return wait{ForHalt, "Claude stopped", work.Since}
	case Starting:
		return wait{ForClaude, "Claude is starting", work.Since}
	case Working:
		return wait{ForClaude, i.working(without), work.Since}
	case Watching:
		return wait{ForClaude, "Watching · " + without.sentence, work.Since}
	case Ended:
	}
	return without
}

// working says what Claude does, going by what it would otherwise wait for.
func (i Item) working(without wait) string {
	if i.PR.MyRole() == pull.Reviewer {
		if _, reviewed := i.PR.MyLastReview(); reviewed {
			return fmt.Sprintf("Reviewing the fixes, round %d", i.PR.Progress().Round+1)
		}
		return "Reviewing"
	}
	switch { //nolint:staticcheck // QF1002: a switch over the reason would have to list them all
	case without.reason == ForPoints:
		return "Working on " + count(len(i.PR.Unanswered()), "point")
	case without.reason == ForChecks:
		return "Working on the failed checks"
	case without.reason == ForConflict:
		return "Resolving the conflict with " + i.PR.Base
	}
	return "Working"
}

func (i Item) withoutClaude(now time.Time) wait {
	if i.PR.MyRole() == pull.Author {
		return i.mine(now)
	}
	return i.theirs()
}

// mine is about your own pull request.
func (i Item) mine(now time.Time) wait {
	p := i.PR
	if points := p.Unanswered(); len(points) > 0 {
		return wait{ForPoints, count(len(points), "point") + " to answer", slices.MinFunc(points, time.Time.Compare)}
	}
	again, asked := i.objectors()
	if len(asked) > 0 {
		return wait{ForLook, "Ask " + names(asked) + " for another look", p.LastByAuthor()}
	}
	if p.Draft {
		return wait{ForDraft, "Draft", p.Opened}
	}
	if failed := p.RequiredFailures(); len(failed) > 0 {
		text := failed[0]
		if len(failed) > 1 {
			text += fmt.Sprintf(" and %d more", len(failed)-1)
		}
		return wait{ForChecks, "CI failed: " + text, p.PushedAt}
	}
	if p.Mergeable == pull.Conflicting {
		return wait{ForConflict, "Conflicts with " + p.Base, cmp.Or(i.Conflict, p.PushedAt)}
	}
	agreed := p.PushedAt
	for _, approval := range p.Approvals() {
		agreed = later(agreed, approval.At)
	}
	switch p.Readiness(now) {
	case pull.Ready:
		return wait{ForMerge, "Ready to merge", agreed}
	case pull.OnlyBehind:
		return wait{ForMerge, "Approved, and only behind " + p.Base, agreed}
	case pull.StillBlocked:
		if p.Decision == pull.DecisionReviewRequired { // that's for others to lift
			break
		}
		return wait{ForMerge, "Approved and green, but GitHub blocks the merge", agreed}
	case pull.NotReady:
	}
	return i.reviewers(again, agreed)
}

// objectors are the people whose change request stands: those who were asked to look again, and those who weren't.
func (i Item) objectors() (again, unasked []pull.Person) {
	for _, objection := range i.PR.Objections() {
		if slices.ContainsFunc(i.PR.Requested, same(objection.Author)) {
			again = append(again, objection.Author)
		} else {
			unasked = append(unasked, objection.Author)
		}
	}
	return again, unasked
}

// reviewers says for whom your pull request waits when there's nothing left for you to do.
func (i Item) reviewers(again []pull.Person, agreed time.Time) wait {
	p := i.PR
	others := func(since time.Time, format string, args ...any) wait {
		return wait{ForOthers, fmt.Sprintf(format, args...), since}
	}
	if len(again) > 0 {
		return others(p.RequestedAt(same(again...)), "Waiting for %s to look again", names(again))
	}
	if open := p.OpenThreads(); len(open) > 0 {
		var openers []pull.Person
		for _, thread := range open {
			if who := thread.Opener(); who.Login != p.Me.Login && !slices.ContainsFunc(openers, same(who)) {
				openers = append(openers, who)
			}
		}
		if len(openers) > 0 {
			return others(p.LastByAuthor(), "Waiting for %s to answer", names(openers))
		}
		return others(p.LastByAuthor(), "%s of your own still open", count(len(open), "thread"))
	}
	switch {
	case len(p.Approvals()) > 0 && p.Decision != pull.DecisionReviewRequired:
		if len(p.ChecksWith(pull.Running)) > 0 {
			return others(p.PushedAt, "Approved, waiting for CI")
		}
		return others(agreed, "Approved, waiting for GitHub")
	case len(p.Requested) > 0:
		return others(p.RequestedAt(same(p.Requested...)), "Waiting for a review from %s", names(p.Requested))
	case len(p.Approvals()) > 0:
		return others(agreed, "Waiting for another approval")
	}
	return others(p.Opened, "Nobody is asked for a review yet")
}

// theirs is about a teammate's pull request.
func (i Item) theirs() wait {
	p, author := i.PR, i.PR.Author.Short()
	if p.Draft {
		return wait{ForDraft, "Draft", p.Opened}
	}
	last, reviewed := p.MyLastReview()
	if i.Requested {
		// A group has another name than you, so every request that's still open counts.
		at, what := p.RequestedAt(same(append(p.Requested, p.Me)...)), "a review"
		if reviewed {
			what = "another look"
		}
		return wait{ForReview, author + " asks for " + what, at}
	}
	if !reviewed {
		return wait{ForOthers, "Waiting for " + author, p.Opened}
	}
	if last.Verdict == pull.Dismissed {
		return wait{ForReset, "Your approval was reset", later(last.At, p.PushedAt)}
	}

	approved := slices.ContainsFunc(p.Approvals(), func(r pull.Review) bool { return r.Author.Login == p.Me.Login })
	if news := p.NewsSince(last.At, !approved); !news.Since.IsZero() {
		var parts []string
		if news.Commits > 0 {
			parts = append(parts, count(news.Commits, "commit"))
		}
		if news.Replies == 1 {
			parts = append(parts, "1 reply")
		} else if news.Replies > 1 {
			parts = append(parts, fmt.Sprintf("%d replies", news.Replies))
		}
		what := " to check"
		if approved {
			what = " since your approval"
		}
		return wait{ForNews, strings.Join(parts, " and ") + what, news.Since}
	}
	switch {
	case approved && i.Update:
		return i.approvedUpdate(last.At)
	case approved:
		return wait{ForOthers, "Approved by you, waiting for " + author + " to merge", last.At}
	case slices.ContainsFunc(p.Objections(), func(r pull.Review) bool { return r.Author.Login == p.Me.Login }):
		return wait{ForOthers, "Waiting for " + author + " to fix your points", last.At}
	}
	return wait{ForOthers, "Waiting for " + author + " to answer", last.At}
}

// approvedUpdate waits for you to merge, because the bot that opened the update won't.
func (i Item) approvedUpdate(approved time.Time) wait {
	p := i.PR
	agreed := later(approved, p.PushedAt)
	if p.AutoMerge {
		return wait{ForOthers, "Approved by you, GitHub merges it when it's ready", agreed}
	}
	blockers := p.Blockers()
	switch {
	case len(blockers) == 0:
		return wait{ForMerge, "Ready to merge", agreed}
	case p.Status == pull.StatusBehind && len(blockers) == 1:
		return wait{ForMerge, "Approved, and only behind " + p.Base, agreed}
	}
	return wait{ForOthers, "Approved by you, but " + blockers[0], agreed}
}

func same(people ...pull.Person) func(pull.Person) bool {
	return func(who pull.Person) bool {
		return slices.ContainsFunc(people, func(p pull.Person) bool { return p.Login == who.Login })
	}
}

// names lists people the way one says it: Mina, Jonas and Aiko. From four on, it counts: Mina, Jonas and 2 others.
func names(people []pull.Person) string {
	short := make([]string, len(people))
	for i, who := range people {
		short[i] = who.Short()
	}
	if len(short) > 3 {
		short = append(short[:2], fmt.Sprintf("%d others", len(short)-2))
	}
	return And(short)
}

// And lists things the way one says it: WEB, API and KIT.
func And(things []string) string {
	last := len(things) - 1
	if last < 1 {
		return strings.Join(things, "")
	}
	return strings.Join(things[:last], ", ") + " and " + things[last]
}

func count(n int, what string) string {
	if n == 1 {
		return "1 " + what
	}
	return fmt.Sprintf("%d %ss", n, what)
}

func later(a, b time.Time) time.Time {
	if b.After(a) {
		return b
	}
	return a
}
