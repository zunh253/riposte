package pull

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	// stuckAfter is how long checks may run before that's news.
	stuckAfter = 90 * time.Minute
	// blockedGrace gives GitHub time to start its checks before a blocked merge counts as a problem.
	blockedGrace = 15 * time.Minute
)

// Signal is one fact worth waking up for. It's news when its key wasn't there at the last look.
type Signal struct {
	// Key stays the same for as long as the fact does. It's stored, so changing its form makes old facts news again.
	Key  string
	Text string
	// Burst marks facts that rarely come alone, such as the comments of one review.
	Burst bool
}

// Seen holds the keys that were already reported.
type Seen map[string]bool

// SeenFrom marks all these signals as reported.
func SeenFrom(signals []Signal) Seen {
	seen := make(Seen, len(signals))
	for _, signal := range signals {
		seen[signal.Key] = true
	}
	return seen
}

// Unseen returns the signals that weren't reported yet.
func (s Seen) Unseen(signals []Signal) []Signal {
	return filter(signals, func(signal Signal) bool { return !s[signal.Key] })
}

// Signals returns everything worth waking up for in this role. A reviewer hears about finished checks only with checks.
func (p PR) Signals(role Role, now time.Time, checks bool) []Signal {
	if p.State != Open {
		text := "The PR was " + strings.ToLower(string(p.State))
		if p.MergedBy.Login != "" {
			text += " by " + p.MergedBy.String()
		}
		return []Signal{{Key: "state:" + string(p.State), Text: text}}
	}
	out := p.conversation(role)
	switch role {
	case Reviewer:
		return append(out, p.reviewerSignals(checks)...)
	case Lander:
		return append(append(out, p.reviewerSignals(false)...), p.landerSignals(now)...)
	case Author:
	}
	return append(out, p.authorSignals(now)...)
}

// conversation is what others wrote or resolved.
func (p PR) conversation(role Role) []Signal {
	var out []Signal
	burst := func(key, format string, args ...any) {
		out = append(out, Signal{Key: key, Text: fmt.Sprintf(format, args...), Burst: true})
	}
	// A reviewer follows the author and their own threads. What others discuss among themselves isn't theirs to answer.
	// Whoever merges has to hear everybody, like an author.
	concerns := func(by Person) bool {
		return by.Login != p.Me.Login && (role != Reviewer || by.Login == p.Author.Login)
	}

	for _, thread := range p.Threads {
		mine := thread.Opener().Login == p.Me.Login
		for _, comment := range thread.Comments {
			if concerns(comment.Author) || (mine && comment.Author.Login != p.Me.Login) {
				burst(commentKey(comment.ID), "%s commented on %s", comment.Author, thread.Path)
			}
		}
		if role == Author && !thread.Resolved {
			burst("open:"+thread.ID, "Open thread on %s", thread.Path)
		}
		if role != Author && mine && thread.Resolved && thread.ResolvedBy.Login != p.Me.Login {
			burst("resolved:"+thread.ID, "%s resolved your thread on %s", thread.ResolvedBy.Login, thread.Path)
		}
	}
	for _, review := range p.Reviews {
		// A comment without a text only wraps the comments in threads, which are counted above.
		wrapper := review.Verdict == Commented && strings.TrimSpace(review.Body) == ""
		if concerns(review.Author) && review.Verdict != Pending && !wrapper {
			burst(reviewKey(review), "%s: review %s", review.Author, review.Verdict)
		}
	}
	for _, comment := range p.Comments {
		// Top-level comments by bots are link-backs, coverage tables and pipeline echoes. The bot that opened an update
		// is the exception for whoever lands it: it says there when it can't update the lockfile.
		byTheBot := role == Lander && comment.Author.Login == p.Author.Login
		if concerns(comment.Author) && (!comment.Author.Bot || byTheBot) {
			burst(topLevelKey(comment.ID), "%s commented on the PR", comment.Author)
		}
	}
	return out
}

func (p PR) reviewerSignals(checks bool) []Signal {
	head := p.ShortHead()
	out := []Signal{{Key: "head:" + head, Text: "The head is now " + head, Burst: true}}
	if slices.ContainsFunc(p.Requested, func(who Person) bool { return who.Login == p.Me.Login }) {
		out = append(out, Signal{Key: "requested", Text: "Your review is requested", Burst: true})
	}
	for _, review := range p.Reviews {
		// A push, a rule or a person can take an approval back, and then the pull request needs its reviewer again.
		if review.Author.Login == p.Me.Login && review.Verdict == Dismissed {
			out = append(out, Signal{Key: fmt.Sprintf("dismissed:%d", review.ID), Text: "Your review was dismissed, so it no longer counts", Burst: true})
		}
	}
	if checks && len(p.Checks) > 0 && len(p.ChecksWith(Running)) == 0 {
		colour := "green"
		if len(p.ChecksWith(Failed)) > 0 {
			colour = "red"
		}
		out = append(out, Signal{Key: "ci:" + head + ":" + colour, Text: "CI finished on " + head + ": " + colour})
	}
	return out
}

