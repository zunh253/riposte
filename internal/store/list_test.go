package store_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/pull"
)

func TestList(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "riposte.db")
	s := open(t, path)
	noon := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	snapshot := func(number int, title string) gather.Snapshot {
		return gather.Snapshot{Mark: "m", Read: noon, Requested: true, Conflict: noon, PR: pull.PR{
			Ref: pull.Ref{Owner: "acme", Repo: "web-app", Number: number}, Title: title, Opened: noon.Add(-time.Hour), Commits: []time.Time{noon},
			Threads: []pull.Thread{{ID: "t", Comments: []pull.Comment{{Author: pull.Person{Login: "mina"}, Body: "…", At: noon}}}},
		}}
	}
	expect := func(want gather.State) {
		t.Helper()
		got, err := s.KnownList(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Error(diff)
		}
	}
	save := func(state gather.State) {
		t.Helper()
		if err := s.SaveList(t.Context(), state); err != nil {
			t.Fatal(err)
		}
	}
	expect(gather.State{})

	first := gather.State{At: noon, Snapshots: []gather.Snapshot{snapshot(1, "One"), snapshot(2, "Two")}}
	save(first)
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s = open(t, path)
	expect(first)

	changed := snapshot(2, "Two, better")
	changed.Read = noon.Add(time.Minute)
	second := gather.State{At: noon.Add(time.Minute), Snapshots: []gather.Snapshot{changed, snapshot(3, "Three")}}
	save(second)
	expect(second)

	save(gather.State{Snapshots: second.Snapshots[:1]}) // an incomplete one keeps the time of the last complete one
	expect(gather.State{At: second.At, Snapshots: second.Snapshots[:1]})
}

// TestFormOfSnapshots fails when a snapshot looks different than before. Then raise `form` in list.go, and write the new
// description into the file.
func TestFormOfSnapshots(t *testing.T) {
	t.Parallel()
	want, err := os.ReadFile(filepath.Join("testdata", "snapshot-form.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if got := shape(reflect.TypeFor[board.Item]()); got != strings.TrimSpace(string(want)) {
		t.Errorf("got %s", got)
	}
}

// shape describes a type with everything inside it.
func shape(of reflect.Type) string {
	switch {
	case of == reflect.TypeFor[time.Time]():
		return "Time"
	case of.Kind() == reflect.Slice:
		return "[" + shape(of.Elem()) + "]"
	case of.Kind() == reflect.Struct:
		fields := make([]string, 0, of.NumField())
		for field := range of.Fields() {
			fields = append(fields, fmt.Sprintf("%s:%s", field.Name, shape(field.Type)))
		}
		return "{" + strings.Join(fields, " ") + "}"
	}
	return of.Kind().String()
}
