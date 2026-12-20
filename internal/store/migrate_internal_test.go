package store

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
)

// Before one session per pull request, two could be open on the same one in different roles. The newest stays.
func TestOneSessionPerPullRequestKeepsTheNewest(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	db, err := sql.Open("sqlite", address(filepath.Join(t.TempDir(), "riposte.db")))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	const before = 7
	if files[before] != "migrations/0008_one_session_per_pull_request.sql" {
		t.Fatalf("the migration is %s now", files[before])
	}
	exec := func(statements string) {
		t.Helper()
		if _, err := db.ExecContext(ctx, statements); err != nil {
			t.Fatal(err)
		}
	}
	for _, file := range files[:before] {
		statements, err := migrations.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		exec(string(statements))
	}
	exec("PRAGMA user_version = 7")
	exec(`INSERT INTO sessions (owner, repo, number, role, claude, started, touched) VALUES
		('acme', 'web-app', 95, 'author', 'a', 100, 160),
		('acme', 'web-app', 95, 'reviewer', 'b', 200, 0),
		('acme', 'api', 7, 'reviewer', 'c', 300, 0)`)

	if err := migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	rows, err := db.QueryContext(ctx, "SELECT claude, ended FROM sessions ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	got := map[string]int64{}
	for rows.Next() {
		var claude string
		var ended int64
		if err := rows.Scan(&claude, &ended); err != nil {
			t.Fatal(err)
		}
		got[claude] = ended
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if got["a"] != 160 || got["b"] != 0 || got["c"] != 0 {
		t.Errorf("got %v", got)
	}
}