func (p PR) authorSignals(now time.Time) []Signal {
	var out []Signal
	head, sincePush := p.ShortHead(), now.Sub(p.PushedAt)
	add := func(key, format string, args ...any) {
		out = append(out, Signal{Key: key, Text: fmt.Sprintf(format, args...)})
	}

	if p.Pusher.Login != p.Me.Login {
		out = append(out, Signal{Key: "push:" + head, Text: fmt.Sprintf("%s pushed %s to your branch: pull before you edit", p.Pusher, head), Burst: true})
	}
	failed, running := p.ChecksWith(Failed), p.ChecksWith(Running)
	if len(failed) > 0 {
		kind := "optional"
		if len(required(failed)) > 0 {
			kind = "required"
		}
		add("ci-failed:"+head+":"+kind, "CI failed on %s: %s", head, checkNames(failed))
	}
	if len(running) > 0 && sincePush > stuckAfter {
		add("ci-stuck:"+head, "CI still running %d minutes after the push", int(sincePush.Minutes()))
	}
	if p.Mergeable == Conflicting {
		add("conflict:"+head, "The branch conflicts with %s", p.Base)
	}

	switch p.Readiness(now) {
	case OnlyBehind:
		add("behind:"+head, "Approved, and only behind %s", p.Base)
	case Ready:
		add("ready:"+head, "Ready to merge")
	case StillBlocked:
		add("blocked:"+head, "Approved and green, but GitHub still blocks the merge")
	case NotReady:
	}
	return out
}

// landerSignals are what decides whether an update can be approved and merged.
func (p PR) landerSignals(now time.Time) []Signal {
	var out []Signal
	head, sincePush := p.ShortHead(), now.Sub(p.PushedAt)
	add := func(key, format string, args ...any) {
		out = append(out, Signal{Key: key, Text: fmt.Sprintf(format, args...)})
	}
	if failed := p.ChecksWith(Failed); len(failed) > 0 {
		kind := "optional"
		if len(required(failed)) > 0 {
			kind = "required"
		}
		add("ci-failed:"+head+":"+kind, "CI failed on %s: %s", head, checkNames(failed))
	}
	if len(p.ChecksWith(Running)) > 0 && sincePush > stuckAfter {
		add("ci-stuck:"+head, "CI still running %d minutes after the push", int(sincePush.Minutes()))
	}
	if p.Mergeable == Conflicting {
		add("conflict:"+head, "The branch conflicts with %s: ask the bot to rebase it", p.Base)
	}
	if p.Status == StatusBehind {
		add("behind:"+head, "The branch is behind %s, and the rules want it up to date", p.Base)
	}
	switch {
	case len(p.BlockersOnceApproved()) == 0:
		add("ready:"+head, "Ready to approve and merge")
	case p.Readiness(now) == StillBlocked:
		add("blocked:"+head, "Approved and green, but GitHub still blocks the merge")
	}
	return out
}

// Readiness says how close a pull request is to its merge.
type Readiness int

// NotReady means that people or checks still have something to do. In the other cases everybody agreed.
const (
	NotReady Readiness = iota
	Ready
	OnlyBehind
	StillBlocked
)

// Readiness looks at what's left between the approval and the merge.
func (p PR) Readiness(now time.Time) Readiness {
	agreed := len(p.Approvals()) > 0 && len(p.Objections()) == 0 && len(p.OpenThreads()) == 0
	if !agreed || p.State != Open || p.Draft || len(p.RequiredFailures()) > 0 || p.Mergeable == Conflicting {
		return NotReady
	}
	switch {
	case p.Status == StatusBehind:
		return OnlyBehind
	case len(p.Blockers()) == 0:
		return Ready
	case p.Status == StatusBlocked && len(p.ChecksWith(Running)) == 0 && now.Sub(p.PushedAt) > blockedGrace:
		return StillBlocked
	}
	return NotReady
}

func commentKey(id int64) string     { return fmt.Sprintf("inline:%d", id) }
func topLevelKey(id int64) string    { return fmt.Sprintf("comment:%d", id) }
func reviewKey(review Review) string { return fmt.Sprintf("review:%d:%s", review.ID, review.Verdict) }
