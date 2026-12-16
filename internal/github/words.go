package github

import "github.com/zunh253/riposte/internal/pull"

// These turn GitHub's words into closed types. GitHub adds new words now and then, so each has an answer for those.

func state(word string) pull.State {
	switch s := pull.State(word); s {
	case pull.Open, pull.Merged, pull.Closed:
		return s
	}
	return pull.Open
}

func verdict(word string) pull.Verdict {
	switch v := pull.Verdict(word); v {
	case pull.Approved, pull.ChangesRequested, pull.Commented, pull.Dismissed, pull.Pending:
		return v
	}
	return pull.Commented
}

func decision(word string) pull.Decision {
	switch d := pull.Decision(word); d {
	case pull.NoDecision, pull.DecisionApproved, pull.DecisionChangesRequested, pull.DecisionReviewRequired:
		return d
	}
	return pull.NoDecision
}

func mergeable(word string) pull.Mergeable {
	switch m := pull.Mergeable(word); m {
	case pull.MergeableYes, pull.Conflicting, pull.MergeableUnknown:
		return m
	}
	return pull.MergeableUnknown
}

func mergeStatus(word string) pull.MergeStatus {
	switch s := pull.MergeStatus(word); s {
	case pull.StatusClean, pull.StatusUnstable, pull.StatusHasHooks, pull.StatusBehind, pull.StatusBlocked, pull.StatusDirty, pull.StatusDraft, pull.StatusUnknown:
		return s
	}
	return pull.StatusUnknown
}

func runResult(status, conclusion string) pull.CheckResult {
	if status != "COMPLETED" {
		return pull.Running
	}
	switch conclusion {
	case "SUCCESS", "NEUTRAL", "SKIPPED":
		return pull.Passed
	}
	return pull.Failed
}

func statusResult(word string) pull.CheckResult {
	switch word {
	case "SUCCESS":
		return pull.Passed
	case "PENDING", "EXPECTED":
		return pull.Running
	}
	return pull.Failed
}
