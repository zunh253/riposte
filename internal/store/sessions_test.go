package store_test

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/store"
)

func TestSessions(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	s, err := store.Open(ctx, filepath.Join(t.TempDir(), "riposte.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	expect := func(want ...session.Link) {
		t.Helper()
		got, err := s.Sessions(ctx)
		must(err)
		if diff := cmp.Diff(want, got); diff != "" {
			t.Error(diff)
		}
	}
	const full, other = "5f0c1b1e-1c57-4a6b-9d0b-0d3f6f0b8a11", "77777777-1c57-4a6b-9d0b-0d3f6f0b8a11"
	noon := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	ref := pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}
	expect()

	// Riposte starts a session, and the skill in it reports back with the whole ID, but without the tab.
	link := session.Link{Ref: ref, Role: pull.Author, Claude: "5f0c1b1e", Tab: "block:1", Started: noon}
	id, ours, err := s.ClaimSession(ctx, link)
	must(err)
	if !ours {
		t.Fatal("nobody else was there")
	}
	link.ID = id
	expect(link)
	again := link
	again.Ref.Owner = "ACME"
	if _, ours, err := s.ClaimSession(ctx, again); ours || err != nil {
		t.Errorf("claimed a second session: %v, %v", ours, err)
	}
	link.Doing, link.Since = board.Working, noon.Add(time.Second)
	must(s.NoteSession(ctx, link))
	expect(link)
	link.Touched = noon.Add(time.Minute)
	must(s.LinkSession(ctx, session.Link{Ref: ref, Role: pull.Author, Claude: full, Started: link.Touched, Touched: link.Touched}))
	link.Claude = full
	expect(link)

	// One pull request has one session, so none starts in another role.
	lander := session.Link{Ref: ref, Role: pull.Lander, Claude: other, Started: noon}
	if _, ours, err := s.ClaimSession(ctx, lander); ours || err != nil {
		t.Errorf("claimed a session in another role: %v, %v", ours, err)
	}
	expect(link)

	// A newer one replaces it, whatever its role. So does the same session in another role.
	reviewer := session.Link{ID: 2, Ref: ref, Role: pull.Reviewer, Claude: other, Started: noon, Touched: noon}
	must(s.LinkSession(ctx, reviewer))
	expect(reviewer)
	newer := session.Link{ID: 3, Ref: ref, Role: pull.Author, Claude: other, Tab: "block:3", Started: noon.Add(time.Hour), Touched: noon.Add(time.Hour)}
	must(s.LinkSession(ctx, newer))
	expect(newer)

	newer.Tab = "block:4"
	must(s.UpdateSession(ctx, newer))
	expect(newer)

	// When the skill is done, its session ends.
	must(s.UnlinkSession(ctx, ref, full, noon))
	expect(newer)
	must(s.UnlinkSession(ctx, ref, other, noon))
	expect()
	if _, ours, err := s.ClaimSession(ctx, link); !ours || err != nil {
		t.Errorf("should be free again: %v, %v", ours, err)
	}
	must(s.EndSession(ctx, 4, noon))
	expect()
}

func TestOnlyOneProcessClaimsASession(t *testing.T) {
	t.Parallel()
	ctx, path := t.Context(), filepath.Join(t.TempDir(), "riposte.db")
	var won atomic.Int32
	var group sync.WaitGroup
	for range 8 {
		group.Go(func() {
			s, err := store.Open(ctx, path)
			if err != nil {
				t.Error(err)
				return
			}
			defer func() { _ = s.Close() }()
			_, ours, err := s.ClaimSession(ctx, session.Link{Ref: pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}, Role: pull.Author, Claude: "x"})
			if err != nil {
				t.Error(err)
			}
			if ours {
				won.Add(1)
			}
		})
	}
	group.Wait()
	if won.Load() != 1 {
		t.Errorf("%d claimed it", won.Load())
	}
}
