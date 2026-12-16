package store_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/store"
)

func TestAnnounceOnce(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "riposte.db")
	one, two := open(t, path), open(t, path)
	announce := func(s *store.Store, now alert.Known, want map[string]bool) {
		t.Helper()
		first, err := s.Announce(t.Context(), now, noon)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(want, first); diff != "" {
			t.Error(diff)
		}
		got, err := s.Announced(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(now, got); diff != "" {
			t.Error(diff)
		}
	}
	announce(one, alert.Known{"a": {}, "b": {Looked: true}}, map[string]bool{"a": true, "b": true})
	announce(two, alert.Known{"a": {Looked: true}, "b": {Looked: true}}, map[string]bool{})
	announce(one, alert.Known{"a": {Looked: true}}, map[string]bool{})
	announce(one, alert.Known{"a": {Looked: true}, "b": {}}, map[string]bool{"b": true})
	announce(two, alert.Known{}, map[string]bool{})
}

func TestDashboardOpen(t *testing.T) {
	t.Parallel()
	s := open(t, filepath.Join(t.TempDir(), "riposte.db"))
	is := func(at time.Time, want bool) {
		t.Helper()
		if got, err := s.DashboardOpen(t.Context(), at); got != want || err != nil {
			t.Errorf("open: %v, %v", got, err)
		}
	}
	is(noon, false)
	if err := s.DashboardHere(t.Context(), noon); err != nil {
		t.Fatal(err)
	}
	is(noon.Add(time.Minute), true)
	is(noon.Add(2*time.Minute), false)
	if err := s.DashboardGone(t.Context()); err != nil {
		t.Fatal(err)
	}
	is(noon, false)
}
