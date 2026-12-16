package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/store/query"
)

// form is how snapshots are written. Raise it when board.Item or anything in it changes: a test tells you. Snapshots in
// another form are ignored and read again from GitHub.
const form = 1

// KnownList returns the list as it was last saved.
func (s *Store) KnownList(ctx context.Context) (gather.State, error) {
	at, err := s.queries.Refreshed(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return gather.State{}, nil
	}
	if err != nil {
		return gather.State{}, fmt.Errorf("read when the list was refreshed: %w", err)
	}
	rows, err := s.queries.Snapshots(ctx, form)
	if err != nil {
		return gather.State{}, fmt.Errorf("read the last known list: %w", err)
	}
	state := gather.State{At: moment(at)}
	for _, row := range rows {
		var item board.Item
		if err := json.Unmarshal([]byte(row.Content), &item); err != nil {
			continue // it's only a copy, and GitHub has the original
		}
		state.Snapshots = append(state.Snapshots, gather.Snapshot{Item: item, Mark: row.Mark, Read: moment(row.Read)})
	}
	return state, nil
}

// SaveList replaces the list.
func (s *Store) SaveList(ctx context.Context, state gather.State) error {
	err := s.inTransaction(ctx, func(queries *query.Queries) error {
		keys, err := queries.SnapshotKeys(ctx)
		if err != nil {
			return err
		}
		keep := make(map[string]bool)
		for _, snapshot := range state.Snapshots {
			ref := snapshot.PR.Ref
			keep[ref.Key()] = true
			content, err := json.Marshal(snapshot.Item)
			if err != nil {
				return fmt.Errorf("write %s: %w", ref, err)
			}
			if err := queries.SaveSnapshot(ctx, query.SaveSnapshotParams{
				Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number),
				Form: form, Mark: snapshot.Mark, Read: seconds(snapshot.Read), Content: string(content),
			}); err != nil {
				return err
			}
		}
		for _, key := range keys {
			if ref := (pull.Ref{Owner: key.Owner, Repo: key.Repo, Number: int(key.Number)}); !keep[ref.Key()] {
				if err := queries.DropSnapshot(ctx, query.DropSnapshotParams(key)); err != nil {
					return err
				}
			}
		}
		if state.At.IsZero() {
			return nil
		}
		return queries.SaveRefreshed(ctx, seconds(state.At))
	})
	if err != nil {
		return fmt.Errorf("save the list: %w", err)
	}
	return nil
}
