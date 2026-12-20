package board_test

import (
	"slices"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
)

var (
	you   = pull.Person{Login: "you", Name: "Robin Example"}
	mina  = pull.Person{Login: "mina", Name: "Mina Example"}
	jonas = pull.Person{Login: "jonas", Name: "Jonas"}
	robot = pull.Person{Login: "helper", Bot: true}
	// renovate opens package updates.
	renovate = pull.Person{Login: "renovate", Bot: true}

	// noon is a Wednesday.
	noon = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
)

func ago(d time.Duration) time.Time { return noon.Add(-d) }

// change describes one thing that makes a pull request different from a plain one.
type change func(*board.Item)

// plain is open since two days, with green checks and no reviews.
func plain(number int, author pull.Person, changes ...change) board.Item {
	item := board.Item{PR: pull.PR{
		Ref: pull.Ref{Owner: "acme", Repo: "web-app", Number: number}, Title: "WEB-311 Mark months", State: pull.Open,
		Me: you, Author: author, Pusher: author, Opened: ago(48 * time.Hour), PushedAt: ago(47 * time.Hour), Commits: []time.Time{ago(47 * time.Hour)},
		Head: "3f9c2ab", Base: "main", Mergeable: pull.MergeableYes, Status: pull.StatusBlocked,
		Checks: []pull.Check{{Name: "Tests", Result: pull.Passed, Required: true}},
	}}
	for _, apply := range changes {
		apply(&item)
	}
	return item
}

func comment(by pull.Person, at time.Time) pull.Comment {
	return pull.Comment{Author: by, Body: "Hm", At: at}
}

func thread(resolved bool, comments ...pull.Comment) change {
	return func(i *board.Item) {
		i.PR.Threads = append(i.PR.Threads, pull.Thread{ID: "t", Path: "a.go", Resolved: resolved, Comments: comments})
	}
}

func remark(by pull.Person, at time.Time) change {
	return func(i *board.Item) { i.PR.Comments = append(i.PR.Comments, comment(by, at)) }
}

// reviewed adds a review, which becomes the person's opinion if it's a verdict.
func reviewed(by pull.Person, verdict pull.Verdict, body string, at time.Time) change {
	return func(i *board.Item) {
		review := pull.Review{Author: by, Verdict: verdict, Body: body, At: at}
		i.PR.Reviews = append(i.PR.Reviews, review)
		if verdict == pull.Commented {
			return
		}
		i.PR.Opinions = slices.DeleteFunc(i.PR.Opinions, func(r pull.Review) bool { return r.Author == by })
		i.PR.Opinions = append(i.PR.Opinions, review)
	}
}

func asked(who pull.Person, at time.Time) change {
	return func(i *board.Item) {
		i.PR.Requested = append(i.PR.Requested, who)
		i.PR.Requests = append(i.PR.Requests, pull.Request{Of: who, At: at})
		i.Requested = i.Requested || who == you
	}
}

func pushed(at time.Time) change {
	return func(i *board.Item) { i.PR.PushedAt, i.PR.Commits = at, append(i.PR.Commits, at) }
}

func check(name string, result pull.CheckResult, required bool) change {
	return func(i *board.Item) {
		i.PR.Checks = append(i.PR.Checks, pull.Check{Name: name, Result: result, Required: required})
	}
}

func status(status pull.MergeStatus) change {
	return func(i *board.Item) { i.PR.Status = status }
}

func draft(i *board.Item) { i.PR.Draft = true }

func conflicting(i *board.Item) { i.PR.Mergeable, i.PR.Status = pull.Conflicting, pull.StatusDirty }

func merged(at time.Time) change {
	return func(i *board.Item) { i.PR.State, i.PR.MergedAt = pull.Merged, at }
}

func titled(title string) change {
	return func(i *board.Item) { i.PR.Title = title }
}

// rules are nine to five on weekdays, and eight hours to respond.
func rules() board.Rules {
	hours := week.Span{From: week.Clock(9 * time.Hour), To: week.Clock(17 * time.Hour)}
	days := map[time.Weekday]bool{}
	for day := time.Monday; day <= time.Friday; day++ {
		days[day] = true
	}
	return board.Rules{
		Teams:         board.Teams{{Key: "WEB"}, {Key: "API"}},
		Calendar:      week.Calendar{Days: days, Hours: hours, Zone: time.UTC},
		RespondWithin: 8 * time.Hour,
	}
}
