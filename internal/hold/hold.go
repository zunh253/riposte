// Package hold lets Claude prepare a merge or an approval, and leaves the decision to you.
package hold

import (
	"errors"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

// Kind is what happens after you say go.
type Kind string

// The things that Claude can prepare. An update is approved and merged after one go-ahead.
const (
	Merge          Kind = "merge"
	Approve        Kind = "approve"
	ApproveToMerge Kind = "approve-and-merge"
)

// KindFor returns what a role prepares: an author merges, a reviewer approves, and whoever lands an update does both.
func KindFor(role pull.Role) Kind {
	switch role {
	case pull.Reviewer:
		return Approve
	case pull.Lander:
		return ApproveToMerge
	case pull.Author:
	}
	return Merge
}

// Decision is what you said.
type Decision string

// Your possible decisions. Undecided is how every hold starts.
const (
	Undecided Decision = ""
	Go        Decision = "go"
	NotYet    Decision = "not-yet"
)

// Outcome is how a hold ended.
type Outcome string

// The outcomes. Stale means that the pull request changed, and Gone that the session ended or started another hold.
const (
	StillOpen Outcome = ""
	WentAhead Outcome = "go"
	SentBack  Outcome = "not-yet"
	Stale     Outcome = "stale"
	Gone      Outcome = "gone"
)

// ErrEnded says that a decision came too late.
var ErrEnded = errors.New("this isn't waiting for you any more")

// Hold is one prepared merge or approval.
type Hold struct {
	ID   int64
	Ref  pull.Ref
	Kind Kind
	// Head is the commit that the hold is about.
	Head string
	// Text is Claude's: what the merge does, or the approval word for word.
	Text    string
	Started time.Time
	// Renewed is the last sign of life of the process that waits.
	Renewed time.Time

	Decision Decision
	// Note is your reason for NotYet.
	Note    string
	Decided time.Time

	Outcome Outcome
	Ended   time.Time
}

// MaxSilence is how long after its last sign of life a hold still counts. Renewing happens twice in that time.
const MaxSilence = 60 * time.Second

// whyStale says why a pull request isn't what it was when Claude prepared the next step. Empty means that it still is.
func whyStale(pr pull.PR, kind Kind, head string) string {
	switch {
	case pr.State != pull.Open:
		return "the pull request is " + strings.ToLower(string(pr.State))
	case pr.Head != head:
		return "the head moved from " + short(head) + " to " + short(pr.Head)
	case kind == Merge:
		if blockers := pr.Blockers(); len(blockers) > 0 {
			return "it's not ready any more: " + strings.Join(blockers, " · ")
		}
	case kind == ApproveToMerge:
		if blockers := pr.BlockersOnceApproved(); len(blockers) > 0 {
			return "it's not ready any more: " + strings.Join(blockers, " · ")
		}
	case pr.Draft:
		return "it's a draft again"
	case len(pr.RequiredFailures()) > 0:
		return "required CI failed: " + strings.Join(pr.RequiredFailures(), ", ")
	}
	return ""
}

func short(commit string) string { return commit[:min(7, len(commit))] }
