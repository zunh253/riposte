package pull_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
)

func TestBlockers(t *testing.T) {
	t.Parallel()
	check := func(result pull.CheckResult, required bool) func(*pull.PR) {
		return func(pr *pull.PR) {
			pr.Checks = append(pr.Checks, pull.Check{Name: "Tests", Result: result, Required: required})
		}
	}
	status := func(s pull.MergeStatus) func(*pull.PR) { return func(pr *pull.PR) { pr.Status = s } }

	for name, test := range map[string]struct {
		change func(*pull.PR)
		want   []string
	}{
		"nothing":               {func(*pull.PR) {}, nil},
		"draft":                 {func(pr *pull.PR) { pr.Draft = true }, []string{"it is a draft"}},
		"conflict":              {func(pr *pull.PR) { pr.Mergeable = pull.Conflicting }, []string{"conflicts with main"}},
		"no review":             {func(pr *pull.PR) { pr.Opinions = nil }, []string{"no approval yet"}},
		"approved by a bot":     {func(pr *pull.PR) { pr.Opinions[0].Author = robot }, []string{"no approval yet"}},
		"approval dismissed":    {func(pr *pull.PR) { pr.Opinions[0].Verdict = pull.Dismissed }, []string{"no approval yet"}},
		"another one needed":    {func(pr *pull.PR) { pr.Decision = pull.DecisionReviewRequired }, []string{"approved, but the rules still want another approval (code owner, or someone other than the last pusher)"}},
		"required check failed": {check(pull.Failed, true), []string{"required CI failed: Tests"}},
		"required check runs":   {check(pull.Running, true), []string{"required CI running: Tests"}},
		"optional check failed": {check(pull.Failed, false), nil},
		"optional check runs":   {check(pull.Running, false), nil},
		"behind":                {status(pull.StatusBehind), []string{"behind main"}},
		"unstable":              {status(pull.StatusUnstable), nil},
		"with hooks":            {status(pull.StatusHasHooks), nil},
		"blocked":               {status(pull.StatusBlocked), []string{"GitHub says BLOCKED (a required check that never started?)"}},
		"unknown":               {status(pull.StatusUnknown), []string{"GitHub says UNKNOWN (a required check that never started?)"}},
		"several at once": {func(pr *pull.PR) {
			pr.Opinions = append(pr.Opinions, pull.Review{Author: mina, Verdict: pull.ChangesRequested}, pull.Review{Author: jonas, Verdict: pull.ChangesRequested})
			pr.Threads = []pull.Thread{thread("a", false, says(1, mina, noon)), thread("b", false, says(2, mina, noon)), thread("c", true, says(3, mina, noon))}
			pr.Status = pull.StatusBlocked
		}, []string{"changes requested by Mina (mina), jonas", "2 unresolved thread(s)"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(test.want, ready(aiko, test.change).Blockers()); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestBlockersOnceApproved(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		change func(*pull.PR)
		want   []string
	}{
		"only the approval is missing": {func(pr *pull.PR) {
			pr.Opinions, pr.Decision, pr.Status = nil, pull.DecisionReviewRequired, pull.StatusBlocked
		}, nil},
		"a conflict": {func(pr *pull.PR) { pr.Mergeable, pr.Status = pull.Conflicting, pull.StatusDirty }, []string{"conflicts with main"}},
		"blocked for another reason": {
			func(pr *pull.PR) { pr.Status = pull.StatusBlocked },
			[]string{"GitHub says BLOCKED (a required check that never started?)"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(test.want, ready(jonas, test.change).BlockersOnceApproved()); diff != "" {
				t.Error(diff)
			}
		})
	}
}
