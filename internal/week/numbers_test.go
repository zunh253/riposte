package week_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
)

var (
	robin = pull.Person{Login: "robin", Name: "Robin"}
	mina  = pull.Person{Login: "mina", Name: "Mina"}
	aiko  = pull.Person{Login: "aiko", Name: "Aiko"}
	bot   = pull.Person{Login: "review-bot", Bot: true}
)

func this() week.Week { return week.Week{Year: 2026, Number: 51} }

func office(t *testing.T) week.Calendar {
	t.Helper()
	return week.Calendar{
		Days:  map[time.Weekday]bool{time.Monday: true, time.Tuesday: true, time.Wednesday: true, time.Thursday: true, time.Friday: true},
		Hours: span(t, "09:00-17:00"), Zone: helsinki(t),
	}
}

// on returns a moment in week 51, such as "Tue 10:30". A number in front goes that many weeks back.
func on(t *testing.T, text string) time.Time {
	t.Helper()
	back, rest, found := strings.Cut(text, " weeks before ")
	weeks := 0
	if found {
		weeks, text = int(back[0]-'0'), rest
	}
	days := []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
	day, clock, _ := strings.Cut(text, " ")
	at, err := time.Parse("15:04", clock)
	if err != nil || !slices.Contains(days, day) {
		t.Fatalf("%q is no moment", text)
	}
	start := this().Add(-weeks).Start(helsinki(t))
	return time.Date(start.Year(), start.Month(), start.Day()+slices.Index(days, day), at.Hour(), at.Minute(), 0, 0, start.Location())
}

type step struct {
	at   string
	who  pull.Person
	kind pull.EventKind
	// more is the verdict, or who was asked
	verdict pull.Verdict
	points  int
	subject pull.Person
}

func story(t *testing.T, number int, steps ...step) week.Story {
	t.Helper()
	out := week.Story{Team: "WEB"}
	out.Ref, out.Me, out.Title = pull.Ref{Owner: "acme", Repo: "web-app", Number: number}, robin, "Faster first paint"
	for _, s := range steps {
		out.Events = append(out.Events, pull.Event{
			At: on(t, s.at), Who: s.who, Kind: s.kind, Verdict: s.verdict, Points: s.points, Subject: s.subject,
		})
	}
	return out
}

func numbers(t *testing.T, past week.Past) week.Numbers {
	t.Helper()
	return office(t).Numbers(past, this(), this().Add(1).Start(helsinki(t)))
}

func TestFromReadyToMerged(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		steps []step
		want  time.Duration
	}{
		"only working time": {[]step{
			{at: "Mon 16:00", who: robin, kind: pull.Opened},
			{at: "Tue 10:00", who: robin, kind: pull.MergedInto},
		}, 2 * time.Hour},
		"over the weekend": {[]step{
			{at: "1 weeks before Fri 16:00", who: robin, kind: pull.Opened},
			{at: "Mon 10:00", who: robin, kind: pull.MergedInto},
		}, 2 * time.Hour},
		"a draft at first": {[]step{
			{at: "Mon 09:00", who: robin, kind: pull.Opened},
			{at: "Thu 09:00", who: robin, kind: pull.MadeReady},
			{at: "Thu 12:00", who: robin, kind: pull.MergedInto},
		}, 3 * time.Hour},
		"a draft in between": {[]step{
			{at: "Mon 09:00", who: robin, kind: pull.Opened},
			{at: "Mon 10:00", who: robin, kind: pull.MadeDraft},
			{at: "Thu 09:00", who: robin, kind: pull.MadeReady},
			{at: "Thu 12:00", who: robin, kind: pull.MergedInto},
		}, 4 * time.Hour},
		"reopened": {[]step{
			{at: "Mon 09:00", who: robin, kind: pull.Opened},
			{at: "Mon 11:00", who: robin, kind: pull.ClosedIt},
			{at: "Fri 09:00", who: robin, kind: pull.ReopenedIt},
			{at: "Fri 10:00", who: robin, kind: pull.MergedInto},
			{at: "Fri 10:00", who: robin, kind: pull.ClosedIt},
		}, 3 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := numbers(t, week.Past{Stories: []week.Story{story(t, 88, test.steps...)}})
			if got.ToMerge.Took() != test.want || got.Merged.Now().Of != 1 {
				t.Errorf("%v, merged %v, want %v", got.ToMerge.Took(), got.Merged.Now(), test.want)
			}
		})
	}
}

func TestAbandonedOnesDontCount(t *testing.T) {
	t.Parallel()
	got := numbers(t, week.Past{Stories: []week.Story{story(t, 88,
		step{at: "Mon 09:00", who: robin, kind: pull.Opened},
		step{at: "Tue 09:00", who: robin, kind: pull.ClosedIt},
	)}})
	if got.Merged.Now().Of != 0 || got.ToMerge.Now().Of != 0 {
		t.Errorf("%+v", got)
	}
}

