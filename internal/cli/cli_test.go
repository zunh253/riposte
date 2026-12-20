package cli_test

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/git"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/setup"
	"github.com/zunh253/riposte/internal/skills"
	"github.com/zunh253/riposte/internal/store"
)

var update = flag.Bool("update", false, "write the golden files instead of comparing them")

var (
	aiko  = pull.Person{Login: "aiko", Name: "Aiko"}
	mina  = pull.Person{Login: "mina", Name: "Mina"}
	jonas = pull.Person{Login: "jonas"}
	noon  = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	ref   = pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}
)

const link = "https://github.com/acme/web-app/pull/95"

// world plays everything outside the program, apart from the database, which is a real one.
type world struct {
	pr       pull.PR
	err      error
	branch   string
	recent   []pull.Summary
	listed   []pull.PR
	stopErr  error
	stopped  []pull.Ref
	facts    string
	draft    string
	penErr   error
	out, bad bytes.Buffer
	deps     cli.World
}

func (w *world) PullRequest(context.Context, pull.Ref) (pull.PR, error) { return w.pr, w.err }

func (w *world) PullRequestNow(_ context.Context, r pull.Ref) (pull.PR, error) {
	for _, pr := range w.listed {
		if pr.Ref == r {
			return pr, nil
		}
	}
	return pull.PR{}, pull.ErrNotFound
}

func (w *world) Overview(context.Context, []string, time.Time) (pull.Overview, error) {
	var out pull.Overview
	for _, pr := range w.listed {
		out.Glances = append(out.Glances, pull.Glance{Ref: pr.Ref, Mark: pr.Title, Requested: slices.Contains(pr.Requested, pr.Me)})
	}
	return out, w.err
}

func (w *world) Timeline(context.Context, pull.Ref) (pull.Timeline, error) {
	return pull.Timeline{Ref: ref, Title: w.pr.Title, Me: aiko, Events: []pull.Event{
		{At: noon, Who: jonas, Kind: pull.Opened},
		{At: noon.Add(time.Hour), Who: mina, Kind: pull.Reviewed, Verdict: pull.ChangesRequested, Points: 2},
	}}, w.err
}

func (w *world) Past(_ context.Context, _ []string, from, to time.Time) ([]pull.Timeline, error) {
	if from.After(noon) || to.Before(noon) {
		return nil, w.err
	}
	return []pull.Timeline{{Ref: pull.Ref{Owner: "acme", Repo: "api", Number: 109}, Title: "API-7 Cache the exchange rates", Me: aiko, Events: []pull.Event{
		{At: noon.Add(-4 * time.Hour), Who: aiko, Kind: pull.Opened},
		{At: noon.Add(-2 * time.Hour), Who: aiko, Kind: pull.MergedInto},
	}}}, w.err
}

// Write plays Claude.
func (w *world) Write(_ context.Context, _, facts string) (string, error) {
	w.facts = facts
	return w.draft, w.penErr
}

func (w *world) ForBranch(_ context.Context, repository pull.Repository, branch string) (pull.Ref, error) {
	w.branch = repository.String() + " " + branch
	return ref, w.err
}

func (w *world) Current(context.Context) (pull.Repository, string, error) {
	return pull.Repository{Owner: "acme", Name: "web-app"}, "web-311", nil
}

func (w *world) Recent(context.Context, time.Time) ([]pull.Summary, error) { return w.recent, w.err }

func (w *world) Listen(context.Context, pull.Ref, time.Duration) error { return nil }

func (w *world) Stop(_ context.Context, r pull.Ref) error {
	w.stopped = append(w.stopped, r)
	return w.stopErr
}

