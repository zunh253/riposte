package store_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/store"
)

// Two stores stand for two processes: Claude's command and the dashboard.
func TestAHoldBetweenTwoProcesses(t *testing.T) {
	t.Parallel()
	ctx, path := t.Context(), filepath.Join(t.TempDir(), "riposte.db")
	open := func() *store.Store {
		s, err := store.Open(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = s.Close() })
		return s
	}
	claude, dashboard := open(), open()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	waiting := func(now time.Time) []hold.Hold {
		t.Helper()
		holds, err := dashboard.OpenHolds(ctx, now)
		must(err)
		return holds
	}
	start := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	ref := pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}
	wish := hold.Hold{Ref: ref, Kind: hold.Merge, Head: "3f9c2ab", Text: "Squash into main.", Started: start}

	first, err := claude.StartHold(ctx, wish)
	must(err)
	want := wish
	want.ID, want.Renewed = first, start
	if diff := cmp.Diff([]hold.Hold{want}, waiting(start.Add(time.Minute))); diff != "" {
		t.Error(diff)
	}

	// Without a sign of life it disappears, and with one it's back.
	late := start.Add(2 * time.Minute)
	if got := waiting(late); len(got) != 0 {
		t.Errorf("a dead hold is still there: %v", got)
	}
	if err := dashboard.Decide(ctx, first, hold.Go, "", late); !errors.Is(err, hold.ErrEnded) {
		t.Errorf("nobody would hear this decision, but got %v", err)
	}
	must(claude.RenewHold(ctx, first, late))

	must(dashboard.Decide(ctx, first, hold.NotYet, "after the release", late))
	if err := dashboard.Decide(ctx, first, hold.Go, "", late); !errors.Is(err, hold.ErrEnded) {
		t.Errorf("a decision counts once, but got %v", err)
	}
	got, err := claude.Hold(ctx, first)
	must(err)
	if got.Decision != hold.NotYet || got.Note != "after the release" || !got.Decided.Equal(late) {
		t.Errorf("got %+v", got)
	}
	must(claude.EndHold(ctx, first, hold.SentBack, late))
	must(claude.EndHold(ctx, first, hold.Gone, late))

	// A newer session takes over from an older one.
	wish.Started = late
	second, err := claude.StartHold(ctx, wish)
	must(err)
	third, err := claude.StartHold(ctx, wish)
	must(err)
	if got := waiting(late); len(got) != 1 || got[0].ID != third {
		t.Errorf("got %v", got)
	}
	all, err := dashboard.HoldsOf(ctx, pull.Ref{Owner: "Acme", Repo: "Web-App", Number: 95})
	must(err)
	var outcomes []hold.Outcome
	for _, h := range all {
		outcomes = append(outcomes, h.Outcome)
	}
	if diff := cmp.Diff([]hold.Outcome{hold.SentBack, hold.Gone, hold.StillOpen}, outcomes); diff != "" || all[1].ID != second {
		t.Error(diff)
	}
	if _, err := claude.Hold(ctx, 99); err == nil {
		t.Error("there is no such hold")
	}
}