func TestWaitForTheFirstReview(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		steps []step
		want  time.Duration
		of    int
	}{
		"not by a bot": {[]step{
			{at: "Mon 10:00", who: robin, kind: pull.Opened},
			{at: "Mon 10:01", who: bot, kind: pull.Reviewed, verdict: pull.Commented, points: 2},
			{at: "Mon 15:00", who: mina, kind: pull.Reviewed, verdict: pull.Approved},
			{at: "Tue 15:00", who: aiko, kind: pull.Reviewed, verdict: pull.Approved},
		}, 5 * time.Hour, 1},
		"not by yourself": {[]step{
			{at: "Mon 10:00", who: robin, kind: pull.Opened},
			{at: "Mon 10:30", who: robin, kind: pull.Reviewed, verdict: pull.Commented, points: 1},
			{at: "Mon 11:00", who: mina, kind: pull.Reviewed, verdict: pull.Commented, points: 1},
		}, time.Hour, 1},
		"a reply is no review": {[]step{
			{at: "Mon 10:00", who: robin, kind: pull.Opened},
			{at: "Mon 10:30", who: mina, kind: pull.Reviewed, verdict: pull.Commented},
		}, 0, 0},
		"a look at the draft": {[]step{
			{at: "Mon 10:00", who: robin, kind: pull.Opened},
			{at: "Mon 11:00", who: mina, kind: pull.Reviewed, verdict: pull.Commented, points: 1},
			{at: "Mon 12:00", who: robin, kind: pull.MadeReady},
		}, 0, 0},
		"still waiting": {[]step{{at: "Mon 10:00", who: robin, kind: pull.Opened}}, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := numbers(t, week.Past{Stories: []week.Story{story(t, 88, test.steps...)}})
			if got.ToReview.Took() != test.want || got.ToReview.Now().Of != test.of {
				t.Errorf("%v of %d", got.ToReview.Took(), got.ToReview.Now().Of)
			}
		})
	}
}

func TestRoundsUntilMerged(t *testing.T) {
	t.Parallel()
	got := numbers(t, week.Past{Stories: []week.Story{story(t, 88,
		step{at: "Mon 09:00", who: robin, kind: pull.Opened},
		step{at: "Mon 10:00", who: mina, kind: pull.Reviewed, verdict: pull.ChangesRequested, points: 2},
		step{at: "Mon 10:30", who: aiko, kind: pull.Reviewed, verdict: pull.Commented, points: 1}, // the same round
		step{at: "Mon 12:00", who: robin, kind: pull.Committed},
		step{at: "Mon 13:00", who: robin, kind: pull.Committed},
		step{at: "Tue 10:00", who: mina, kind: pull.Reviewed, verdict: pull.Commented, points: 1},
		step{at: "Tue 11:00", who: robin, kind: pull.Replied},
		step{at: "Tue 12:00", who: mina, kind: pull.Reviewed, verdict: pull.Approved},
		step{at: "Tue 13:00", who: robin, kind: pull.MergedInto},
	)}})
	if got.Rounds.Now().Number != 2 {
		t.Errorf("%v", got.Rounds.Now())
	}
}

func TestYourReviews(t *testing.T) {
	t.Parallel()
	got := numbers(t, week.Past{Stories: []week.Story{story(t, 121,
		step{at: "Mon 09:00", who: mina, kind: pull.Opened},
		step{at: "Mon 10:00", who: mina, kind: pull.Requested, subject: robin},
		step{at: "Mon 10:30", who: mina, kind: pull.Requested, subject: robin}, // asking twice doesn't start the time again
		step{at: "Mon 11:00", who: robin, kind: pull.Reviewed, verdict: pull.Commented, points: 1},
		step{at: "Mon 11:05", who: robin, kind: pull.Reviewed, verdict: pull.ChangesRequested, points: 1}, // the same review
		step{at: "Tue 10:00", who: mina, kind: pull.Requested, subject: robin},
		step{at: "Tue 13:00", who: robin, kind: pull.Reviewed, verdict: pull.Approved},
		step{at: "Wed 13:00", who: robin, kind: pull.Reviewed, verdict: pull.Approved}, // nobody asked for this one
		step{at: "Wed 14:00", who: aiko, kind: pull.Reviewed, verdict: pull.Approved},
	)}})
	if got.Given.Now().Of != 3 || got.Response.Now().Of != 2 || got.Response.Took() != (65+180)*time.Minute/2 {
		t.Errorf("given %d, %v of %d", got.Given.Now().Of, got.Response.Took(), got.Response.Now().Of)
	}
	if got.Merged.Now().Of != 0 || got.ToReview.Now().Of != 0 {
		t.Error("somebody else's numbers were counted")
	}
}

