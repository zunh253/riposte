package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/store/query"
)

// Sessions returns every link to a session that hasn't ended, the oldest first.
func (s *Store) Sessions(ctx context.Context) ([]session.Link, error) {
	rows, err := s.queries.OpenSessions(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the sessions: %w", err)
	}
	var out []session.Link
	for _, row := range rows {
		out = append(out, toLink(row))
	}
	return out, nil
}

// LinkSession notes that a session works on a pull request. It's called from inside the session, by every command. A
// different session on the same pull request ends, because the newest one knows best. So does the same session in
// another role, because the role says what it does.
func (s *Store) LinkSession(ctx context.Context, link session.Link) error {
	err := s.inTransaction(ctx, func(queries *query.Queries) error {
		row, err := queries.OpenSession(ctx, openSession(link))
		switch {
		case errors.Is(err, sql.ErrNoRows):
		case err != nil:
			return err
		case sameSession(row.Claude, link.Claude) && row.Role == string(link.Role):
			if link.Tab == "" {
				link.Tab = row.Tab
			}
			return queries.UpdateSession(ctx, query.UpdateSessionParams{Claude: link.Claude, Tab: link.Tab, Touched: seconds(link.Touched), ID: row.ID})
		default:
			if err := queries.EndSession(ctx, query.EndSessionParams{Ended: seconds(link.Touched), ID: row.ID}); err != nil {
				return err
			}
		}
		_, err = queries.StartSession(ctx, startSession(link))
		return err
	})
	if err != nil {
		return fmt.Errorf("link the session to %s: %w", link.Ref, err)
	}
	return nil
}

// ClaimSession adds a link for a session that's about to start. It returns false when there's one already.
func (s *Store) ClaimSession(ctx context.Context, link session.Link) (id int64, ours bool, err error) {
	err = s.inTransaction(ctx, func(queries *query.Queries) error {
		_, err := queries.OpenSession(ctx, openSession(link))
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		id, err = queries.StartSession(ctx, startSession(link))
		ours = err == nil
		return err
	})
	if err != nil {
		return 0, false, fmt.Errorf("start a session for %s: %w", link.Ref, err)
	}
	return id, ours, nil
}

// UpdateSession writes where a session is and when it was last heard of.
func (s *Store) UpdateSession(ctx context.Context, link session.Link) error {
	if err := s.queries.UpdateSession(ctx, query.UpdateSessionParams{Claude: link.Claude, Tab: link.Tab, Touched: seconds(link.Touched), ID: link.ID}); err != nil {
		return fmt.Errorf("update the session of %s: %w", link.Ref, err)
	}
	return nil
}

// NoteSession remembers what a session is doing, and since when.
func (s *Store) NoteSession(ctx context.Context, link session.Link) error {
	if err := s.queries.NoteSession(ctx, query.NoteSessionParams{Doing: string(link.Doing), Since: seconds(link.Since), ID: link.ID}); err != nil {
		return fmt.Errorf("remember what the session of %s is doing: %w", link.Ref, err)
	}
	return nil
}

// EndSession ends one link.
func (s *Store) EndSession(ctx context.Context, id int64, now time.Time) error {
	if err := s.queries.EndSession(ctx, query.EndSessionParams{Ended: seconds(now), ID: id}); err != nil {
		return fmt.Errorf("end the session: %w", err)
	}
	return nil
}

// UnlinkSession ends the links between one session and a pull request, in every role.
func (s *Store) UnlinkSession(ctx context.Context, ref pull.Ref, claude string, now time.Time) error {
	if err := s.queries.EndSessionsOf(ctx, query.EndSessionsOfParams{
		Ended: seconds(now), Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number), Claude: claude,
	}); err != nil {
		return fmt.Errorf("end the session of %s: %w", ref, err)
	}
	return nil
}

// sameSession compares two IDs, of which one may only be the start. That's all a new background session tells.
func sameSession(a, b string) bool { return strings.HasPrefix(a, b) || strings.HasPrefix(b, a) }

func openSession(link session.Link) query.OpenSessionParams {
	return query.OpenSessionParams{Owner: link.Ref.Owner, Repo: link.Ref.Repo, Number: int64(link.Ref.Number)}
}

func startSession(link session.Link) query.StartSessionParams {
	return query.StartSessionParams{
		Owner: link.Ref.Owner, Repo: link.Ref.Repo, Number: int64(link.Ref.Number), Role: string(link.Role),
		Claude: link.Claude, Tab: link.Tab, Started: seconds(link.Started), Touched: seconds(link.Touched),
	}
}

func toLink(row query.Session) session.Link {
	return session.Link{
		ID: row.ID, Ref: pull.Ref{Owner: row.Owner, Repo: row.Repo, Number: int(row.Number)}, Role: pull.Role(row.Role),
		Claude: row.Claude, Tab: row.Tab, Started: moment(row.Started), Touched: moment(row.Touched),
		Doing: board.Doing(row.Doing), Since: moment(row.Since),
	}
}
