package pull_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
)

func story(events ...pull.Event) []string {
	var out []string
	for _, line := range (pull.Timeline{Events: events}).Lines() {
		out = append(out, line.At.Format("15:04")+" "+line.Who+" "+line.Text)
	}
	return out
}

func TestLinesTellTheStory(t *testing.T) {
	t.Parallel()
	got := story(
		// On purpose not in order of time.
		pull.Event{At: minutes(90), Who: jonas, Kind: pull.MergedInto, Text: "main"},
		pull.Event{At: minutes(90), Who: jonas, Kind: pull.ClosedIt},
		pull.Event{At: minutes(0), Who: jonas, Kind: pull.Opened},
		pull.Event{At: minutes(1), Who: jonas, Kind: pull.Requested, Subject: mina},
		pull.Event{At: minutes(1), Who: jonas, Kind: pull.Requested, Subject: aiko},
		pull.Event{At: minutes(2), Who: jonas, Kind: pull.Requested, Subject: mina},
		pull.Event{At: minutes(10), Who: mina, Kind: pull.Reviewed, Verdict: pull.ChangesRequested, Points: 3, HasText: true},
		pull.Event{At: minutes(20), Who: jonas, Kind: pull.Committed, Text: "a748f2b Round up"},
		pull.Event{At: minutes(21), Who: jonas, Kind: pull.Committed, Text: "db17bad Add a test"},
		pull.Event{At: minutes(22), Who: jonas, Kind: pull.Replied},
		pull.Event{At: minutes(23), Who: jonas, Kind: pull.Replied},
		pull.Event{At: minutes(30), Who: mina, Kind: pull.Reviewed, Verdict: pull.Approved, Dismissed: true},
		pull.Event{At: minutes(40), Who: jonas, Kind: pull.BaseMergedIn, Text: "0c11d2e Merge main"},
		pull.Event{At: minutes(40), Who: jonas, Kind: pull.Retracted, Subject: mina},
		pull.Event{At: minutes(50), Who: mina, Kind: pull.Reviewed, Verdict: pull.Approved},
	)
	want := []string{
		"12:00 jonas opened the PR",
		"12:02 jonas requested a review from Mina (mina), Aiko (aiko)",
		"12:10 Mina (mina) reviewed: CHANGES_REQUESTED, 3 inline comment(s)",
		"12:21 jonas committed a748f2b Round up; db17bad Add a test",
		"12:23 jonas replied in review threads (2)",
		"12:30 Mina (mina) reviewed: APPROVED (dismissed later), 0 inline comment(s)",
		"12:40 jonas merged the base branch in (0c11d2e Merge main)",
		"12:40 GitHub dismissed the review of Mina (mina)",
		"12:50 Mina (mina) reviewed: APPROVED, 0 inline comment(s)",
		"13:30 jonas MERGED it into main",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestLinesMergeOnlyBursts(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		events []pull.Event
		want   []string
	}{
		"within 15 minutes": {
			[]pull.Event{{At: minutes(0), Who: mina, Kind: pull.Remarked}, {At: minutes(14), Who: mina, Kind: pull.Remarked}},
			[]string{"12:14 Mina (mina) commented on the PR (2 times)"},
		},
		"15 minutes apart": {
			[]pull.Event{{At: minutes(0), Who: mina, Kind: pull.Remarked}, {At: minutes(15), Who: mina, Kind: pull.Remarked}},
			[]string{"12:00 Mina (mina) commented on the PR", "12:15 Mina (mina) commented on the PR"},
		},
		"two people": {
			[]pull.Event{{At: minutes(0), Who: mina, Kind: pull.Replied}, {At: minutes(1), Who: jonas, Kind: pull.Replied}},
			[]string{"12:00 Mina (mina) replied in review threads (1)", "12:01 jonas replied in review threads (1)"},
		},
		"single comments and a verdict": {
			[]pull.Event{{At: minutes(0), Who: mina, Kind: pull.Reviewed, Verdict: pull.Commented, Points: 1}, {At: minutes(1), Who: mina, Kind: pull.Reviewed, Verdict: pull.ChangesRequested, Points: 2}},
			[]string{"12:01 Mina (mina) reviewed: CHANGES_REQUESTED, 3 inline comment(s)"},
		},
		"only comments": {
			[]pull.Event{{At: minutes(0), Who: mina, Kind: pull.Reviewed, Verdict: pull.Commented, Points: 2}},
			[]string{"12:00 Mina (mina) reviewed: COMMENTED, 2 inline comment(s)"},
		},
		"noise": {
			[]pull.Event{
				{At: minutes(0), Who: robot, Kind: pull.Remarked},
				{At: minutes(1), Who: mina, Kind: pull.Reviewed, Verdict: pull.Commented},
				{At: minutes(2), Who: mina, Kind: pull.Reviewed, Verdict: pull.Pending, HasText: true},
			},
			nil,
		},
		"closed and reopened": {
			[]pull.Event{
				{At: minutes(0), Who: jonas, Kind: pull.MadeDraft},
				{At: minutes(1), Who: jonas, Kind: pull.MadeReady},
				{At: minutes(2), Who: jonas, Kind: pull.ForcePushed},
				{At: minutes(3), Who: jonas, Kind: pull.ForcePushed},
				{At: minutes(4), Who: mina, Kind: pull.ClosedIt},
				{At: minutes(5), Who: jonas, Kind: pull.ReopenedIt},
			},
			[]string{
				"12:00 jonas turned it into a draft", "12:01 jonas marked it ready for review", "12:03 jonas force-pushed (2 times)",
				"12:04 Mina (mina) closed it", "12:05 jonas reopened it",
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(test.want, story(test.events...)); diff != "" {
				t.Error(diff)
			}
		})
	}
}
