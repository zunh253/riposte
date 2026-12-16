package weekly_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
	"github.com/zunh253/riposte/internal/weekly"
)

var (
	robin = pull.Person{Login: "robin", Name: "Robin"}
	web   = pull.Ref{Owner: "acme", Repo: "web-app", Number: 88}
	noon  = time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC) // a Friday
	this  = week.Week{Year: 2026, Number: 51}
)

// world plays GitHub, the database and Claude.
type world struct {
	mu      sync.Mutex
	asked   []weekly.Known
	failure error

	known   weekly.Known
	stories []pull.Timeline
	reports []weekly.Report

	draft func(facts string) (string, error)
	facts string
	now   time.Time
}

func (w *world) Past(_ context.Context, _ []string, from, to time.Time) ([]pull.Timeline, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.asked = append(w.asked, weekly.Known{From: from, To: to})
	if w.failure != nil {
		return nil, w.failure
	}
	if !noon.Before(from) && noon.Before(to) || noon.Equal(to) {
		return []pull.Timeline{{Ref: web, Title: "WEB-88 Faster first paint", Me: robin, Events: []pull.Event{
			{At: noon.Add(-2 * time.Hour), Who: robin, Kind: pull.Opened}, {At: noon.Add(-time.Hour), Who: robin, Kind: pull.MergedInto},
		}}}, nil
	}
	return nil, nil
}

func (w *world) Write(_ context.Context, _, facts string) (string, error) {
	w.facts = facts
	return w.draft(facts)
}

// memory is what the database keeps.
type memory struct{ *world }

func (m memory) PastKnown(context.Context, []string) (weekly.Known, error) { return m.known, nil }

func (m memory) Past(context.Context, time.Time) (weekly.Record, error) {
	return weekly.Record{Stories: m.stories}, nil
}

func (m memory) SavePast(_ context.Context, _ []string, stories []pull.Timeline, known weekly.Known, _ time.Time) error {
	m.known, m.stories = known, append(m.stories, stories...)
	return nil
}

func (m memory) Reports(_ context.Context, w week.Week) ([]weekly.Report, error) {
	out := slices.Clone(m.reports)
	slices.Reverse(out)
	return slices.DeleteFunc(out, func(r weekly.Report) bool { return r.Week != w }), nil
}

func (m memory) SaveReport(_ context.Context, report weekly.Report) error {
	m.reports = append(slices.DeleteFunc(m.reports, func(r weekly.Report) bool { return r.Path == report.Path }), report)
	return nil
}

func (w *world) writer(t *testing.T) weekly.Writer {
	t.Helper()
	days := map[time.Weekday]bool{time.Monday: true, time.Tuesday: true, time.Wednesday: true, time.Thursday: true, time.Friday: true}
	return weekly.Writer{
		Source: w, Memory: memory{w}, Owners: []string{"acme"}, Teams: board.Teams{{Key: "WEB"}}, Now: func() time.Time { return w.now },
		Calendar: week.Calendar{Days: days, Hours: week.Span{From: week.Clock(9 * time.Hour), To: week.Clock(17 * time.Hour)}, Zone: time.UTC},
		Pen:      w, Folder: filepath.Join(t.TempDir(), "reports"),
	}
}

func start() *world {
	return &world{now: noon, draft: func(string) (string, error) {
		return "## Shipped\n\nThe [first paint](" + web.URL() + ") is faster.", nil
	}}
}

func TestAsksAboutThePastOnlyOnce(t *testing.T) {
	t.Parallel()
	w := start()
	reader := w.writer(t).Reader
	if n, state, err := reader.Numbers(t.Context(), this); err != nil || state != weekly.Unread || n.Merged.Now().Of != 0 {
		t.Errorf("before: %v, %v, %v", n.Merged.Now(), state, err)
	}
	n, err := reader.Read(t.Context(), this)
	if err != nil || n.Merged.Now().Of != 1 {
		t.Fatalf("%v, %v", n.Merged.Now(), err)
	}
	slices.SortFunc(w.asked, func(a, b weekly.Known) int { return a.From.Compare(b.From) })
	monday := time.Date(2026, 10, 26, 0, 0, 0, 0, time.UTC) // seven weeks before
	for _, part := range w.asked {
		if !part.From.Equal(monday) {
			t.Fatalf("there's a gap before %v", part.From)
		}
		monday = part.To
	}
	if !monday.Equal(noon) {
		t.Errorf("it only asked until %v", monday)
	}

	again := func(of week.Week) int {
		t.Helper()
		before := len(w.asked)
		if _, err := reader.Read(t.Context(), of); err != nil {
			t.Fatal(err)
		}
		if _, state, err := reader.Numbers(t.Context(), of); err != nil || state != weekly.Current {
			t.Errorf("%v isn't complete: %v, %v", of, state, err)
		}
		return len(w.asked) - before
	}
	if n := again(this); n != 0 {
		t.Errorf("right after, it asked %d times more", n)
	}
	for later, want := range map[time.Duration]weekly.State{time.Minute: weekly.Current, time.Hour: weekly.Aging, 25 * time.Hour: weekly.Unread} {
		w.now = noon.Add(later)
		if _, state, err := reader.Numbers(t.Context(), this); err != nil || state != want {
			t.Errorf("%v later: %v, %v", later, state, err)
		}
	}
	w.now = noon.Add(time.Hour)
	if n := again(this); n != 1 {
		t.Errorf("an hour later, it asked %d times", n)
	}
	if n := again(this.Add(-1)); n != 3 {
		t.Errorf("for one week more, it asked %d times", n)
	}
}

