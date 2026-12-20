package board

import (
	"cmp"
	"slices"
	"time"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
)

// stuckAfter is how many working days somebody or something is waited for until that's worth a mention.
const stuckAfter = 2

// Row is one pull request in the list.
type Row struct {
	Item

	Team   string
	Group  Group
	Reason Reason
	// Sentence says what it waits for.
	Sentence string
	// Since is when it began to wait for that.
	Since   time.Time
	Overdue bool
	// Stuck says that nothing has moved for longer than two working days.
	Stuck bool
	Work  Work
}

// Done is a pull request that was merged today.
type Done struct {
	PR     pull.PR
	Team   string
	Rounds int
	Took   time.Duration
}

// Finished sums up a pull request that was merged.
func Finished(pr pull.PR, team string) Done {
	return Done{PR: pr, Team: team, Rounds: pr.Progress().Round, Took: pr.MergedAt.Sub(pr.Opened)}
}

// Effort says in words what it took: 3 rounds and 2 d.
func (d Done) Effort() string {
	if d.Rounds == 0 {
		return Age(d.Took)
	}
	return count(d.Rounds, "round") + " and " + Age(d.Took)
}

// List is everything that matters to you right now.
type List struct {
	Rows []Row
	Done []Done
}

// Rules are the parts of the configuration that the list depends on.
type Rules struct {
	Teams    Teams
	Calendar week.Calendar
	// RespondWithin is how much working time may pass before something is overdue.
	RespondWithin time.Duration
	// UpdateBots are the accounts besides Renovate and Dependabot whose pull requests are package updates.
	UpdateBots pull.UpdateBots
}

// Arrange decides about each pull request and puts them in order. Work is found by the key of the pull request.
func (r Rules) Arrange(items []Item, work map[string]Work, now time.Time) List {
	var list List
	today := week.DateOf(now.In(r.Calendar.Zone))
	for _, item := range items {
		item.Update = r.UpdateBots.Opened(item.PR)
		team, _ := r.Teams.Of(item.PR.Title, item.PR.Ref.Repository())
		switch item.PR.State {
		case pull.Open:
			list.Rows = append(list.Rows, r.row(item, team.Key, work[item.PR.Ref.Key()], now))
		case pull.Merged:
			if week.DateOf(item.PR.MergedAt.In(r.Calendar.Zone)) == today {
				list.Done = append(list.Done, Finished(item.PR, team.Key))
			}
		case pull.Closed:
		}
	}
	slices.SortFunc(list.Rows, func(a, b Row) int {
		return cmp.Or(cmp.Compare(a.rank(), b.rank()), a.Since.Compare(b.Since), cmp.Compare(a.PR.Ref.Key(), b.PR.Ref.Key()))
	})
	slices.SortFunc(list.Done, func(a, b Done) int { return b.PR.MergedAt.Compare(a.PR.MergedAt) })
	return list
}

func (r Rules) row(item Item, team string, work Work, now time.Time) Row {
	wait := item.wait(work, now)
	row := Row{
		Item: item, Team: team, Work: work,
		Group: wait.reason.Group(), Reason: wait.reason, Sentence: wait.sentence, Since: wait.since,
	}
	waited := r.Calendar.Between(wait.since, now)
	row.Overdue = row.Group == NeedsYou && waited > r.RespondWithin
	row.Stuck = row.Group != WithClaude && row.Reason != ForDraft && waited > stuckAfter*r.Calendar.Day()
	return row
}

// rank is the place of a row before its age counts.
func (r Row) rank() int {
	switch {
	case r.Reason == ForGoAhead:
		return 0
	case r.Group == NeedsYou:
		return 1
	case r.Group == WithClaude:
		return 2
	case r.Reason != ForDraft:
		return 3
	}
	return 4
}

// In returns the rows of a group.
func (l List) In(group Group) []Row {
	var out []Row
	for _, row := range l.Rows {
		if row.Group == group {
			out = append(out, row)
		}
	}
	return out
}

// Of limits the list to one team.
func (l List) Of(team string) List {
	return List{
		Rows: slices.DeleteFunc(slices.Clone(l.Rows), func(r Row) bool { return r.Team != team }),
		Done: slices.DeleteFunc(slices.Clone(l.Done), func(d Done) bool { return d.Team != team }),
	}
}
