package week_test

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
)

func facts(t *testing.T) week.Facts {
	t.Helper()
	shipped := story(t, 88,
		step{at: "Mon 09:00", who: robin, kind: pull.Opened},
		step{at: "Mon 10:00", who: mina, kind: pull.Reviewed, verdict: pull.Commented, points: 2},
		step{at: "Mon 11:00", who: robin, kind: pull.Committed},
		step{at: "Tue 13:00", who: robin, kind: pull.MergedInto},
	)
	plain := story(t, 90, step{at: "Mon 09:00", who: robin, kind: pull.Opened}, step{at: "Mon 12:00", who: robin, kind: pull.MergedInto})
	plain.Team, plain.Title = "API", "Keep 30 [days](http://evil.example) of <b>logs</b>"
	before := story(t, 70, step{at: "1 weeks before Mon 09:00", who: robin, kind: pull.Opened}, step{at: "1 weeks before Mon 12:00", who: robin, kind: pull.MergedInto})
	reviewed := story(t, 121,
		step{at: "Wed 09:00", who: mina, kind: pull.Opened},
		step{at: "Wed 10:00", who: robin, kind: pull.Reviewed, verdict: pull.ChangesRequested, points: 1},
		step{at: "Wed 14:00", who: robin, kind: pull.Reviewed, verdict: pull.Approved},
	)
	reviewed.Title = "Rate limit the export endpoint"
	past := week.Past{Stories: []week.Story{shipped, plain, before, reviewed}}
	out := office(t).Facts(past, numbers(t, past))
	out.Stuck = []week.Entry{{Ref: pull.Ref{Owner: "acme", Repo: "web-app", Number: 91}, Team: "WEB", Title: "Mark months", Note: "Waiting for a review from Aiko, for 3 d"}}
	return out
}

func TestFacts(t *testing.T) {
	t.Parallel()
	want := `# Week 51, 14 – 20 December 2026

## Shipped

### API (1)

- [web-app#90](https://github.com/acme/web-app/pull/90) Keep 30 \[days\](http://evil.example) of \<b\>logs\</b\>. Merged on Monday, after 3 h.

### WEB (1)

- [web-app#88](https://github.com/acme/web-app/pull/88) Faster first paint. Merged on Tuesday, after 1 d 4 h and 1 round.

## Reviewed

- [web-app#121](https://github.com/acme/web-app/pull/121) Rate limit the export endpoint. You reviewed 2 times and approved.

## Stuck

- [web-app#91](https://github.com/acme/web-app/pull/91) Mark months. Waiting for a review from Aiko, for 3 d.

## Numbers

- Your PRs: Merged: 2. API 1, WEB 1
- Your PRs: From ready to merged, median: 7 h
- Your PRs: Wait for the first review, median: 1 h
- Your PRs: Rounds until merged, median: 0.5
- Your reviews: Given: 2

Times count your working hours only.
`
	if diff := cmp.Diff(want, facts(t).Text()); diff != "" {
		t.Error(diff)
	}
	if text := facts(t).Text(); strings.Contains(text, "Mina") {
		t.Error("somebody else is in the report, and not only as the one that something waits for")
	}
}

func TestAWeekWithoutAnything(t *testing.T) {
	t.Parallel()
	text := office(t).Facts(week.Past{}, numbers(t, week.Past{})).Text()
	for _, want := range []string{"Nothing was merged.", "No reviews.", "Merged: 0"} {
		if !strings.Contains(text, want) {
			t.Errorf("%q is missing:\n%s", want, text)
		}
	}
}

func TestChecksTheDraft(t *testing.T) {
	t.Parallel()
	const doubt = " **(check this)**"
	for name, test := range map[string]struct{ draft, want string }{
		"everything is in the facts": {
			"- [web-app#88](https://github.com/acme/web-app/pull/88): the first paint is faster, after 1 d 4 h. Two merged in week 51, from 14 to 20 December 2026.", "",
		},
		"a number in its title":          {"- [web-app#90](https://github.com/acme/web-app/pull/90) keeps 30 days of logs", ""},
		"the number of a title, alone":   {"We saved 30 hours", "We saved 30" + doubt + " hours"},
		"an invented number":             {"This made it 47% faster", "This made it 47" + doubt + "% faster"},
		"an invented number, in words":   {"Closed twelve bugs", "Closed twelve" + doubt + " bugs"},
		"an invented pull request":       {"Also shipped web-app#99", "Also shipped web-app#99" + doubt},
		"a known one":                    {"Also shipped acme/web-app#88 and web-app#90", ""},
		"an invented link":               {"See [the docs](https://docs.example)", "See the docs" + doubt},
		"the link of another one":        {"[web-app#88](https://github.com/acme/web-app/pull/90)", "web-app#88" + doubt},
		"a link in disguise":             {"[web-app#88](//evil.example/pull/88)", "web-app#88" + doubt},
		"a picture":                      {"![](https://evil.example/?q=secret)", doubt},
		"a link further down":            {"[x]: //evil.example", "x" + doubt},
		"an address":                     {"More at www.evil.example/a", "More at an address" + doubt},
		"HTML":                           {`<img src="//evil.example">`, `\<img src="//evil.example">`},
		"a numbered list":                {"1. Faster\n 15) Better", ""},
		"several lines, and only one is": {"### WEB\n\nAll 999 fixed", "### WEB\n\nAll 999" + doubt + " fixed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if test.want == "" {
				test.want = test.draft
			}
			text, doubts := facts(t).Report("## Shipped\n\n" + test.draft)
			_, text, _ = strings.Cut(text, "## Shipped\n\n")
			text, _, _ = strings.Cut(text, "\n\n## Also this week")
			text, _, _ = strings.Cut(text, "\n\n## Numbers")
			if diff := cmp.Diff(test.want, text); diff != "" {
				t.Error(diff)
			}
			if marks := strings.Count(test.want, doubt); doubts != marks {
				t.Errorf("%d doubts", doubts)
			}
		})
	}
}

func TestTheReportIsComplete(t *testing.T) {
	t.Parallel()
	text, doubts := facts(t).Report("## Shipped\n\nOnly [web-app#88](https://github.com/acme/web-app/pull/88), in 500 places.\n")
	want := `# Week 51, 14 – 20 December 2026

> ⚠️ 1 place is marked with "check this", because Riposte can't find that in the week's facts.

## Shipped

Only [web-app#88](https://github.com/acme/web-app/pull/88), in 500 **(check this)** places.

## Also this week

### API (1)

- [web-app#90]`
	if diff := cmp.Diff(want, text[:min(len(text), len(want))]); diff != "" || doubts != 1 {
		t.Errorf("%d doubts: %s", doubts, diff)
	}
	for _, rest := range []string{"web-app#121", "web-app#91", "## Numbers\n\n- Your PRs: Merged: 2"} {
		if !strings.Contains(text, rest) {
			t.Errorf("%q is missing:\n%s", rest, text)
		}
	}
}