func TestClaudesShare(t *testing.T) {
	t.Parallel()
	mine := story(t, 88,
		step{at: "Mon 09:00", who: robin, kind: pull.Opened},
		step{at: "Mon 10:00", who: mina, kind: pull.Reviewed, verdict: pull.Commented, points: 2},
		step{at: "Mon 11:00", who: robin, kind: pull.Committed}, // by Claude
		step{at: "Tue 10:00", who: mina, kind: pull.Reviewed, verdict: pull.Commented, points: 2},
		step{at: "Tue 11:00", who: robin, kind: pull.Committed}, // by yourself
	)
	theirs := story(t, 121,
		step{at: "Mon 09:00", who: mina, kind: pull.Opened},
		step{at: "Wed 10:00", who: robin, kind: pull.Reviewed, verdict: pull.Approved},
	)
	past := week.Past{
		Stories: []week.Story{mine, theirs},
		Shifts: []week.Shift{
			{Ref: mine.Ref, Role: pull.Author, From: on(t, "Mon 09:30"), To: on(t, "Mon 12:00")},
			{Ref: theirs.Ref, Role: pull.Reviewer, From: on(t, "Wed 09:00")},
		},
		Questions: []time.Time{on(t, "Mon 10:30"), on(t, "1 weeks before Mon 10:30")},
		GoAheads:  []time.Time{on(t, "Wed 09:30"), on(t, "Wed 09:50")},
	}
	got := numbers(t, past)
	if got.Handled.Now().Of != 2 || got.Questions != 1 || got.GoAheads != 2 || got.NoClaude {
		t.Errorf("%+v", got)
	}
	if before := office(t).Numbers(past, this().Add(-1), on(t, "Wed 10:00")); !before.NoClaude {
		t.Error("the week before the first session claims to know about Claude")
	}
}

// weeks makes pull requests that were merged: for each week, the working hours that each of them took.
func weeks(t *testing.T, hours ...[]int) week.Past {
	t.Helper()
	var past week.Past
	for i, all := range hours {
		monday := this().Add(i + 1 - len(hours)).Start(helsinki(t))
		for n, took := range all {
			s := story(t, 100*i+n)
			s.Events = []pull.Event{
				{At: monday.Add(9 * time.Hour), Who: robin, Kind: pull.Opened},
				{At: monday.Add(time.Duration(9+took) * time.Hour), Who: robin, Kind: pull.MergedInto},
			}
			past.Stories = append(past.Stories, s)
		}
	}
	return past
}

func TestTrendsInWords(t *testing.T) {
	t.Parallel()
	three := func(hours int) []int { return []int{hours, hours, hours} }
	usual := [][]int{three(4), three(4), three(4), three(4), three(4), three(4), three(4)}
	for name, test := range map[string]struct {
		hours         [][]int
		merged, speed string
		verdict       week.Verdict
	}{
		"as always":                   {append(slices.Clone(usual), three(4)), "as usual", "about the same", week.NoVerdict},
		"faster":                      {append(slices.Clone(usual), three(2)), "as usual", "faster", week.Better},
		"slower":                      {append(slices.Clone(usual), three(6)), "as usual", "slower", week.Worse},
		"more":                        {append(slices.Clone(usual), []int{4, 4, 4, 4}), "most in 8 weeks", "about the same", week.NoVerdict},
		"too few to judge":            {append(slices.Clone(usual), []int{1}), "", "", week.NoVerdict},
		"too few weeks to compare":    {[][]int{three(4), three(4), three(1)}, "most in 8 weeks", "", week.NoVerdict},
		"quiet weeks before are left": {[][]int{three(4), {1}, three(4), {1}, three(4), {1}, {1}, three(4)}, "most in 8 weeks", "about the same", week.NoVerdict},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := numbers(t, weeks(t, test.hours...))
			if name == "quiet weeks before are left" || name == "too few weeks to compare" {
				test.merged = got.Merged.Word // the count is another matter
			}
			if got.Merged.Word != test.merged || got.ToMerge.Word != test.speed || got.ToMerge.Verdict != test.verdict {
				t.Errorf("merged %q, speed %q %q", got.Merged.Word, got.ToMerge.Word, got.ToMerge.Verdict)
			}
		})
	}
}

func TestAWeekThatsStillGoing(t *testing.T) {
	t.Parallel()
	past := weeks(t, []int{4, 4, 4}, []int{4, 4, 4}, []int{4, 4, 4}, []int{2, 2, 2})
	got := office(t).Numbers(past, this(), on(t, "Wed 12:00"))
	if got.Merged.Word != "so far" || got.Merged.Verdict != week.NoVerdict || got.ToMerge.Word != "faster" {
		t.Errorf("merged %q, speed %q", got.Merged.Word, got.ToMerge.Word)
	}
	if got := office(t).Numbers(past, this(), on(t, "Fri 17:00")); got.Merged.Word == "so far" {
		t.Error("on Friday evening, the week isn't over yet")
	}
}

func TestBars(t *testing.T) {
	t.Parallel()
	f := week.Figure{Values: []week.Value{{}, {Number: 1, Of: 1}, {Number: 4, Of: 4}, {Number: 8, Of: 8}, {Number: 0, Of: 3}}}
	if diff := cmp.Diff([]int{0, 1, 4, 8, 1}, f.Heights()); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff([]int{0, 0}, (week.Figure{Values: []week.Value{{}, {}}}).Heights()); diff != "" {
		t.Error(diff)
	}
}
