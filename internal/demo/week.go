package demo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

// shape is how a week went. Times are working time.
type shape struct {
	merged, reviewed            int
	toMerge, toReview, response time.Duration
	rounds                      int
	questions, goAheads         int
}

// claudesWeeks is for how many weeks Riposte has been there in this world.
const claudesWeeks = 4

// weeks are this one and those before it. The last one stands for everything earlier.
func weeks() []shape {
	const minute, hour = time.Minute, time.Hour
	return []shape{
		{merged: 9, reviewed: 14, toMerge: 11 * hour, toReview: 5 * hour, response: 48 * minute, rounds: 1, questions: 2, goAheads: 4},
		{merged: 8, reviewed: 12, toMerge: 13 * hour, toReview: 4 * hour, response: 55 * minute, rounds: 1, questions: 3, goAheads: 5},
		{merged: 6, reviewed: 13, toMerge: 14 * hour, toReview: 4 * hour, response: 80 * minute, rounds: 2, questions: 5, goAheads: 4},
		{merged: 7, reviewed: 10, toMerge: 14 * hour, toReview: 3 * hour, response: 95 * minute, rounds: 2, questions: 6, goAheads: 3},
		{merged: 4, reviewed: 12, toMerge: 17 * hour, toReview: 4 * hour, response: 2 * hour, rounds: 2},
		{merged: 6, reviewed: 9, toMerge: 18 * hour, toReview: 3 * hour, response: 3 * hour, rounds: 2},
		{merged: 5, reviewed: 11, toMerge: 18 * hour, toReview: 3 * hour, response: 3 * hour, rounds: 3},
		{merged: 4, reviewed: 10, toMerge: 20 * hour, toReview: 3 * hour, response: 4 * hour, rounds: 3},
	}
}

// history makes up a week and the seven before it, as far as they're over.
func (w *World) history(of week.Week, calendar week.Calendar) week.Past {
	var out week.Past
	now := w.now().In(calendar.Zone)
	for back := range 8 {
		one := of.Add(-back)
		ago := int(week.Of(now).Start(time.UTC).Sub(one.Start(time.UTC)) / (7 * 24 * time.Hour))
		is := weeks()[min(ago, len(weeks())-1)]
		add := func(number int, role pull.Role, events ...pull.Event) {
			first, last := events[0].At, events[len(events)-1].At
			if last.After(now) {
				return
			}
			s := story(1000 - 40*ago + number)
			s.Events = events
			out.Stories = append(out.Stories, s)
			if ago < claudesWeeks {
				out.Shifts = append(out.Shifts, week.Shift{Ref: s.Ref, Role: role, From: first, To: last})
			}
		}
		day := func(n int, clock time.Duration) time.Time {
			return one.Start(calendar.Zone).AddDate(0, 0, n%5).Add(clock)
		}
		for n := range is.merged {
			add(n, pull.Author, mine(calendar, is, day(n, time.Duration(10+n%6)*time.Hour))...)
		}
		for n := range is.reviewed {
			add(20+n, pull.Reviewer, theirs(calendar, is, day(n, time.Duration(11+n%5)*time.Hour+10*time.Minute))...)
		}
		for n := range is.questions {
			if at := day(n%3, 10*time.Hour); at.Before(now) {
				out.Questions = append(out.Questions, at)
			}
		}
		for n := range is.goAheads {
			if at := day(n%3, 12*time.Hour); at.Before(now) {
				out.GoAheads = append(out.GoAheads, at)
			}
		}
	}
	return out
}

func story(number int) week.Story {
	places := []struct{ repo, team string }{{"web-app", "WEB"}, {"api", "API"}, {"web-app", "WEB"}, {"design-kit", "KIT"}}
	titles := []string{"Faster first paint", "Retry exports that time out", "Mark months without data", "Tooltips for touch screens", "Keep the filter after a reload"}
	place := places[number%len(places)]
	return week.Story{
		Team: place.team,
		Ref:  pull.Ref{Owner: "acme", Repo: place.repo, Number: number}, Title: titles[number%len(titles)], Me: people().you,
	}
}

// mine is one of your own that was merged at some moment.
func mine(calendar week.Calendar, is shape, merged time.Time) []pull.Event {
	p := people()
	out := []pull.Event{{At: before(calendar, merged, is.toMerge), Who: p.you, Kind: pull.Opened}}
	rest := is.toMerge - is.toReview
	for round := range is.rounds {
		left := rest - time.Duration(round)*rest/4
		out = append(out,
			pull.Event{At: before(calendar, merged, left), Who: p.mina, Kind: pull.Reviewed, Verdict: pull.Commented, Points: 2},
			pull.Event{At: before(calendar, merged, left-rest/8), Who: p.you, Kind: pull.Committed},
		)
	}
	return append(out, pull.Event{At: merged, Who: p.you, Kind: pull.MergedInto})
}

// theirs is one by a teammate that you approved at some moment.
func theirs(calendar week.Calendar, is shape, approved time.Time) []pull.Event {
	p := people()
	asked := before(calendar, approved, is.response)
	return []pull.Event{
		{At: asked.Add(-time.Minute), Who: p.jonas, Kind: pull.Opened},
		{At: asked, Who: p.jonas, Kind: pull.Requested, Subject: p.you},
		{At: approved, Who: p.you, Kind: pull.Reviewed, Verdict: pull.Approved},
	}
}

// before goes back by some working time.
func before(calendar week.Calendar, at time.Time, d time.Duration) time.Time {
	for {
		morning := time.Date(at.Year(), at.Month(), at.Day(), 9, 0, 0, 0, at.Location())
		if have := at.Sub(morning); calendar.Days[at.Weekday()] {
			if have >= d {
				return at.Add(-d)
			}
			d -= have
		}
		at = morning.AddDate(0, 0, -1).Add(8 * time.Hour)
	}
}

// WeekSoFar knows nothing yet, as on the very first start.
func (*World) WeekSoFar(context.Context, week.Week) (week.Numbers, weekly.State, error) {
	return week.Numbers{}, weekly.Unread, nil
}

// Week returns made-up numbers.
func (w *World) Week(_ context.Context, of week.Week) (week.Numbers, error) {
	calendar := Settings(w.now().Location()).Calendar
	return calendar.Numbers(w.history(of, calendar), of, w.now()), nil
}

// Report returns what was written here. It exists only until you leave.
func (w *World) Report(_ context.Context, of week.Week) (weekly.Report, bool, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	report, found := w.reports[of]
	return report, found, nil
}

// WriteReport takes as long as a real one.
func (w *World) WriteReport(ctx context.Context, of week.Week, _ board.List) (weekly.Report, error) {
	select {
	case <-ctx.Done():
		return weekly.Report{}, fmt.Errorf("write the report: %w", ctx.Err())
	case <-time.After(pace / 2):
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.reports[of] = weekly.Report{Week: of, Path: "~/.local/share/riposte/reports/" + of.String() + ".md", Written: w.now()}
	return w.reports[of], nil
}

// Editor has no file to open.
func (*World) Editor(string) ([]string, error) {
	return nil, errors.New("in the real world, the report would open in your editor now")
}
