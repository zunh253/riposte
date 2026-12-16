package store_test

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

func TestPast(t *testing.T) {
	t.Parallel()
	s := open(t, filepath.Join(t.TempDir(), "riposte.db"))
	noon := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	story := func(number int, last time.Time, text string) pull.Timeline {
		return pull.Timeline{
			Ref: pull.Ref{Owner: "acme", Repo: "web-app", Number: number}, Title: "One", Me: pull.Person{Login: "robin"},
			Events: []pull.Event{{At: last, Who: pull.Person{Login: "mina"}, Kind: pull.Committed, Text: text}},
		}
	}
	read := func(since time.Time) weekly.Record {
		t.Helper()
		got, err := s.Past(t.Context(), since)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	save := func(known weekly.Known, forget time.Time, stories ...pull.Timeline) {
		t.Helper()
		if err := s.SavePast(t.Context(), []string{"acme", "Aiko"}, stories, known, forget); err != nil {
			t.Fatal(err)
		}
	}
	known := func(owners ...string) weekly.Known {
		t.Helper()
		got, err := s.PastKnown(t.Context(), owners)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := known("acme"); got != (weekly.Known{}) {
		t.Errorf("an empty database knows %v", got)
	}

	week1, week3 := weekly.Known{From: noon.AddDate(0, 0, -21), To: noon}, weekly.Known{From: noon.AddDate(0, 0, -28), To: noon.Add(time.Hour)}
	save(week1, time.Time{}, story(1, noon.AddDate(0, 0, -20), "a748f2b Secret plans"), story(2, noon, ""))
	if diff := cmp.Diff(week1, known("aiko", "acme")); diff != "" {
		t.Error(diff)
	}
	if got := known("acme"); got != (weekly.Known{}) {
		t.Errorf("for fewer owners, it knows %v", got)
	}
	if diff := cmp.Diff([]pull.Timeline{story(1, noon.AddDate(0, 0, -20), ""), story(2, noon, "")}, read(time.Time{}).Stories); diff != "" {
		t.Error(diff)
	}
	if got := read(noon.AddDate(0, 0, -7)).Stories; len(got) != 1 || got[0].Ref.Number != 2 {
		t.Errorf("since last week: %v", got)
	}

	save(week3, noon.AddDate(0, 0, -10), story(2, noon.Add(time.Hour), ""))
	if diff := cmp.Diff([]pull.Timeline{story(2, noon.Add(time.Hour), "")}, read(time.Time{}).Stories); diff != "" {
		t.Error(diff)
	}
	if got := known("acme", "aiko"); !got.From.Equal(noon.AddDate(0, 0, -10)) {
		t.Errorf("it says that it knows everything since %v, but that's forgotten", got.From)
	}
}

func TestClaudesPast(t *testing.T) {
	t.Parallel()
	s := open(t, filepath.Join(t.TempDir(), "riposte.db"))
	noon := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	ref := pull.Ref{Owner: "acme", Repo: "web-app", Number: 1}
	if err := s.LinkSession(t.Context(), session.Link{Ref: ref, Role: pull.Author, Claude: "a", Started: noon, Touched: noon}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Ask(t.Context(), question.Question{Ref: ref, Role: pull.Author, Text: "Is zero right?", Options: []string{"Yes"}, Asked: noon.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	for i, decision := range []hold.Decision{hold.NotYet, hold.Go} {
		at := noon.Add(time.Duration(i+1) * time.Hour)
		id, err := s.StartHold(t.Context(), hold.Hold{Ref: ref, Kind: hold.Merge, Head: "1", Started: at, Renewed: at})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Decide(t.Context(), id, decision, "", at); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.Past(t.Context(), noon)
	if err != nil {
		t.Fatal(err)
	}
	want := weekly.Record{
		Shifts:    []week.Shift{{Ref: ref, Role: pull.Author, From: noon}},
		Questions: []time.Time{noon.Add(time.Minute)},
		GoAheads:  []time.Time{noon.Add(2 * time.Hour)},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

func TestReports(t *testing.T) {
	t.Parallel()
	s := open(t, filepath.Join(t.TempDir(), "riposte.db"))
	noon := time.Date(2026, 12, 18, 14, 0, 0, 0, time.UTC)
	w := week.Week{Year: 2026, Number: 51}
	first, second := weekly.Report{Week: w, Path: "/r/2026-W51.md", Written: noon, Hash: "a"}, weekly.Report{Week: w, Path: "/r/2026-W51-2.md", Written: noon.Add(time.Hour), Hash: "b"}
	other := weekly.Report{Week: w.Add(-1), Path: "/r/2026-W50.md", Written: noon, Hash: "c"}
	for _, report := range []weekly.Report{first, second, other} {
		if err := s.SaveReport(t.Context(), report); err != nil {
			t.Fatal(err)
		}
	}
	first.Written, first.Hash = noon.Add(2*time.Hour), "d"
	if err := s.SaveReport(t.Context(), first); err != nil {
		t.Fatal(err)
	}
	got, err := s.Reports(t.Context(), w)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]weekly.Report{first, second}, got); diff != "" {
		t.Error(diff)
	}
}

// TestFormOfStories fails when a story looks different than before. Then raise `pastForm` in past.go, and write the new
// description here.
func TestFormOfStories(t *testing.T) {
	t.Parallel()
	const person = "{Login:string Name:string Bot:bool}"
	const want = "{Ref:{Owner:string Repo:string Number:int} Title:string Me:" + person + " Events:[{At:Time Who:" + person +
		" Kind:string Subject:" + person + " Text:string Verdict:string Points:int HasText:bool Dismissed:bool}]}"
	if got := shape(reflect.TypeFor[pull.Timeline]()); got != want {
		t.Errorf("got %s", got)
	}
}
