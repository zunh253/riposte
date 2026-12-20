package demo

import (
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
)

type cast struct{ you, mina, jonas, aiko pull.Person }

func people() cast {
	return cast{
		you:  pull.Person{Login: "robin", Name: "Robin"},
		mina: pull.Person{Login: "mina", Name: "Mina"}, jonas: pull.Person{Login: "jonas", Name: "Jonas"}, aiko: pull.Person{Login: "aiko", Name: "Aiko"},
	}
}

// fill writes the story. Every part of the list has something in it.
func (w *World) fill(now time.Time) {
	p := people()
	ago := func(d time.Duration) time.Time { return now.Add(-d) }
	const hour, day = time.Hour, 24 * time.Hour
	comment := func(by pull.Person, at time.Time) pull.Comment { return pull.Comment{Author: by, Body: "…", At: at} }
	thread := func(resolved bool, comments ...pull.Comment) pull.Thread {
		return pull.Thread{ID: "t", Path: "src/months.ts", Resolved: resolved, Comments: comments}
	}
	review := func(by pull.Person, verdict pull.Verdict, at time.Time) pull.Review {
		return pull.Review{Author: by, Verdict: verdict, At: at}
	}
	checks := func(n int) []pull.Check {
		out := make([]pull.Check, n)
		for i := range out {
			out[i] = pull.Check{Name: "Tests", Result: pull.Passed, Required: true}
		}
		return out
	}
	open := func(repo string, number int, title string, author pull.Person, age time.Duration, commits ...time.Time) pull.PR {
		return pull.PR{
			Ref: pull.Ref{Owner: "acme", Repo: repo, Number: number}, Title: title, State: pull.Open, Me: p.you, Author: author, Pusher: author,
			Opened: ago(age), Commits: commits, PushedAt: append([]time.Time{ago(age)}, commits...)[len(commits)],
			Head: "3f9c2ab", HeadBranch: "work", Base: "main", DefaultBranch: "main", Mergeable: pull.MergeableYes, Status: pull.StatusBlocked,
			Methods: []string{"squash"}, Checks: checks(12),
		}
	}

	tooltips := open("design-kit", 166, "KIT-205 Tooltips for touch screens", p.you, 2*day, ago(26*hour), ago(6*hour))
	tooltips.Status, tooltips.Decision = pull.StatusClean, pull.DecisionApproved
	tooltips.Requests = []pull.Request{{Of: p.mina, At: ago(2*day - hour)}, {Of: p.mina, At: ago(26 * hour)}}
	for i := range 4 {
		tooltips.Threads = append(tooltips.Threads, thread(true, comment(p.mina, ago(30*hour+time.Duration(i)*time.Minute)), comment(p.you, ago(26*hour))))
	}
	tooltips.Threads[0].Comments = append(tooltips.Threads[0].Comments, comment(p.mina, ago(8*hour)), comment(p.you, ago(6*hour)))
	tooltips.Reviews = []pull.Review{review(p.mina, pull.ChangesRequested, ago(29*hour)), review(p.mina, pull.Approved, ago(5*time.Minute))}
	tooltips.Opinions = tooltips.Reviews[1:]

	months := open("web-app", 95, "WEB-311 Mark months held at the floor", p.jonas, 28*hour, ago(3*hour))
	months.Requests = []pull.Request{{Of: p.you, At: ago(27 * hour)}}
	months.Threads = []pull.Thread{
		thread(true, comment(p.you, ago(20*hour))), thread(true, comment(p.you, ago(20*hour))),
		thread(false, comment(p.you, ago(20*hour)), comment(p.jonas, ago(3*hour))), thread(false, comment(p.you, ago(20*hour))),
	}
	months.Reviews = []pull.Review{review(p.you, pull.ChangesRequested, ago(19*hour))}
	months.Opinions = months.Reviews

	limits := open("api", 121, "API-412 Rate limit the export endpoint", p.mina, 4*day)
	limits.Requested, limits.Requests = []pull.Person{p.you}, []pull.Request{{Of: p.you, At: ago(3*day + 2*hour)}}

	forecast := open("api", 117, "API-398 Forecast runs apply in order", p.aiko, 3*day, ago(40*time.Minute))
	forecast.Threads = []pull.Thread{
		thread(true, comment(p.you, ago(5*hour))), thread(false, comment(p.you, ago(5*hour))), thread(false, comment(p.you, ago(5*hour)), comment(p.aiko, ago(35*time.Minute))),
	}
	forecast.Reviews = []pull.Review{review(p.you, pull.ChangesRequested, ago(5*hour))}
	forecast.Opinions = forecast.Reviews

	paint := open("web-app", 88, "WEB-300 Faster first paint", p.you, 2*day, ago(30*hour))
	paint.Threads = []pull.Thread{thread(true, comment(p.aiko, ago(40*hour))), thread(true, comment(p.aiko, ago(40*hour))), thread(true, comment(p.aiko, ago(40*hour)))}
	paint.Reviews = []pull.Review{review(p.aiko, pull.ChangesRequested, ago(39*hour))}
	paint.Opinions = paint.Reviews
	paint.Requested, paint.Requests = []pull.Person{p.aiko}, []pull.Request{{Of: p.aiko, At: ago(29 * hour)}}

	shortcuts := open("web-app", 85, "WEB-287 Keyboard shortcuts", p.you, 2*day)
	shortcuts.Draft = true

	// A package update, which Flèche takes from the review to the merge.
	renovate := pull.Person{Login: "renovate", Bot: true}
	vite := open("web-app", 97, "Update dependency vite to v6.0.3", renovate, 3*hour)
	vite.HeadBranch, vite.Decision = "renovate/vite-6.x", pull.DecisionReviewRequired
	vite.Requested, vite.Requests = []pull.Person{p.you}, []pull.Request{{Of: p.you, At: ago(5 * time.Minute)}}

	cache := open("api", 109, "API-377 Cache the exchange rates", p.you, 2*day, ago(23*hour))
	cache.State, cache.MergedAt, cache.MergedBy = pull.Merged, ago(40*time.Minute), p.you
	cache.Requests = []pull.Request{{Of: p.mina, At: ago(2*day - hour)}, {Of: p.mina, At: ago(23 * hour)}}
	cache.Threads = []pull.Thread{thread(true, comment(p.mina, ago(day)), comment(p.you, ago(23*hour)))}
	cache.Reviews = []pull.Review{review(p.mina, pull.ChangesRequested, ago(day)), review(p.mina, pull.Approved, ago(50*time.Minute))}
	cache.Opinions = cache.Reviews[1:]

	w.prs = []pull.PR{tooltips, months, limits, forecast, paint, shortcuts, vite, cache}
	for _, done := range []struct {
		repo   string
		number int
		title  string
		author pull.Person
		before time.Duration
	}{
		{"web-app", 94, "WEB-305 Remember the chosen columns", p.you, 95 * time.Minute},
		{"design-kit", 165, "KIT-203, KIT-204: Small inputs use the same text size", p.mina, 2 * time.Hour},
		{"web-app", 93, "WEB-301 Open a shared link in the right workspace", p.jonas, 3 * time.Hour},
		{"api", 116, "API-385 Deleting an import removes its drafts", p.aiko, 4 * time.Hour},
		{"design-kit", 164, "KIT-201 Help texts work from the keyboard", p.you, 5 * time.Hour},
		{"api", 115, "API-383 List workspaces without a login record", p.you, 6 * time.Hour},
	} {
		pr := open(done.repo, done.number, done.title, done.author, 2*day)
		pr.State, pr.MergedAt, pr.MergedBy = pull.Merged, ago(done.before), done.author
		w.prs = append(w.prs, pr)
	}

	running := func(pr pull.PR, doing board.Doing, since time.Duration) session.Session {
		return session.Session{Ref: pr.Ref, Role: pr.MyRole(), Tab: "block:demo", Doing: doing, Since: ago(since)}
	}
	w.claude = tui.Claude{
		Sessions: []session.Session{
			running(tooltips, board.Holding, 2*time.Minute), running(months, board.Working, 4*time.Minute), running(forecast, board.Working, 3*time.Minute),
		},
		Holds: []hold.Hold{{
			ID: 1, Ref: tooltips.Ref, Kind: hold.Merge, Head: tooltips.Head, Started: ago(2 * time.Minute),
			Text: "Squash, with the title as the message. Merging deploys to the test site.",
		}},
		Questions: []question.Question{{
			ID: 1, Ref: months.Ref, Role: pull.Reviewer, Text: "Months below 1 day: should the export round them up, or leave them out?",
			Context: "The issue only says \"show every month\", and Mina and Jonas read that differently.",
			Options: []string{"Round them up", "Leave them out"}, Asked: ago(12 * time.Minute),
		}},
	}
}
