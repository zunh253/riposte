package store_test

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/store"
)

var (
	ref  = pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}
	noon = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
)

func open(t *testing.T, path string) *store.Store {
	t.Helper()
	s, err := store.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func TestSeenSurvivesARestart(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "new folder", "riposte.db")
	first := open(t, path)
	if _, looked, err := first.Seen(t.Context(), ref, pull.Author); looked || err != nil {
		t.Errorf("before the first look: %v, %v", looked, err)
	}
	want := pull.Seen{"head:3f9c2ab": true, "inline:7": true}
	for _, seen := range []pull.Seen{{"old": true}, want} {
		if err := first.SaveSeen(t.Context(), ref, pull.Author, seen, noon); err != nil {
			t.Fatal(err)
		}
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}

	second := open(t, path)
	got, looked, err := second.Seen(t.Context(), pull.Ref{Owner: "Acme", Repo: "Web-App", Number: 95}, pull.Author)
	if err != nil || !looked {
		t.Fatalf("%v, %v", looked, err)
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
	if _, looked, _ := second.Seen(t.Context(), ref, pull.Reviewer); looked {
		t.Error("the other role has not looked yet")
	}
}

func TestNothingSeenIsNotTheSameAsNeverLooked(t *testing.T) {
	t.Parallel()
	s := open(t, filepath.Join(t.TempDir(), "riposte.db"))
	if err := s.SaveSeen(t.Context(), ref, pull.Author, pull.Seen{}, noon); err != nil {
		t.Fatal(err)
	}
	if seen, looked, err := s.Seen(t.Context(), ref, pull.Author); err != nil || !looked || len(seen) != 0 {
		t.Errorf("got %v, %v, %v", seen, looked, err)
	}
}

func TestVersionShowsChangesByOthers(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "riposte.db")
	mine, other := open(t, path), open(t, path)
	version := func() int64 {
		t.Helper()
		got, err := mine.Version(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	save := func(s *store.Store, seen string) {
		t.Helper()
		if err := s.SaveSeen(t.Context(), ref, pull.Author, pull.Seen{seen: true}, noon); err != nil {
			t.Fatal(err)
		}
	}
	before := version()
	save(mine, "a")
	if version() != before {
		t.Error("my own change isn't news to me")
	}
	save(other, "b")
	if version() == before {
		t.Error("the other's change went unnoticed")
	}
}

func TestForget(t *testing.T) {
	t.Parallel()
	s := open(t, filepath.Join(t.TempDir(), "riposte.db"))
	other := pull.Ref{Owner: "acme", Repo: "web-app", Number: 96}
	for _, r := range []pull.Ref{ref, other} {
		for _, role := range []pull.Role{pull.Author, pull.Reviewer} {
			if err := s.SaveSeen(t.Context(), r, role, pull.Seen{"x": true}, noon); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := s.Forget(t.Context(), ref); err != nil {
		t.Fatal(err)
	}
	for _, role := range []pull.Role{pull.Author, pull.Reviewer} {
		if _, looked, _ := s.Seen(t.Context(), ref, role); looked {
			t.Errorf("%s is still remembered", role)
		}
		if _, looked, _ := s.Seen(t.Context(), other, role); !looked {
			t.Errorf("%s of another pull request was forgotten", role)
		}
	}
}

// Every skill and the dashboard are programs of their own, so all of them may start and write at the same time.
func TestManyAtOnce(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "riposte.db")
	var group sync.WaitGroup
	problems := make(chan error, 200)
	for i := range 12 {
		group.Go(func() {
			s, err := store.Open(t.Context(), path)
			if err != nil {
				problems <- err
				return
			}
			defer func() { _ = s.Close() }()
			for n := range 10 {
				mine := pull.Ref{Owner: "acme", Repo: fmt.Sprintf("repo-%d", i), Number: n + 1}
				if err := s.SaveSeen(t.Context(), mine, pull.Author, pull.Seen{"x": true}, noon); err != nil {
					problems <- err
				}
			}
		})
	}
	group.Wait()
	close(problems)
	for err := range problems {
		t.Error(err)
	}
	s := open(t, path)
	if _, looked, err := s.Seen(t.Context(), pull.Ref{Owner: "acme", Repo: "repo-11", Number: 10}, pull.Author); !looked || err != nil {
		t.Errorf("got %v, %v", looked, err)
	}
}

func TestOnlyTheOwnerCanRead(t *testing.T) {
	t.Parallel()
	folder := filepath.Join(t.TempDir(), "riposte")
	path := filepath.Join(folder, "riposte.db")
	s := open(t, path)
	if err := s.SaveSeen(t.Context(), ref, pull.Author, pull.Seen{"x": true}, noon); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]os.FileMode{folder: 0o700, path: 0o600, path + "-wal": 0o600, path + "-shm": 0o600} {
		info, err := os.Stat(name)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s: got %o, want %o", filepath.Base(name), got, want)
		}
	}
}

func TestRefusesADatabaseFromTheFuture(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "riposte.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(t.Context(), "PRAGMA user_version = 9999"); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(t.Context(), path); err == nil || !strings.Contains(err.Error(), "update this one") {
		t.Errorf("got %v", err)
	}
}

func TestExplainsADamagedFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "riposte.db")
	if err := os.WriteFile(path, []byte(strings.Repeat("not a database ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(t.Context(), path); err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("got %v", err)
	}
}
