package cli_test

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
)

// dashboard opens it, and hands its backend to the test instead of showing anything.
func (w *world) dashboard(t *testing.T, test func(context.Context, tui.Backend, tui.Options), args ...string) (int, string) {
	t.Helper()
	w.deps.Terminal, w.deps.Self = true, []string{"/bin/riposte"}
	w.deps.Dashboard = func(ctx context.Context, backend tui.Backend, options tui.Options) error {
		test(ctx, backend, options)
		return nil
	}
	return w.run(t, args...)
}

func TestDashboardKnowsWhatListKnows(t *testing.T) {
	t.Parallel()
	w, term := withTerminal(t, teams)
	w.listed = listed()
	opened := false
	code, out := w.dashboard(t, func(ctx context.Context, backend tui.Backend, options tui.Options) {
		opened = true
		if len(options.Settings.Teams) != 2 || options.Resume[0] != "/bin/riposte" {
			t.Errorf("opened with %+v", options)
		}
		if known, err := backend.Known(ctx); err != nil || !known.At.IsZero() {
			t.Errorf("before the first refresh: %v, %v", known, err)
		}
		state, err := backend.Refresh(ctx, gather.State{})
		if err != nil || len(state.Snapshots) != 5 {
			t.Errorf("got %d, %v", len(state.Snapshots), err)
		}
		if known, err := backend.Known(ctx); err != nil || len(known.Snapshots) != 5 {
			t.Errorf("afterwards: %d, %v", len(known.Snapshots), err)
		}

		if err := backend.Start(ctx, w.listed[2], w.listed[2].MyRole(), board.Auto); err != nil {
			t.Error(err)
		}
		if len(term.opened) != 1 || strings.Contains(term.opened[0].Prompt, "hold") {
			t.Errorf("opened %+v", term.opened)
		}
		claude, err := backend.Claude(ctx, tui.Claude{})
		if err != nil || len(claude.Sessions) != 1 || claude.Sessions[0].Doing != board.Starting {
			t.Fatalf("got %+v, %v", claude, err)
		}
		term.step = session.Step{Run: []string{"claude", "attach"}}
		if step, err := backend.Show(ctx, claude.Sessions[0]); err != nil || step.Run[0] != "claude" || backend.Hand(ctx, step.Run) != nil || len(term.handed) != 2 {
			t.Errorf("showed %v, %v, %v", step, term.handed, err)
		}
		if err := backend.Stop(ctx, claude.Sessions[0]); err != nil {
			t.Error(err)
		}
		if claude, _ := backend.Claude(ctx, tui.Claude{}); len(claude.Sessions) != 0 {
			t.Errorf("still there: %+v", claude)
		}
	})
	if code != cli.ExitFine || out != "" || !opened {
		t.Errorf("ended with %d: %s", code, out)
	}
}

func TestDecisionsReachClaude(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	w.dashboard(t, func(ctx context.Context, backend tui.Backend, _ tui.Options) {
		other, err := w.deps.Memory(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = other.Close() }()
		id, err := other.StartHold(ctx, hold.Hold{Ref: ref, Kind: hold.Merge, Head: strings.Repeat("a", 40), Text: "Squash", Started: w.deps.Now()})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := other.Ask(ctx, question.Question{Ref: ref, Role: pull.Author, Text: "Up?", Options: []string{"Yes", "No"}, Asked: w.deps.Now()}); err != nil {
			t.Fatal(err)
		}
		if change, err := backend.Next(ctx); err != nil || change != (tui.Change{}) {
			t.Errorf("heard %+v, %v", change, err)
		}
		claude, err := backend.Claude(ctx, tui.Claude{})
		if err != nil || len(claude.Holds) != 1 || len(claude.Questions) != 1 {
			t.Fatalf("got %+v, %v", claude, err)
		}

		if err := backend.Decide(ctx, claude.Holds[0], hold.NotYet, "Later"); err != nil {
			t.Error(err)
		}
		if got, _ := other.Hold(ctx, id); got.Decision != hold.NotYet || got.Note != "Later" {
			t.Errorf("Claude hears %+v", got)
		}
		if err := backend.Answer(ctx, claude.Questions[0], question.Answered, "Yes"); err != nil {
			t.Error(err)
		}
		if got, _ := other.QuestionsOf(ctx, ref); got[0].Answer != "Yes" {
			t.Errorf("Claude hears %+v", got)
		}
		if claude, _ := backend.Claude(ctx, tui.Claude{}); len(claude.Holds)+len(claude.Questions) != 0 {
			t.Errorf("still waiting: %+v", claude)
		}

		lines, err := backend.Past(ctx, pull.PR{Ref: ref, Me: aiko})
		var past []string
		for _, line := range lines {
			past = append(past, line.Who+" "+line.Text)
		}
		if all := strings.Join(past, "\n"); err != nil || !strings.Contains(all, "You said not yet: Later") || !strings.Contains(all, "Claude asked") {
			t.Errorf("the history says:\n%s\n%v", all, err)
		}
	})
}

