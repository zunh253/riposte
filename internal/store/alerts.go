package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/store/query"
)

// openFor is how long after its last sign of life a dashboard still counts as open.
const openFor = 75 * time.Second

// Announced returns what you've been told of.
func (s *Store) Announced(ctx context.Context) (alert.Known, error) {
	rows, err := s.queries.Announced(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the alerts: %w", err)
	}
	return known(rows), nil
}

func known(rows []query.AnnouncedRow) alert.Known {
	out := make(alert.Known, len(rows))
	for _, row := range rows {
		out[row.ID] = alert.State{Looked: row.Looked != 0}
	}
	return out
}

// Announce remembers what you've been told of, and forgets everything else. It returns the reasons that weren't there yet.
// When two dashboards are open, only one of them gets each.
func (s *Store) Announce(ctx context.Context, now alert.Known, at time.Time) (first map[string]bool, err error) {
	err = s.inTransaction(ctx, func(queries *query.Queries) error {
		first = map[string]bool{}
		rows, err := queries.Announced(ctx)
		if err != nil {
			return err
		}
		before := known(rows)
		for id := range before {
			if _, still := now[id]; !still {
				if err := queries.ForgetAnnounced(ctx, id); err != nil {
					return err
				}
			}
		}
		for id, state := range now {
			old, told := before[id]
			switch {
			case !told:
				var looked int64
				if state.Looked {
					looked = 1
				}
				added, err := queries.Announce(ctx, query.AnnounceParams{ID: id, At: seconds(at), Looked: looked})
				if err != nil {
					return err
				}
				first[id] = added > 0
			case state.Looked && !old.Looked:
				if err := queries.LookedAt(ctx, id); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("save the alerts: %w", err)
	}
	return first, nil
}

// DashboardHere is the sign of life of an open dashboard.
func (s *Store) DashboardHere(ctx context.Context, now time.Time) error {
	return s.saveDashboard(ctx, seconds(now))
}

// DashboardGone says that it was closed.
func (s *Store) DashboardGone(ctx context.Context) error { return s.saveDashboard(ctx, 0) }

func (s *Store) saveDashboard(ctx context.Context, seen int64) error {
	if err := s.queries.SaveDashboardSeen(ctx, seen); err != nil {
		return fmt.Errorf("save that the dashboard is open: %w", err)
	}
	return nil
}

// DashboardOpen reports whether a dashboard is open, which tells you what happens.
func (s *Store) DashboardOpen(ctx context.Context, now time.Time) (bool, error) {
	seen, err := s.queries.DashboardSeen(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find out whether the dashboard is open: %w", err)
	}
	return now.Sub(moment(seen)) < openFor, nil
}