func TestPastWithoutGitHub(t *testing.T) {
	t.Parallel()
	w := start()
	w.failure = errors.New("no connection")
	if _, err := w.writer(t).Read(t.Context(), this); err == nil || err.Error() != "no connection" {
		t.Errorf("got %v", err)
	}
	if len(w.asked) > 8 {
		t.Errorf("it asked %d times although the first one failed", len(w.asked))
	}
	if !w.known.To.IsZero() {
		t.Error("it claims to know what it couldn't read")
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func rows() board.List {
	row := func(number int, group board.Group, reason board.Reason, author pull.Person, sentence string, stuck bool) board.Row {
		return board.Row{
			PR:   pull.PR{Ref: pull.Ref{Owner: "acme", Repo: "web-app", Number: number}, Title: "One", Me: robin, Author: author},
			Team: "WEB", Group: group, Reason: reason, Sentence: sentence, Stuck: stuck, Since: noon.Add(-72 * time.Hour),
		}
	}
	mina := pull.Person{Login: "mina"}
	return board.List{Rows: []board.Row{
		row(1, board.Waiting, board.ForOthers, robin, "Waiting for a review from Aiko", true),
		row(2, board.NeedsYou, board.ForReview, mina, "Mina asks for a review", true),
		row(3, board.NeedsYou, board.ForMerge, robin, "Ready to merge", false),
		row(4, board.Waiting, board.ForOthers, mina, "Waiting for Mina to answer", false),
	}}
}

func TestWritesTheReport(t *testing.T) {
	t.Parallel()
	w := start()
	report, err := w.writer(t).Write(t.Context(), this, rows())
	if err != nil {
		t.Fatal(err)
	}
	text := read(t, report.Path)
	if filepath.Base(report.Path) != "2026-W51.md" || report.Doubts != 0 || report.Plain != "" || !strings.Contains(text, "The [first paint]") {
		t.Errorf("%+v:\n%s", report, text)
	}
	for _, want := range []string{
		"[web-app#88](https://github.com/acme/web-app/pull/88) Faster first paint. Merged on Friday, after 1 h.",
		"## Stuck\n\n- [web-app#1](https://github.com/acme/web-app/pull/1) One. Waiting for a review from Aiko, for 3 d.\n- [web-app#2]",
		"Waiting for you: Mina asks for a review, for 3 d.",
		"## Next\n\n- [web-app#3](https://github.com/acme/web-app/pull/3) One. Ready to merge.\n\n",
	} {
		if !strings.Contains(w.facts, want) {
			t.Errorf("%q is missing in the facts:\n%s", want, w.facts)
		}
	}
	info, err := os.Stat(report.Path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("others can read it: %v, %v", info.Mode(), err)
	}
	if latest, found, err := w.writer(t).Latest(t.Context(), this); err != nil || !found || latest.Path != report.Path {
		t.Errorf("latest: %+v, %v, %v", latest, found, err)
	}
	if _, found, err := w.writer(t).Latest(t.Context(), this.Add(-1)); err != nil || found {
		t.Errorf("there's a report for last week: %v", err)
	}
}

func TestNeverOverwritesWhatYouChanged(t *testing.T) {
	t.Parallel()
	w := start()
	writer := w.writer(t)
	write := func() string {
		t.Helper()
		report, err := writer.Write(t.Context(), this, board.List{})
		if err != nil {
			t.Fatal(err)
		}
		return report.Path
	}
	first := write()
	if again := write(); again != first {
		t.Errorf("an untouched draft was kept, and another one is in %s", again)
	}
	if err := os.WriteFile(first, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	second := write()
	if filepath.Base(second) != "2026-W51-2.md" || read(t, first) != "mine" {
		t.Errorf("wrote to %s, and yours is now %q", second, read(t, first))
	}
	if again := write(); again != second {
		t.Errorf("wrote to %s", again)
	}
}

func TestReportWithoutClaude(t *testing.T) {
	t.Parallel()
	w := start()
	w.draft = func(string) (string, error) { return "", errors.New("claude isn't installed") }
	report, err := w.writer(t).Write(t.Context(), this, board.List{})
	if err != nil {
		t.Fatal(err)
	}
	text := read(t, report.Path)
	if report.Plain != "claude isn't installed" || !strings.HasPrefix(text, "# Week 51, 14 – 20 December 2026\n\n> Claude couldn't be asked") || !strings.Contains(text, "web-app#88") {
		t.Errorf("%+v:\n%s", report, text)
	}
}

func TestReportAboutAnEarlierWeek(t *testing.T) {
	t.Parallel()
	for back, open := range map[int]bool{1: true, 2: false} {
		w := start()
		report, err := w.writer(t).Write(t.Context(), this.Add(-back), rows())
		if err != nil {
			t.Fatal(err)
		}
		// What's stuck today says nothing about a week long ago.
		if got := strings.Contains(w.facts, "## Stuck"); got != open || report.Week != this.Add(-back) {
			t.Errorf("%d weeks back: %v\n%s", back, report, w.facts)
		}
	}
}
