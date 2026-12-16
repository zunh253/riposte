// Package gather keeps the list of pull requests fresh, and asks GitHub for no more than that takes.
package gather

import (
	"context"
	"errors"
	"slices"
	"sync"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

const (
	// recheck is after how long details are read again although the overview shows no change. Resolved threads and
	// conflicts, for example, don't show there.
	recheck = 5 * time.Minute
	// rechecks is how many of those fit into one refresh, so that a long list doesn't cost more.
	rechecks = 4
	// atOnce is how many details are read at the same time.
	atOnce = 6
)

// Source reads from GitHub.
type Source interface {
	Overview(ctx context.Context, owners []string, since time.Time) (pull.Overview, error)
	// PullRequestNow doesn't wait for GitHub to work anything out.
	PullRequestNow(ctx context.Context, ref pull.Ref) (pull.PR, error)
}

// Memory keeps the last known list.
type Memory interface {
	KnownList(ctx context.Context) (State, error)
	SaveList(ctx context.Context, state State) error
}

// Snapshot is a pull request as it was at one moment.
type Snapshot struct {
	board.Item
	// Mark is what the overview said then. It's empty if the details have to be read again in any case.
	Mark string
	Read time.Time
}

// State is the whole list at one moment.
type State struct {
	Snapshots []Snapshot
	// At is when it was last complete and fresh. It's zero if it never was.
	At time.Time
	// Budget isn't known for a list from the memory.
	Budget pull.Budget
}

// Items are the pull requests in it.
func (s State) Items() []board.Item {
	out := make([]board.Item, len(s.Snapshots))
	for i, snapshot := range s.Snapshots {
		out[i] = snapshot.Item
	}
	return out
}

func (s State) find(ref pull.Ref) (Snapshot, bool) {
	i := slices.IndexFunc(s.Snapshots, func(snapshot Snapshot) bool { return snapshot.PR.Ref.Same(ref) })
	if i < 0 {
		return Snapshot{}, false
	}
	return s.Snapshots[i], true
}

// Gatherer reads the list.
type Gatherer struct {
	Source Source
	Memory Memory
	// Owners are the people and organizations whose repositories count.
	Owners []string
	// Zone is where you are. What was merged today depends on it.
	Zone *time.Location
	Now  func() time.Time
}

// Refresh brings the list up to date. When something goes wrong, it returns as much as it has, with the error, and the
// time of the last complete list.
func (g Gatherer) Refresh(ctx context.Context, before State) (State, error) {
	now := g.Now()
	year, month, day := now.In(g.Zone).Date()
	overview, err := g.Source.Overview(ctx, g.Owners, time.Date(year, month, day, 0, 0, 0, 0, g.Zone))
	if err != nil {
		return before, err
	}

	outdated := due(before, overview.Glances, now)
	fresh := make([]*Snapshot, len(overview.Glances))
	failures := make([]error, len(overview.Glances))
	var group sync.WaitGroup
	slots := make(chan struct{}, atOnce)
	for i, glance := range overview.Glances {
		old, known := before.find(glance.Ref)
		if !outdated[glance.Ref.Key()] {
			fresh[i] = &old
			continue
		}
		group.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			pr, err := g.Source.PullRequestNow(ctx, glance.Ref)
			switch {
			case err == nil:
				fresh[i] = new(snapshot(pr, glance, old, known, now))
			case errors.Is(err, pull.ErrNotFound): // gone, or you lost access
			default:
				failures[i] = err
				if known {
					fresh[i] = &old
				}
			}
		})
	}
	group.Wait()

	after := State{At: now, Budget: overview.Budget}
	for _, s := range fresh {
		if s != nil {
			after.Snapshots = append(after.Snapshots, *s)
		}
	}
	failure := first(failures)
	if failure != nil {
		after.At = before.At
	}
	return after, errors.Join(failure, g.Memory.SaveList(ctx, after))
}

// first returns one failure, because they usually all have the same reason.
func first(failures []error) error {
	for _, err := range failures {
		if err != nil {
			return err
		}
	}
	return nil
}

// due says which pull requests have to be read: new ones, changed ones, and a few that were last read long ago.
func due(before State, glances []pull.Glance, now time.Time) map[string]bool {
	out := make(map[string]bool)
	var old []Snapshot
	for _, glance := range glances {
		known, ok := before.find(glance.Ref)
		switch {
		case !ok || known.Mark != glance.Mark:
			out[glance.Ref.Key()] = true
		case known.PR.State == pull.Open && now.Sub(known.Read) >= recheck:
			old = append(old, known)
		}
	}
	slices.SortFunc(old, func(a, b Snapshot) int { return a.Read.Compare(b.Read) })
	for _, known := range old[:min(rechecks, len(old))] {
		out[known.PR.Ref.Key()] = true
	}
	return out
}

// snapshot puts together what was read now and what was known before.
func snapshot(pr pull.PR, glance pull.Glance, old Snapshot, known bool, now time.Time) Snapshot {
	out := Snapshot{PR: pr.WithoutTexts(), Requested: glance.Requested, Mark: glance.Mark, Read: now}
	if !pr.MergeabilityKnown() {
		// GitHub is working it out right now. Until then, what it said about the same commit is the best guess.
		out.Mark = ""
		if known && old.PR.Head == pr.Head && old.PR.State == pr.State {
			out.PR.Mergeable, out.PR.Status = old.PR.Mergeable, old.PR.Status
		}
	}
	if out.PR.Mergeable == pull.Conflicting {
		switch {
		case known && old.PR.Mergeable == pull.Conflicting:
			out.Conflict = old.Conflict
		case known:
			out.Conflict = now
		}
	}
	return out
}
