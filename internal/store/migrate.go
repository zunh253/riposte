package store

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
)

//go:embed migrations/*.sql
var migrations embed.FS

// errNewer protects data that this version doesn't understand.
var errNewer = errors.New("a newer version of Riposte has changed it: update this one")

// migrate brings the database to the newest form. The files run in the order of their names, each exactly once.
func migrate(ctx context.Context, db *sql.DB) error {
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("find the migrations: %w", err)
	}
	var done int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&done); err != nil {
		return fmt.Errorf("read the version: %w", err)
	}
	switch {
	case done == len(files):
		return nil
	case done > len(files):
		return errNewer
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start the update: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // does nothing after a commit

	// Another process may have done it while this one waited for the lock.
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&done); err != nil {
		return fmt.Errorf("read the version: %w", err)
	}
	for i := done; i < len(files); i++ {
		statements, err := migrations.ReadFile(files[i])
		if err != nil {
			return fmt.Errorf("read %s: %w", files[i], err)
		}
		if _, err := tx.ExecContext(ctx, string(statements)); err != nil {
			return fmt.Errorf("run %s: %w", files[i], err)
		}
	}
	// PRAGMA takes no parameters. The value is a number from this program.
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", max(done, len(files)))); err != nil {
		return fmt.Errorf("write the version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("finish the update: %w", err)
	}
	return nil
}
