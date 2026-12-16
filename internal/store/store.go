// Package store keeps what Riposte remembers in one SQLite file, which several of its processes use at once.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/store/query"
)

// Store is an open database.
type Store struct {
	db      *sql.DB
	queries *query.Queries
}

// Open opens the database, and creates or updates it where needed. Only its owner can read it.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := prepare(path); err != nil {
		return nil, fmt.Errorf("prepare the database: %w", err)
	}
	db, err := sql.Open("sqlite", address(path))
	if err != nil {
		return nil, fmt.Errorf("open the database: %w", err)
	}
	// One connection is enough for single, short statements, and it can't block itself.
	db.SetMaxOpenConns(1)
	if err := patiently(ctx, func() error { return migrate(ctx, db) }); err != nil {
		return nil, errors.Join(fmt.Errorf("open the database %s: %w", path, err), db.Close())
	}
	return &Store{db: db, queries: query.New(db)}, nil
}

// patiently tries again while other processes are in the way. SQLite waits by itself for most things, but not for the
// switch to the shared mode, which happens once when several processes create the database together.
func patiently(ctx context.Context, do func() error) error {
	const (
		pause = 20 * time.Millisecond
		tries = 250
	)
	for try := 1; ; try++ {
		err := do()
		if problem, ok := errors.AsType[*sqlite.Error](err); !ok || problem.Code()&0xff != sqlite3.SQLITE_BUSY || try == tries {
			return err
		}
		select {
		case <-ctx.Done():
			return errors.Join(err, ctx.Err())
		case <-time.After(pause):
		}
	}
}

// prepare creates the file before SQLite does, because SQLite would let others read it.
func prepare(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err //nolint:wrapcheck // names the operation and the path, and Open adds the rest
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // G304: the path is the program's own
	if err != nil {
		return err //nolint:wrapcheck // as above
	}
	return errors.Join(file.Chmod(0o600), file.Close())
}

func address(path string) string {
	settings := url.Values{
		"_busy_timeout": {"5000"},
		"_journal_mode": {"WAL"},
		"_synchronous":  {"NORMAL"},
		"_foreign_keys": {"on"},
		// Take the write lock at the start of a transaction. Taking it halfway fails at once when another process has it.
		"_txlock": {"immediate"},
	}
	return (&url.URL{Scheme: "file", Path: path, RawQuery: settings.Encode()}).String()
}

// inTransaction runs several statements as one. Either all of them count or none.
func (s *Store) inTransaction(ctx context.Context, do func(*query.Queries) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // does nothing after a commit
	if err := do(s.queries.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// moment turns Unix seconds into a time. 0 stands for never.
func moment(seconds int64) time.Time {
	if seconds == 0 {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}

func seconds(moment time.Time) int64 {
	if moment.IsZero() {
		return 0
	}
	return moment.Unix()
}

// Version is a number that changes when another process changes the database.
func (s *Store) Version(ctx context.Context) (int64, error) {
	var version int64
	// The answer belongs to a connection. There's only one, see Open.
	if err := s.db.QueryRowContext(ctx, "PRAGMA data_version").Scan(&version); err != nil {
		return 0, fmt.Errorf("look for changes in the database: %w", err)
	}
	return version, nil
}

// Close closes the database.
func (s *Store) Close() error {
	if err := s.db.Close(); err != nil {
		return fmt.Errorf("close the database: %w", err)
	}
	return nil
}

// Seen returns what was already reported to this role, and false if nobody has looked yet.
func (s *Store) Seen(ctx context.Context, ref pull.Ref, role pull.Role) (pull.Seen, bool, error) {
	stored, err := s.queries.Seen(ctx, query.SeenParams{Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number), Role: string(role)})
	if errors.Is(err, sql.ErrNoRows) {
		return pull.Seen{}, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("read what was seen of %s: %w", ref, err)
	}
	var keys []string
	if err := json.Unmarshal([]byte(stored), &keys); err != nil {
		return nil, false, fmt.Errorf("read what was seen of %s: %w", ref, err)
	}
	seen := make(pull.Seen, len(keys))
	for _, key := range keys {
		seen[key] = true
	}
	return seen, true, nil
}

// SaveSeen replaces what was reported to this role. A fact that's gone is forgotten, so it's news when it comes back.
func (s *Store) SaveSeen(ctx context.Context, ref pull.Ref, role pull.Role, seen pull.Seen, now time.Time) error {
	keys, err := json.Marshal(slices.Sorted(maps.Keys(seen)))
	if err != nil {
		return fmt.Errorf("remember what was seen of %s: %w", ref, err)
	}
	if err := s.queries.SaveSeen(ctx, query.SaveSeenParams{
		Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number), Role: string(role), Keys: string(keys), At: now.Unix(),
	}); err != nil {
		return fmt.Errorf("remember what was seen of %s: %w", ref, err)
	}
	return nil
}

// Forget removes what was seen of a pull request in every role.
func (s *Store) Forget(ctx context.Context, ref pull.Ref) error {
	if err := s.queries.ForgetSeen(ctx, query.ForgetSeenParams{Owner: ref.Owner, Repo: ref.Repo, Number: int64(ref.Number)}); err != nil {
		return fmt.Errorf("forget %s: %w", ref, err)
	}
	return nil
}