func newWorld(t *testing.T) *world {
	t.Helper()
	home := t.TempDir()
	path := filepath.Join(home, "riposte.db")
	w := &world{pr: example()}
	w.deps = cli.World{
		Out: &w.out, Err: &w.bad, Version: "v1.2.3",
		Now: func() time.Time { return noon.Add(20 * time.Minute) }, Zone: time.FixedZone("EET", 2*60*60),
		GitHub: func() (cli.GitHub, error) { return w, nil },
		Memory: func(ctx context.Context) (cli.Memory, error) { return store.Open(ctx, path) },
		Events: w, Checkout: w, Pen: w,
		Editor: func(path string) ([]string, error) { return []string{"vi", path}, nil },
		In:     strings.NewReader(""),
		Place:  config.Place{Home: home, Env: func(string) string { return "" }},
		Skills: skills.Skills{
			Content: fstest.MapFS{}, Folder: filepath.Join(home, "skills"), Backups: filepath.Join(home, "old"), Version: "v1.2.3",
		},
		Local: setup.Sources{
			Folders: func(context.Context) []git.Folder {
				return []git.Folder{{Path: filepath.Join(home, "code", "web-app"), Repository: pull.Repository{Owner: "acme", Name: "web-app"}}}
			},
			Sessions: func(context.Context) ([]string, error) { return nil, errors.New("no Rex") },
		},
	}
	return w
}

// run executes a command and returns what it printed since the last one.
func (w *world) run(t *testing.T, args ...string) (int, string) {
	t.Helper()
	w.out.Reset()
	w.bad.Reset()
	code := cli.Run(t.Context(), args, w.deps)
	return code, w.out.String() + w.bad.String()
}

// example is a pull request by Jonas with a bit of everything.
func example() pull.PR {
	const head = "3f9c2ab000000000000000000000000000000000"
	return pull.PR{
		Ref: ref, Title: "WEB-311 Mark months held at the floor", State: pull.Open, Draft: true, Me: aiko, Author: jonas, Pusher: jonas,
		Head: head, HeadBranch: "web-311", Base: "release", DefaultBranch: "main", PushedAt: noon,
		Mergeable: pull.MergeableYes, Status: pull.StatusBlocked, Methods: []string{"squash", "rebase"},
		Requested: []pull.Person{aiko, {Login: "web"}},
		Opinions: []pull.Review{
			{ID: 1, Author: aiko, Verdict: pull.ChangesRequested, At: noon, Commit: head}, {ID: 2, Author: mina, Verdict: pull.Approved, At: noon},
		},
		Reviews:  []pull.Review{{ID: 1, Author: aiko, Verdict: pull.ChangesRequested, Body: "**Two things.**\n\n1. Rounding\n2. Names\n", At: noon, URL: link + "#r1"}},
		Comments: []pull.Comment{{ID: 3, Author: jonas, Body: "Thanks, on it.", At: noon.Add(5 * time.Minute), URL: link + "#c3"}},
		Threads: []pull.Thread{
			{ID: "PRRT_1", Path: "src/months.ts", Line: 12, Outdated: true, Comments: []pull.Comment{
				{ID: 4, Author: aiko, Body: "Round up?", At: noon}, {ID: 5, Author: jonas, Body: "Yes:\n\n\treturn ceil(x)", At: noon.Add(6 * time.Minute)},
			}},
			{ID: "PRRT_2", Path: "src/names.ts", Line: 3, Resolved: true, ResolvedBy: jonas, Comments: []pull.Comment{{ID: 6, Author: aiko, Body: "Old name.", At: noon}}},
		},
		ThreadCount: 120,
		Checks: []pull.Check{
			{Name: "Build", Result: pull.Passed, Required: true},
			{Name: "Tests", Result: pull.Failed, Required: true, URL: "https://ci.acme.example/2"},
			{Name: "Links", Result: pull.Failed, URL: "https://ci.acme.example/3"},
			{Name: "Deploy", Result: pull.Running},
		},
	}
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".txt")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), got); diff != "" {
		t.Error(diff)
	}
}

