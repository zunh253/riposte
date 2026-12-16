package pull_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
)

func discussed() pull.PR {
	return ready(aiko, func(pr *pull.PR) {
		pr.Threads = []pull.Thread{
			thread("open", false, says(1, mina, noon)),
			thread("settled", true, says(2, mina, noon)),
		}
		pr.Reviews = []pull.Review{
			{ID: 3, Author: mina, Verdict: pull.ChangesRequested, Body: "Please look.", At: minutes(5)},
			{ID: 4, Author: mina, Verdict: pull.Pending, Body: "Not sent yet."},
			{ID: 5, Author: mina, Verdict: pull.Approved, At: minutes(9)},
		}
		pr.Comments = []pull.Comment{
			{ID: 6, Author: jonas, Body: "Nice.", At: minutes(1)},
			{ID: 7, Author: robot, Body: "Coverage 80%", At: minutes(2)},
		}
	})
}

func shown(look pull.Look) (remarks, threads []string) {
	for _, r := range look.Remarks {
		remarks = append(remarks, r.Body)
	}
	for _, t := range look.Threads {
		threads = append(threads, t.ID)
	}
	return remarks, threads
}

func TestFirstLookShowsEverythingOpen(t *testing.T) {
	t.Parallel()
	remarks, threads := shown(discussed().Look(pull.Author, nil, true, noon))
	if diff := cmp.Diff([]string{"Nice.", "Please look."}, remarks); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff([]string{"open"}, threads); diff != "" {
		t.Error(diff)
	}
}

func TestSecondLookShowsNothingNew(t *testing.T) {
	t.Parallel()
	pr := discussed()
	look := pr.Look(pull.Author, pull.SeenFrom(pr.Signals(pull.Author, noon, true)), false, noon)
	remarks, threads := shown(look)
	if len(look.News) > 0 || len(remarks) > 0 {
		t.Errorf("got news %v and remarks %v", look.News, remarks)
	}
	if diff := cmp.Diff([]string{"open"}, threads); diff != "" {
		t.Error("an open thread stays visible: " + diff)
	}
}

func TestLaterLookShowsOnlyWhatIsNew(t *testing.T) {
	t.Parallel()
	pr := discussed()
	seen := pull.SeenFrom(pr.Signals(pull.Author, noon, true))
	delete(seen, "inline:2")
	delete(seen, "comment:6")
	remarks, threads := shown(pr.Look(pull.Author, seen, false, noon))
	if diff := cmp.Diff([]string{"Nice."}, remarks); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff([]string{"open", "settled"}, threads); diff != "" {
		t.Error("a resolved thread with a new comment is shown: " + diff)
	}
}

func TestProgress(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		change func(*pull.PR)
		want   pull.Progress
	}{
		"no review yet": {func(*pull.PR) {}, pull.Progress{}},
		"only the author's own notes": {func(pr *pull.PR) {
			pr.Threads = []pull.Thread{thread("a", false, says(1, aiko, noon))}
		}, pull.Progress{}},
		"halfway through the first round": {func(pr *pull.PR) {
			pr.Threads = []pull.Thread{
				thread("a", true, says(1, mina, minutes(0))), thread("b", true, says(2, mina, minutes(1))),
				thread("c", false, says(3, mina, minutes(2))), thread("d", false, says(4, jonas, minutes(40))),
			}
		}, pull.Progress{Resolved: 2, Points: 4, Round: 1}},
		"a reply starts the next round": {func(pr *pull.PR) {
			pr.Threads = []pull.Thread{
				thread("b", false, says(3, mina, minutes(20))),
				thread("a", true, says(1, mina, minutes(0)), says(2, aiko, minutes(10)), says(9, mina, minutes(11))),
			}
		}, pull.Progress{Resolved: 1, Points: 2, Round: 2}},
		"so does a commit": {func(pr *pull.PR) {
			pr.Commits = []time.Time{minutes(-30), minutes(10)}
			pr.Threads = []pull.Thread{thread("a", true, says(1, mina, minutes(0))), thread("b", true, says(2, mina, minutes(20)))}
		}, pull.Progress{Resolved: 2, Points: 2, Round: 2}},
		"and a comment on the pull request": {func(pr *pull.PR) {
			pr.Comments = []pull.Comment{says(5, aiko, minutes(10)), says(6, jonas, minutes(30))}
			pr.Threads = []pull.Thread{thread("a", false, says(1, mina, minutes(0))), thread("b", false, says(2, mina, minutes(20))), thread("c", false, says(3, mina, minutes(40)))}
		}, pull.Progress{Points: 3, Round: 2}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := ready(aiko, test.change).Progress()
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Error(diff)
			}
			if got.Started() != (test.want.Points > 0) {
				t.Errorf("started: %v", got.Started())
			}
		})
	}
}
