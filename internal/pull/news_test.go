package pull_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
)

func keys(signals []pull.Signal) []string {
	var out []string
	for _, signal := range signals {
		out = append(out, signal.Key)
	}
	return out
}

// sometimeLater is long enough after the push for GitHub to have started its checks.
const sometimeLater = 20 * time.Minute

func TestSignalsForTheAuthor(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		change func(*pull.PR)
		after  time.Duration
		want   []string
	}{
		"ready": {func(*pull.PR) {}, 0, []string{"ready:3f9c2ab"}},
		"comment in a thread": {func(pr *pull.PR) {
			pr.Threads = []pull.Thread{thread("T1", false, says(7, mina, noon), says(8, aiko, noon))}
		}, 0, []string{"inline:7", "open:T1"}},
		"resolved thread": {func(pr *pull.PR) { pr.Threads = []pull.Thread{thread("T1", true, says(7, mina, noon))} }, 0, []string{"inline:7", "ready:3f9c2ab"}},
		"review": {func(pr *pull.PR) {
			pr.Reviews = []pull.Review{
				{ID: 1, Author: mina, Verdict: pull.Approved},
				{ID: 2, Author: mina, Verdict: pull.Commented, Body: "One thing."},
				{ID: 3, Author: mina, Verdict: pull.Commented, Body: " \n"}, // wraps comments in threads
				{ID: 4, Author: mina, Verdict: pull.Pending, Body: "Draft"},
				{ID: 5, Author: aiko, Verdict: pull.Commented, Body: "My own."},
			}
		}, 0, []string{"review:1:APPROVED", "review:2:COMMENTED", "ready:3f9c2ab"}},
		"top-level comments": {func(pr *pull.PR) {
			pr.Comments = []pull.Comment{says(1, jonas, noon), says(2, robot, noon), says(3, aiko, noon)}
		}, 0, []string{"comment:1", "ready:3f9c2ab"}},
		"someone else pushed":   {func(pr *pull.PR) { pr.Pusher = jonas }, 0, []string{"push:3f9c2ab", "ready:3f9c2ab"}},
		"required check failed": {func(pr *pull.PR) { pr.Checks[0].Result = pull.Failed }, 0, []string{"ci-failed:3f9c2ab:required"}},
		"optional check failed": {func(pr *pull.PR) {
			pr.Checks[0].Result, pr.Checks[0].Required = pull.Failed, false
		}, 0, []string{"ci-failed:3f9c2ab:optional", "ready:3f9c2ab"}},
		"checks run":                  {func(pr *pull.PR) { pr.Checks[0].Result = pull.Running }, 90 * time.Minute, nil},
		"checks run for too long":     {func(pr *pull.PR) { pr.Checks[0].Result = pull.Running }, 91 * time.Minute, []string{"ci-stuck:3f9c2ab"}},
		"conflict":                    {func(pr *pull.PR) { pr.Mergeable = pull.Conflicting }, 0, []string{"conflict:3f9c2ab"}},
		"approved but behind":         {func(pr *pull.PR) { pr.Status = pull.StatusBehind }, 0, []string{"behind:3f9c2ab"}},
		"behind without approval":     {func(pr *pull.PR) { pr.Status, pr.Opinions = pull.StatusBehind, nil }, 0, nil},
		"blocked just after the push": {func(pr *pull.PR) { pr.Status = pull.StatusBlocked }, 15 * time.Minute, nil},
		"blocked for a while":         {func(pr *pull.PR) { pr.Status = pull.StatusBlocked }, sometimeLater, []string{"blocked:3f9c2ab"}},
		"blocked while checks run": {func(pr *pull.PR) {
			pr.Status, pr.Checks[0].Result = pull.StatusBlocked, pull.Running
		}, sometimeLater, nil},
		"draft": {func(pr *pull.PR) { pr.Draft = true }, 0, nil},
		"changes requested": {func(pr *pull.PR) {
			pr.Opinions = append(pr.Opinions, pull.Review{Author: jonas, Verdict: pull.ChangesRequested})
		}, 0, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := ready(aiko, test.change).Signals(pull.Author, noon.Add(test.after), true)
			if diff := cmp.Diff(test.want, keys(got)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestSignalsForAReviewer(t *testing.T) {
	t.Parallel()
	const headKey = "head:3f9c2ab"
	for name, test := range map[string]struct {
		change func(*pull.PR)
		checks bool
		want   []string
	}{
		"nothing": {func(*pull.PR) {}, false, []string{headKey}},
		"author answers elsewhere": {func(pr *pull.PR) {
			pr.Threads = []pull.Thread{thread("T1", false, says(1, mina, noon), says(2, jonas, noon))}
		}, false, []string{"inline:2", headKey}},
		"others talk": {func(pr *pull.PR) {
			pr.Threads = []pull.Thread{thread("T1", false, says(1, mina, noon))}
			pr.Comments = []pull.Comment{says(3, mina, noon)}
			pr.Reviews = []pull.Review{{ID: 4, Author: mina, Verdict: pull.Approved}}
		}, false, []string{headKey}},
		"someone replies in your thread": {func(pr *pull.PR) {
			pr.Threads = []pull.Thread{thread("T1", false, says(1, aiko, noon), says(2, mina, noon))}
		}, false, []string{"inline:2", headKey}},
		"author resolves your thread": {func(pr *pull.PR) {
			mine := thread("T1", true, says(1, aiko, noon))
			mine.ResolvedBy = jonas
			own := thread("T2", true, says(2, aiko, noon))
			own.ResolvedBy = aiko
			pr.Threads = []pull.Thread{mine, own}
		}, false, []string{"resolved:T1", headKey}},
		"author comments":  {func(pr *pull.PR) { pr.Comments = []pull.Comment{says(1, jonas, noon)} }, false, []string{"comment:1", headKey}},
		"review requested": {func(pr *pull.PR) { pr.Requested = []pull.Person{mina, aiko} }, false, []string{headKey, "requested"}},
		"your approval was reset": {func(pr *pull.PR) {
			pr.Reviews = []pull.Review{{ID: 5, Author: aiko, Verdict: pull.Dismissed}, {ID: 6, Author: mina, Verdict: pull.Dismissed}}
		}, false, []string{headKey, "dismissed:5"}},
		"checks finished, not asked for": {func(*pull.PR) {}, false, []string{headKey}},
		"checks finished":                {func(*pull.PR) {}, true, []string{headKey, "ci:3f9c2ab:green"}},
		"checks finished and one failed": {func(pr *pull.PR) { pr.Checks[0].Result = pull.Failed }, true, []string{headKey, "ci:3f9c2ab:red"}},
		"checks still run":               {func(pr *pull.PR) { pr.Checks[0].Result = pull.Running }, true, []string{headKey}},
		"no checks":                      {func(pr *pull.PR) { pr.Checks = nil }, true, []string{headKey}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := ready(jonas, test.change).Signals(pull.Reviewer, noon, test.checks)
			if diff := cmp.Diff(test.want, keys(got)); diff != "" {
				t.Error(diff)
			}
		})
	}
}

func TestSignalsNameWhatHappened(t *testing.T) {
	t.Parallel()
	pr := ready(aiko, func(pr *pull.PR) { pr.Pusher = jonas })
	want := "jonas pushed 3f9c2ab to your branch: pull before you edit"
	if got := pr.Signals(pull.Author, noon, false)[0].Text; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSignalsWhenItIsOver(t *testing.T) {
	t.Parallel()
	for _, role := range []pull.Role{pull.Author, pull.Reviewer} {
		merged := ready(jonas, func(pr *pull.PR) { pr.State, pr.MergedBy = pull.Merged, mina })
		want := []pull.Signal{{Key: "state:MERGED", Text: "The PR was merged by Mina (mina)"}}
		if diff := cmp.Diff(want, merged.Signals(role, noon, true)); diff != "" {
			t.Error(diff)
		}
		closed := ready(jonas, func(pr *pull.PR) { pr.State = pull.Closed })
		want = []pull.Signal{{Key: "state:CLOSED", Text: "The PR was closed"}}
		if diff := cmp.Diff(want, closed.Signals(role, noon, true)); diff != "" {
			t.Error(diff)
		}
	}
}

func TestOnlyConversationComesInBursts(t *testing.T) {
	t.Parallel()
	pr := ready(aiko, func(pr *pull.PR) {
		pr.Threads = []pull.Thread{thread("T1", false, says(1, mina, noon))}
		pr.Checks[0].Result = pull.Failed
	})
	got := map[string]bool{}
	for _, signal := range pr.Signals(pull.Author, noon, false) {
		got[signal.Key] = signal.Burst
	}
	want := map[string]bool{"inline:1": true, "open:T1": true, "ci-failed:3f9c2ab:required": false}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestSignalsForWhoeverLandsAnUpdate(t *testing.T) {
	t.Parallel()
	renovate := pull.Person{Login: "renovate", Bot: true}
	const headKey, readyKey = "head:3f9c2ab", "ready:3f9c2ab"
	for name, test := range map[string]struct {
		change func(*pull.PR)
		after  time.Duration
		want   []string
	}{
		"ready, without an approval": {func(pr *pull.PR) {
			pr.Opinions, pr.Decision, pr.Status = nil, pull.DecisionReviewRequired, pull.StatusBlocked
		}, 0, []string{headKey, readyKey}},
		"the bot comments": {func(pr *pull.PR) {
			pr.Comments = []pull.Comment{says(1, renovate, noon), says(2, robot, noon)}
		}, 0, []string{"comment:1", headKey, readyKey}},
		"someone else approves": {func(pr *pull.PR) {
			pr.Reviews = []pull.Review{{ID: 3, Author: mina, Verdict: pull.Approved}}
		}, 0, []string{"review:3:APPROVED", headKey, readyKey}},
		"someone else comments": {func(pr *pull.PR) { pr.Comments = []pull.Comment{says(4, jonas, noon)} }, 0, []string{"comment:4", headKey, readyKey}},
		"required check failed": {func(pr *pull.PR) { pr.Checks[0].Result = pull.Failed }, 0, []string{headKey, "ci-failed:3f9c2ab:required"}},
		"checks still run":      {func(pr *pull.PR) { pr.Checks[0].Result = pull.Running }, 0, []string{headKey}},
		"checks run for too long": {
			func(pr *pull.PR) { pr.Checks[0].Result = pull.Running }, 91 * time.Minute,
			[]string{headKey, "ci-stuck:3f9c2ab"},
		},
		"conflict": {func(pr *pull.PR) { pr.Mergeable = pull.Conflicting }, 0, []string{headKey, "conflict:3f9c2ab"}},
		"behind":   {func(pr *pull.PR) { pr.Status = pull.StatusBehind }, 0, []string{headKey, "behind:3f9c2ab"}},
		"blocked for a while": {
			func(pr *pull.PR) { pr.Status = pull.StatusBlocked }, sometimeLater,
			[]string{headKey, "blocked:3f9c2ab"},
		},
		"changes requested": {func(pr *pull.PR) {
			pr.Opinions = append(pr.Opinions, pull.Review{Author: jonas, Verdict: pull.ChangesRequested})
		}, 0, []string{headKey}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := ready(renovate, test.change).Signals(pull.Lander, noon.Add(test.after), false)
			if diff := cmp.Diff(test.want, keys(got)); diff != "" {
				t.Error(diff)
			}
		})
	}
}