func TestStateShowsEverythingFirstAndThenOnlyNews(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	step := func(name string, args ...string) {
		code, out := w.run(t, args...)
		if code != cli.ExitFine {
			t.Errorf("%s ended with %d", name, code)
		}
		golden(t, name, out)
	}
	step("state-first", "state", link, "--role", "reviewer")
	step("state-again", "state", "acme/web-app#95", "--role", "reviewer")

	w.pr.Threads[1].Comments = append(w.pr.Threads[1].Comments, pull.Comment{ID: 7, Author: jonas, Body: "Renamed.", At: noon.Add(10 * time.Minute)})
	w.pr.Comments = append(w.pr.Comments, pull.Comment{ID: 8, Author: jonas, Body: "Please look again.", At: noon.Add(11 * time.Minute), URL: link + "#c8"})
	step("state-news", "state", link, "--role", "reviewer")
	step("state-all", "state", link, "--role", "reviewer", "--all")
	step("history", "history", link)

	w.pr = pull.PR{
		Ref: ref, Title: w.pr.Title, State: pull.Open, Me: aiko, Author: aiko, Pusher: aiko, Head: w.pr.Head, HeadBranch: "web-311", Base: "main", DefaultBranch: "main",
		PushedAt: noon, Mergeable: pull.MergeableYes, Status: pull.StatusClean, Methods: []string{"squash"}, Opinions: w.pr.Opinions[1:],
	}
	step("state-ready", "state", link, "--role", "author")
	w.pr.State, w.pr.MergedAt, w.pr.MergedBy = pull.Merged, noon.Add(time.Hour), aiko
	step("watch-merged", "watch", link, "--role", "author")
}

func TestStateForAnUpdateIsReadyOnceApproved(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	renovate := pull.Person{Login: "renovate", Bot: true}
	w.pr = pull.PR{
		Ref: ref, Title: "Update dependency vite to v6.0.3", State: pull.Open, Me: aiko, Author: renovate, Pusher: renovate,
		Head: w.pr.Head, HeadBranch: "renovate/vite-6.x", Base: "main", DefaultBranch: "main", PushedAt: noon,
		Mergeable: pull.MergeableYes, Status: pull.StatusBlocked, Decision: pull.DecisionReviewRequired, Methods: []string{"squash"},
	}
	code, out := w.run(t, "state", link, "--role", "lander")
	if code != cli.ExitFine || !strings.Contains(out, "Merge: READY once approved, allowed methods: squash") {
		t.Errorf("ended with %d: %s", code, out)
	}
	// A reviewer still sees what blocks the merge.
	if _, out = w.run(t, "state", link, "--role", "reviewer"); !strings.Contains(out, "Merge: blocked by: no approval yet") {
		t.Errorf("got %s", out)
	}
}

func TestWatchPrintsNewsAndRemembersIt(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.pr.Author, w.pr.Pusher, w.pr.Comments, w.pr.Reviews, w.pr.Threads = aiko, aiko, nil, nil, nil
	code, out := w.run(t, "watch", link, "--role", "author")
	if code != cli.ExitFine || !strings.Contains(out, "CI failed on 3f9c2ab: Tests, Links") {
		t.Errorf("ended with %d: %s", code, out)
	}
	if _, out = w.run(t, "state", link, "--role", "author"); !strings.Contains(out, "New since the last look: nothing") {
		t.Errorf("got %s", out)
	}
}

func TestWatchEndsQuietly(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.run(t, "state", link, "--role", "reviewer")
	now := noon
	w.deps.Now = func() time.Time { now = now.Add(time.Hour); return now }
	code, out := w.run(t, "watch", link, "--role", "reviewer", "--max-hours", "0.5")
	if code != cli.ExitFine || !strings.HasPrefix(out, "QUIET: nothing new for 0.5 hours. "+link+"\nStill: it is a draft · ") {
		t.Errorf("ended with %d: %s", code, out)
	}
}

func TestDoneForgets(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.run(t, "state", link, "--role", "reviewer")
	code, out := w.run(t, "done", link)
	if code != cli.ExitFine || out != "Stopped following "+link+"\n" || !cmp.Equal(w.stopped, []pull.Ref{ref}) {
		t.Errorf("ended with %d: %s, stopped %v", code, out, w.stopped)
	}
	if _, out = w.run(t, "state", link, "--role", "reviewer"); strings.Contains(out, "New since") {
		t.Error("the next look has to be a first look")
	}
	w.stopErr = errors.New("offline")
	if code, out = w.run(t, "done", link); code != cli.ExitFine || !strings.Contains(out, "expires within 24 hours: offline") {
		t.Errorf("ended with %d: %s", code, out)
	}
}

