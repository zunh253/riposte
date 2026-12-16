// Package weekly knows what happened in past weeks, and writes the report about one.
package weekly

import (
	"context"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
)

const (
	// before is how many weeks the trend shows, apart from the week itself.
	before = 7
	// piece is how much of the past one question to GitHub is about. Several small ones are faster than a big one.
	piece = 3 * 24 * time.Hour
	// atOnce is how many of them are asked at the same time.
	atOnce = 6
	// overlap makes up for the moment that GitHub's search needs to notice something.
	overlap = 10 * time.Minute
	// recent is how old the newest answer may be until it's worth asking again.
	recent = time.Minute
	// aging is how much may be missing at the end while the rest is still worth a look.
	aging = 24 * time.Hour
	// Back is how many weeks you can go back.
	Back = 44
	// keep is for how long the past is remembered. It covers the trend of the earliest week that you can go back to.
	keep = (Back + before + 1) * 7 * 24 * time.Hour
)

// Source reads the past from GitHub.
type Source interface {
	// Past returns what happened on your pull requests and on those that you reviewed, if they changed in this time.
	Past(ctx context.Context, owners []string, from, to time.Time) ([]pull.Timeline, error)
}

// Known is the time that the memory knows everything about.
type Known struct{ From, To time.Time }

// Record is what the memory has.
type Record struct {
	Known     Known
	Stories   []pull.Timeline
	Shifts    []week.Shift
	Questions []time.Time
	GoAheads  []time.Time
}

// Memory keeps the past, so that GitHub is asked about each part of it only once.
type Memory interface {
	// PastKnown says what's there for exactly these owners.
	PastKnown(ctx context.Context, owners []string) (Known, error)
	Past(ctx context.Context, since time.Time) (Record, error)
	// SavePast adds stories. What's older than forget goes.
	SavePast(ctx context.Context, owners []string, stories []pull.Timeline, known Known, forget time.Time) error

	Reports(ctx context.Context, w week.Week) ([]Report, error)
	SaveReport(ctx context.Context, report Report) error
}

// Reader gets the numbers of a week.
type Reader struct {
	Source Source
	Memory Memory
	// Owners are the people and organizations whose repositories count.
	Owners   []string
	Teams    board.Teams
	Calendar week.Calendar
	Now      func() time.Time
}

// State says how much the memory has about a week.
type State int

// The states. Unread means that the numbers would be wrong, and Aging that only the last hours may be missing.
const (
	Unread State = iota
	Aging
	Current
)

// Numbers returns what the memory has about a week, and how much that is.
func (r Reader) Numbers(ctx context.Context, w week.Week) (week.Numbers, State, error) {
	known, err := r.Memory.PastKnown(ctx, r.Owners)
	if err != nil {
		return week.Numbers{}, Unread, err
	}
	past, err := r.past(ctx, w)
	if err != nil {
		return week.Numbers{}, Unread, err
	}
	from, to := r.span(w)
	state := Current
	switch missing := to.Sub(known.To); {
	case known.To.IsZero(), known.From.After(from), missing > aging:
		state = Unread
	case missing > 0:
		state = Aging
	}
	return r.Calendar.Numbers(past, w, r.Now()), state, nil
}

// Read asks GitHub about whatever the memory doesn't have yet, and returns the numbers.
func (r Reader) Read(ctx context.Context, w week.Week) (week.Numbers, error) {
	if err := r.complete(ctx, w); err != nil {
		return week.Numbers{}, err
	}
	n, _, err := r.Numbers(ctx, w)
	return n, err
}

// span is the time that the numbers of a week are made from.
func (r Reader) span(w week.Week) (from, to time.Time) {
	from, to = w.Add(-before).Start(r.Calendar.Zone), w.End(r.Calendar.Zone)
	if now := r.Now().Add(-recent); now.Before(to) {
		to = now
	}
	return from, to
}

func (r Reader) past(ctx context.Context, w week.Week) (week.Past, error) {
	from, _ := r.span(w)
	record, err := r.Memory.Past(ctx, from)
	if err != nil {
		return week.Past{}, err
	}
	out := week.Past{Shifts: record.Shifts, Questions: record.Questions, GoAheads: record.GoAheads}
	for _, timeline := range record.Stories {
		if len(r.Owners) > 0 && !slices.ContainsFunc(r.Owners, func(owner string) bool { return strings.EqualFold(owner, timeline.Ref.Owner) }) {
			continue
		}
		team, _ := r.Teams.Of(timeline.Title, timeline.Ref.Repository())
		timeline.Title = board.Headline(timeline.Title, team.Key)
		out.Stories = append(out.Stories, week.Story{Timeline: timeline, Team: team.Key})
	}
	return out, nil
}

// complete makes sure that the memory has everything from the beginning of the trend until now. A pull request is found by
// when it last changed. So it takes everything that changed since, and not only what changed in these weeks.
func (r Reader) complete(ctx context.Context, w week.Week) error {
	known, err := r.Memory.PastKnown(ctx, r.Owners)
	if err != nil {
		return err
	}
	from, _ := r.span(w)
	now := r.Now()
	var missing []Known
	switch {
	case known.To.IsZero():
		known = Known{from, now}
		missing = pieces(from, now)
	default:
		if from.Before(known.From) {
			missing = pieces(from, known.From)
			known.From = from
		}
		if now.Sub(known.To) > recent {
			missing = append(missing, pieces(known.To.Add(-overlap), now)...)
			known.To = now
		}
	}
	if len(missing) == 0 {
		return nil
	}

	ctx, stop := context.WithCancel(ctx)
	defer stop()
	found, failures := make([][]pull.Timeline, len(missing)), make([]error, len(missing))
	slots := make(chan struct{}, atOnce)
	var group sync.WaitGroup
	for i, part := range missing {
		group.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			if ctx.Err() != nil {
				return
			}
			if found[i], failures[i] = r.Source.Past(ctx, r.Owners, part.From, part.To); failures[i] != nil {
				stop() // the others would only cost requests
			}
		})
	}
	group.Wait()
	if err := reason(failures); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err //nolint:wrapcheck // it only says that you left
	}
	return r.Memory.SavePast(ctx, r.Owners, slices.Concat(found...), known, now.Add(-keep))
}

// reason returns the first failure that isn't just a consequence of another one.
func reason(failures []error) error {
	var out error
	for _, err := range failures {
		if err != nil && (out == nil || isStopped(out)) {
			out = err
		}
	}
	return out
}

func pieces(from, to time.Time) []Known {
	var out []Known
	for from.Before(to) {
		end := from.Add(piece)
		if end.After(to) {
			end = to
		}
		out = append(out, Known{from, end})
		from = end
	}
	return out
}
