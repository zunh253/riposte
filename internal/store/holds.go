package store

import (
	"context"
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/store/query"
)

// StartHold opens a hold. One that's still open for the same pull request ends, because the newest session knows best.
func (s *Store) StartHold(ctx context.Context, h hold.Hold) (int64, error) {
	fail := func(err error) (int64, error) { return 0, fmt.Errorf("hold %s: %w", h.Ref, err) }
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fail(err)
	}
	defer func() { _ = tx.Rollback() }() // does nothing after a commit

	queries, now := s.queries.WithTx(tx), h.Started.Unix()
	if err := queries.ReplaceHold(ctx, query.ReplaceHoldParams{Ended: now, Owner: h.Ref.Owner, Repo: h.Ref.Repo, Number: int64(h.Ref.Number)}); err != nil {
		return fail(err)
	}
	id, err := queries.StartHold(ctx, query.StartHoldParams{
		Owner: h.Ref.Owner, Repo: h.Ref.Repo, Number: int64(h.Ref.Number), Kind: string(h.Kind), Head: h.Head, Text: h.Text, Started: now, Renewed: now,
	})
	if err != nil {
		return fail(err)
	}
	if err := tx.Commit(); err != nil {
		return fail(err)
	}
	return id, nil
}

// Hold returns one hold, open or not.
func (s *Store) Hold(ctx context.Context, id int64) (hold.Hold, error) {
	row, err := s.queries.Hold(ctx, id)
	if err != nil {
		return hold.Hold{}, fmt.Errorf("read the hold: %w", err)
	}
	return toHold(row), nil
}

// RenewHold shows that somebody still waits for the decision.
func (s *Store) RenewHold(ctx context.Context, id int64, now time.Time) error {
	if err := s.queries.RenewHold(ctx, query.RenewHoldParams{Renewed: now.Unix(), ID: id}); err != nil {
		return fmt.Errorf("renew the hold: %w", err)
	}
	return nil
}

// Decide passes your decision on. It fails with hold.ErrEnded when nobody waits for it any more.
func (s *Store) Decide(ctx context.Context, id int64, decision hold.Decision, note string, now time.Time) error {
	changed, err := s.queries.DecideHold(ctx, query.DecideHoldParams{
		Decision: string(decision), Note: note, Decided: now.Unix(), ID: id, Renewed: now.Add(-hold.MaxSilence).Unix(),
	})
	if err != nil {
		return fmt.Errorf("pass the decision on: %w", err)
	}
	if changed == 0 {
		return hold.ErrEnded
	}
	return nil
}

// EndHold closes a hold. Only the first end counts.
func (s *Store) EndHold(ctx context.Context, id int64, outcome hold.Outcome, now time.Time) error {
	if err := s.queries.EndHold(ctx, query.EndHoldParams{Outcome: string(outcome), Ended: now.Unix(), ID: id}); err != nil {
		return fmt.Errorf("end the hold: %w", err)
	}
	return nil
}

// OpenHolds returns everything that waits for a decision, the oldest first. A hold whose process died isn't among them.
func (s *Store) OpenHolds(ctx context.Context, now time.Time) ([]hold.Hold, error) {
	rows, err := s.queries.OpenHolds(ctx, now.Add(-hold.MaxSilence).Unix())
	if err != nil {
		return nil, fmt.Errorf("read the open holds: %w", err)
	}
	return toHolds(rows), nil
}

// HoldsOf returns every hold that a pull request ever had, in the order of time.
func (s *Store) HoldsOf(ctx context.Context, ref pull.Ref) ([]hold.Hold, error) {
	rows, err := s.queries.HoldsOf(ctx, query.HoldsOfParams{Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number)})
	if err != nil {
		return nil, fmt.Errorf("read the holds of %s: %w", ref, err)
	}
	return toHolds(rows), nil
}

func toHolds(rows []query.Hold) []hold.Hold {
	out := make([]hold.Hold, 0, len(rows))
	for _, row := range rows {
		out = append(out, toHold(row))
	}
	return out
}

func toHold(row query.Hold) hold.Hold {
	return hold.Hold{
		ID: row.ID, Ref: pull.Ref{Owner: row.Owner, Repo: row.Repo, Number: int(row.Number)}, Kind: hold.Kind(row.Kind), Head: row.Head, Text: row.Text,
		Started: moment(row.Started), Renewed: moment(row.Renewed),
		Decision: hold.Decision(row.Decision), Note: row.Note, Decided: moment(row.Decided),
		Outcome: hold.Outcome(row.Outcome), Ended: moment(row.Ended),
	}
}

// moment turns Unix seconds into a time. 0 stands for never.
func moment(seconds int64) time.Time {
	if seconds == 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}