func TestWithoutAReferenceItIsTheCurrentBranch(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"state", "--role", "author"}, {"watch", "--role", "author"}, {"history"}, {"done"}} {
		w := newWorld(t)
		w.pr.State = pull.Closed
		if code, out := w.run(t, args...); code != cli.ExitFine || w.branch != "acme/web-app web-311" {
			t.Errorf("%v ended with %d after looking for %q: %s", args, code, w.branch, out)
		}
	}
}

func TestExitCodes(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		args []string
		err  error
		code int
		says string
	}{
		"help":               {[]string{"--help"}, nil, cli.ExitFine, "state"},
		"nothing":            {nil, nil, cli.ExitUsage, "`riposte list` prints the same list"},
		"version":            {[]string{"--version"}, nil, cli.ExitFine, "riposte v1.2.3"},
		"help of one":        {[]string{"watch", "--help"}, nil, cli.ExitFine, "--max-hours"},
		"unknown command":    {[]string{"merge"}, nil, cli.ExitUsage, "riposte --help"},
		"no role":            {[]string{"state", link}, nil, cli.ExitUsage, "--role"},
		"wrong role":         {[]string{"state", link, "--role", "boss"}, nil, cli.ExitUsage, "author"},
		"no pull request":    {[]string{"history", "web-app"}, nil, cli.ExitUsage, "owner/repo#123"},
		"Linear link":        {[]string{"state", "https://linear.app/acme/review/1", "--role", "author"}, nil, cli.ExitUsage, "GitHub link"},
		"no time to wait":    {[]string{"watch", link, "--role", "author", "--max-hours", "0"}, nil, cli.ExitUsage, "--max-hours"},
		"signed out":         {[]string{"state", link, "--role", "author"}, pull.ErrSignedOut, cli.ExitSignedOut, "gh auth login"},
		"history signed out": {[]string{"history", link}, pull.ErrSignedOut, cli.ExitSignedOut, "gh auth login"},
		"GitHub is down":     {[]string{"state", link, "--role", "author"}, errors.New("GitHub answered 502"), cli.ExitFailed, "502"},
		"interrupted":        {[]string{"state", link, "--role", "author"}, context.Canceled, cli.ExitInterrupted, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t)
			w.err = test.err
			code, out := w.run(t, test.args...)
			if code != test.code || !strings.Contains(out, test.says) {
				t.Errorf("ended with %d: %s", code, out)
			}
		})
	}
}

func TestProblemsBeforeTheFirstQuestion(t *testing.T) {
	t.Parallel()
	for _, command := range []string{"state", "watch", "history", "done"} {
		args := []string{command, link}
		if command == "state" || command == "watch" {
			args = append(args, "--role", "author")
		}
		w := newWorld(t)
		w.deps.GitHub = func() (cli.GitHub, error) { return nil, pull.ErrSignedOut }
		if code, _ := w.run(t, args...); code != cli.ExitSignedOut {
			t.Errorf("%s without a login ended with %d", command, code)
		}
		w = newWorld(t)
		w.deps.Memory = func(context.Context) (cli.Memory, error) { return nil, errors.New("disk full") }
		if code, out := w.run(t, args...); code != cli.ExitFailed || !strings.Contains(out, "disk full") {
			t.Errorf("%s without a database ended with %d: %s", command, code, out)
		}
	}
}

// What nobody could read must not count as seen.
func TestAFailedPrintIsNotRemembered(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.deps.Out = brokenWriter{}
	if code, _ := w.run(t, "state", link, "--role", "reviewer"); code != cli.ExitFailed {
		t.Errorf("ended with %d", code)
	}
	w.deps.Out = &w.out
	if _, out := w.run(t, "state", link, "--role", "reviewer"); strings.Contains(out, "New since") {
		t.Error("the first readable look has to show everything")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("broken pipe") }