// What Claude asks for is in the database, so it doesn't depend on Claude Code.
func TestClaudeCodeHangs(t *testing.T) {
	t.Parallel()
	w, term := withTerminal(t, teams)
	w.dashboard(t, func(ctx context.Context, backend tui.Backend, _ tui.Options) {
		other, err := w.deps.Memory(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = other.Close() }()
		if err := backend.Start(ctx, listed()[2], listed()[2].MyRole(), board.Hold); err != nil {
			t.Fatal(err)
		}
		before, err := backend.Claude(ctx, tui.Claude{})
		if err != nil || len(before.Sessions) != 1 {
			t.Fatalf("got %+v, %v", before, err)
		}
		if _, err := other.StartHold(ctx, hold.Hold{Ref: ref, Kind: hold.Merge, Head: strings.Repeat("a", 40), Text: "Squash", Started: w.deps.Now()}); err != nil {
			t.Fatal(err)
		}
		term.stuck = errors.New("run claude: it didn't answer")
		after, err := backend.Claude(ctx, before)
		if err == nil || len(after.Holds) != 1 || len(after.Sessions) != 1 {
			t.Errorf("got %+v, %v", after, err)
		}
	})
}

func TestConfigurationIsFollowed(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, settings)
	w.dashboard(t, func(ctx context.Context, backend tui.Backend, _ tui.Options) {
		write := func(text string) {
			if err := os.WriteFile(w.deps.Place.Path(), []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write("owners = 5")
		if change, err := backend.Next(ctx); err != nil || change.Mistake == nil || change.Settings != nil {
			t.Errorf("heard %+v, %v", change, err)
		}
		write(teams)
		if change, err := backend.Next(ctx); err != nil || change.Settings == nil || len(change.Settings.Teams) != 2 {
			t.Errorf("heard %+v, %v", change, err)
		}
		ended, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := backend.Next(ended); !errors.Is(err, context.Canceled) {
			t.Errorf("ended with %v", err)
		}
	})
}

func TestSigningInWhileItIsOpen(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	w.listed = listed()
	github, signedIn := w.deps.GitHub, false
	w.deps.GitHub = func() (cli.GitHub, error) {
		if !signedIn {
			return nil, pull.ErrSignedOut
		}
		return github()
	}
	w.dashboard(t, func(ctx context.Context, backend tui.Backend, _ tui.Options) {
		before := gather.State{At: noon}
		if state, err := backend.Refresh(ctx, before); !errors.Is(err, pull.ErrSignedOut) || !state.At.Equal(noon) {
			t.Errorf("got %v, %v", state, err)
		}
		signedIn = true
		if _, err := backend.Refresh(ctx, before); err != nil {
			t.Error(err)
		}
		w.err = pull.ErrSignedOut // the token was taken back
		if _, err := backend.Refresh(ctx, before); !errors.Is(err, pull.ErrSignedOut) {
			t.Error(err)
		}
		w.err = nil
		if _, err := backend.Refresh(ctx, before); err != nil {
			t.Error(err)
		}
	})
}

func TestFirstStart(t *testing.T) {
	t.Parallel()
	for answer, opens := range map[string]bool{"y\n": true, "n\n": false} {
		w := newWorld(t)
		w.recent = []pull.Summary{{Ref: ref, Title: "WEB-1: Go"}, {Ref: ref, Title: "WEB-2: On"}}
		w.deps.In = strings.NewReader(answer)
		opened := false
		code, out := w.dashboard(t, func(_ context.Context, _ tui.Backend, o tui.Options) { opened = o.Settings.Teams.Has("WEB") })
		if code != cli.ExitFine || opened != opens || !strings.HasPrefix(out, "👋 Welcome!") {
			t.Errorf("after %q, it ended with %d, opened: %v\n%s", answer, code, opened, out)
		}
	}
}

func TestDashboardWithABrokenConfiguration(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, "owners = 5")
	code, out := w.dashboard(t, func(context.Context, tui.Backend, tui.Options) { t.Error("it opened") })
	if code != cli.ExitFailed || !strings.Contains(out, "line 1") {
		t.Errorf("ended with %d: %s", code, out)
	}
}

func TestDemo(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.deps.GitHub = func() (cli.GitHub, error) { return nil, errors.New("GitHub has nothing to do with this") }
	code, out := w.dashboard(t, func(ctx context.Context, backend tui.Backend, o tui.Options) {
		if state, err := backend.Refresh(ctx, gather.State{}); err != nil || len(state.Snapshots) == 0 || len(o.Settings.Teams) == 0 || o.Resume != nil {
			t.Errorf("got %v, %v", state, err)
		}
	}, "--demo")
	if code != cli.ExitFine {
		t.Errorf("ended with %d: %s", code, out)
	}
}
