// Package pull holds the rules about one pull request: what it looks like, what blocks it, and what's news for whom.
package pull

import (
	"errors"
	"strings"
	"time"
)

var (
	// ErrNotFound says that the pull request doesn't exist or can't be seen with this login.
	ErrNotFound = errors.New("not found, or this GitHub login can't see it")
	// ErrSignedOut says that GitHub refused the login.
	ErrSignedOut = errors.New("GitHub refused the login: run `gh auth login`")
)

// Role is the side from which you look at a pull request.
type Role string

// The roles. A lander reviews a package update and merges it too, because the bot that opened it doesn't.
const (
	Author   Role = "author"
	Reviewer Role = "reviewer"
	Lander   Role = "lander"
)

// State is where a pull request is in its life.
type State string

// The states of a pull request.
const (
	Open   State = "OPEN"
	Merged State = "MERGED"
	Closed State = "CLOSED"
)

// Verdict is the outcome of one review.
type Verdict string

// The verdicts of a review.
const (
	Approved         Verdict = "APPROVED"
	ChangesRequested Verdict = "CHANGES_REQUESTED"
	Commented        Verdict = "COMMENTED"
	Dismissed        Verdict = "DISMISSED"
	Pending          Verdict = "PENDING"
)

// Decision is what GitHub makes of all reviews together.
type Decision string

// GitHub's decisions. NoDecision means that the repository has no rule about reviews.
const (
	NoDecision               Decision = ""
	DecisionApproved         Decision = "APPROVED"
	DecisionChangesRequested Decision = "CHANGES_REQUESTED"
	DecisionReviewRequired   Decision = "REVIEW_REQUIRED"
)

// Mergeable says whether the branch fits onto its base.
type Mergeable string

// What GitHub knows about conflicts. It works this out late, and says unknown until then.
const (
	MergeableUnknown Mergeable = "UNKNOWN"
	MergeableYes     Mergeable = "MERGEABLE"
	Conflicting      Mergeable = "CONFLICTING"
)

// MergeStatus is GitHub's own verdict about merging right now.
type MergeStatus string

// The values of GitHub's merge status.
const (
	StatusUnknown  MergeStatus = "UNKNOWN"
	StatusClean    MergeStatus = "CLEAN"
	StatusUnstable MergeStatus = "UNSTABLE"
	StatusHasHooks MergeStatus = "HAS_HOOKS"
	StatusBehind   MergeStatus = "BEHIND"
	StatusBlocked  MergeStatus = "BLOCKED"
	StatusDirty    MergeStatus = "DIRTY"
	StatusDraft    MergeStatus = "DRAFT"
)

// Allows reports whether GitHub would merge now.
func (s MergeStatus) Allows() bool {
	switch s {
	case StatusClean, StatusUnstable, StatusHasHooks:
		return true
	case StatusUnknown, StatusBehind, StatusBlocked, StatusDirty, StatusDraft:
		return false
	}
	return false
}

// CheckResult is the outcome of one check.
type CheckResult string

// The outcomes of a check.
const (
	Passed  CheckResult = "passed"
	Failed  CheckResult = "failed"
	Running CheckResult = "running"
)

// Summary is the little that a search tells about a pull request.
type Summary struct {
	Ref   Ref
	Title string
}

// Person is someone on GitHub, a bot included.
type Person struct {
	Login string
	Name  string
	Bot   bool
}

// Ghost stands for a deleted account.
func Ghost() Person { return Person{Login: "ghost"} }

// String gives the name with the login, or only the login when there's no name.
func (p Person) String() string {
	if p.Name == "" {
		return p.Login
	}
	return p.Name + " (" + p.Login + ")"
}

// Short is the first name, or the login when there's no name.
func (p Person) Short() string {
	if first, _, _ := strings.Cut(p.Name, " "); first != "" {
		return first
	}
	return p.Login
}

// Request says when somebody was asked for a review.
type Request struct {
	Of Person
	At time.Time
}

// PR is everything Riposte knows about a pull request at one moment.
type PR struct {
	Ref   Ref
	Title string
	State State
	Draft bool

	// Me is the person whose login was used to read it.
	Me     Person
	Author Person
	Opened time.Time

	Head          string
	HeadBranch    string
	Base          string
	DefaultBranch string
	// PushedAt is the date of the last commit. GitHub doesn't tell when it was pushed.
	PushedAt time.Time
	Pusher   Person
	// Commits are the dates of the latest commits, without those that only merge the base branch.
	Commits []time.Time

	Mergeable Mergeable
	Status    MergeStatus
	Decision  Decision
	// Methods are the ways to merge that the repository allows: squash, merge or rebase.
	Methods []string
	// AutoMerge says that GitHub merges it by itself once it's ready.
	AutoMerge bool
	MergedAt  time.Time
	MergedBy  Person

	Requested []Person
	// Requests are the latest requests for a review, answered ones included.
	Requests []Request
	// Opinions are the latest approval or change request of each reviewer.
	Opinions []Review
	Reviews  []Review
	Comments []Comment
	Threads  []Thread
	// ThreadCount can be higher than the number of threads that were read.
	ThreadCount int
	Checks      []Check
}

// Review is one submitted review.
type Review struct {
	ID      int64
	Author  Person
	Verdict Verdict
	Body    string
	At      time.Time
	Commit  string
	URL     string
}

// Comment is a comment on the pull request or in a thread.
type Comment struct {
	ID     int64
	Author Person
	Body   string
	At     time.Time
	URL    string
}

// Thread is a conversation about some lines. It has at least one comment.
type Thread struct {
	ID         string
	Path       string
	Line       int
	Resolved   bool
	ResolvedBy Person
	Outdated   bool
	Comments   []Comment
}

// Opener is the person who started the thread.
func (t Thread) Opener() Person { return t.Comments[0].Author }

// Check is one CI check on the head commit.
type Check struct {
	Name     string
	URL      string
	Result   CheckResult
	Required bool
}

// MergeabilityKnown reports whether GitHub has worked out if the branch can be merged. For anything that isn't open it
// doesn't matter.
func (p PR) MergeabilityKnown() bool {
	return p.State != Open || (p.Mergeable != MergeableUnknown && p.Status != StatusUnknown)
}

// MyRole is your side of this pull request.
func (p PR) MyRole() Role {
	if p.Me.Login == p.Author.Login {
		return Author
	}
	return Reviewer
}

// ShortHead is the head commit as people write it.
func (p PR) ShortHead() string { return short(p.Head) }

func short(commit string) string {
	if len(commit) > 7 {
		return commit[:7]
	}
	return commit
}

// Approvals are the approvals by people that still stand.
func (p PR) Approvals() []Review {
	return filter(p.Opinions, func(r Review) bool { return r.Verdict == Approved && !r.Author.Bot })
}

// Objections are the change requests that still stand.
func (p PR) Objections() []Review {
	return filter(p.Opinions, func(r Review) bool { return r.Verdict == ChangesRequested })
}

// OpenThreads are the threads that nobody resolved.
func (p PR) OpenThreads() []Thread {
	return filter(p.Threads, func(t Thread) bool { return !t.Resolved })
}

// ChecksWith returns the checks with this result.
func (p PR) ChecksWith(result CheckResult) []Check {
	return filter(p.Checks, func(c Check) bool { return c.Result == result })
}

func filter[T any](all []T, keep func(T) bool) []T {
	var out []T
	for _, item := range all {
		if keep(item) {
			out = append(out, item)
		}
	}
	return out
}
