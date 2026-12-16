package board

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"github.com/zunh253/riposte/internal/pull"
)

// Mark is the kind of a moment.
type Mark string

// The marks.
const (
	Began    Mark = "began"
	Asked    Mark = "asked"
	Changed  Mark = "changed"
	Talked   Mark = "talked"
	Looked   Mark = "looked"
	Agreed   Mark = "agreed"
	Objected Mark = "objected"
	Merged   Mark = "merged"
	Claude   Mark = "claude"
)

// Moment is one line in the short history of a pull request.
type Moment struct {
	At   time.Time
	Mark Mark
	Text string
}

// together is how close moments of the same kind and person have to be to count as one.
const together = 15 * time.Minute

// fact is something that happened, before facts that belong together become one moment.
type fact struct {
	at   time.Time
	mark Mark
	who  pull.Person
	// n counts points in a review.
	n int
	// whom is who was asked for a review.
	whom pull.Person
}

// Story is the history of a pull request in short, the oldest first. Everything in it comes from what's known already.
func Story(p pull.PR) []Moment {
	var facts []fact
	add := func(f fact) {
		if !f.at.IsZero() && !f.who.Bot {
			facts = append(facts, f)
		}
	}
	add(fact{at: p.Opened, mark: Began, who: p.Author})
	for _, request := range p.Requests {
		add(fact{at: request.At, mark: Asked, who: p.Author, whom: request.Of})
	}
	for _, at := range p.Commits {
		if at.After(p.Opened) {
			add(fact{at: at, mark: Changed, who: p.Author})
		}
	}
	for _, comment := range p.Comments {
		add(fact{at: comment.At, mark: Talked, who: comment.Author})
	}
	for _, thread := range p.Threads {
		for _, reply := range thread.Comments[1:] {
			add(fact{at: reply.At, mark: Talked, who: reply.Author})
		}
	}
	for i, review := range p.Reviews {
		if mark, points := looked(p, i); mark != "" {
			add(fact{at: review.At, mark: mark, who: review.Author, n: points})
		}
	}
	if p.State == pull.Merged {
		add(fact{at: p.MergedAt, mark: Merged, who: p.MergedBy})
	}

	slices.SortStableFunc(facts, func(a, b fact) int { return cmp.Or(a.at.Compare(b.at), cmp.Compare(a.who.Login, b.who.Login)) })
	var out []Moment
	for i := 0; i < len(facts); {
		group := facts[i : i+1]
		for i+len(group) < len(facts) && facts[i+len(group)].belongsTo(group[len(group)-1]) {
			group = facts[i : i+len(group)+1]
		}
		last := group[len(group)-1]
		out = append(out, Moment{At: last.at, Mark: last.mark, Text: tell(group, p.Me)})
		i += len(group)
	}
	return out
}

// looked says what a review was, and how many points it raised. It's empty for a review that only wraps a reply.
func looked(p pull.PR, i int) (mark Mark, points int) {
	review := p.Reviews[i]
	var previous time.Time
	for _, earlier := range p.Reviews[:i] {
		if earlier.Author.Login == review.Author.Login {
			previous = later(previous, earlier.At)
		}
	}
	for _, thread := range p.Threads {
		first := thread.Comments[0]
		if first.Author.Login == review.Author.Login && first.At.After(previous) && !first.At.After(review.At) {
			points++
		}
	}
	switch review.Verdict {
	case pull.Approved:
		return Agreed, points
	case pull.ChangesRequested:
		return Objected, points
	case pull.Commented, pull.Dismissed:
		if points > 0 || review.Body != "" {
			return Looked, points
		}
	case pull.Pending:
	}
	return "", 0
}

func (f fact) belongsTo(previous fact) bool {
	return f.mark == previous.mark && f.who.Login == previous.who.Login && f.at.Sub(previous.at) < together && f.mark != Agreed && f.mark != Objected
}

func tell(group []fact, me pull.Person) string {
	last := group[len(group)-1]
	who := last.who.Short()
	if last.who.Login == me.Login {
		who = "You"
	}
	points := 0
	for _, f := range group {
		points += f.n
	}
	with := ""
	if points > 0 {
		with = ", " + count(points, "point")
	}
	switch last.mark {
	case Began:
		return who + " opened it"
	case Asked:
		var whom []pull.Person
		for _, f := range group {
			if f.whom.Login == me.Login {
				f.whom = pull.Person{Login: "you"}
			}
			if !slices.Contains(whom, f.whom) {
				whom = append(whom, f.whom)
			}
		}
		return who + " asked " + names(whom) + " for a review"
	case Changed:
		return who + " pushed " + count(len(group), "commit")
	case Talked:
		if len(group) > 1 {
			return fmt.Sprintf("%s commented %d times", who, len(group))
		}
		return who + " commented"
	case Looked:
		return who + " reviewed" + with
	case Agreed:
		return who + " approved" + with
	case Objected:
		return who + " requested changes" + with
	case Merged:
		return who + " merged it"
	case Claude:
	}
	return ""
}
