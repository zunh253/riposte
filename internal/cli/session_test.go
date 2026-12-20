package cli_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/store"
)

// terminal opens sessions that only exist here.
type terminal struct {
	stuck  error // Claude Code doesn't answer
	skill  string
	opened []session.Wish
	live   []session.Live
	step   session.Step
	handed []string
	err    error
}

func (t *terminal) Open(_ context.Context, wish session.Wish) (session.Opened, error) {
	t.opened = append(t.opened, wish)
	return session.Opened{ID: wish.ID, Tab: "block:1"}, t.err
}

func (t *terminal) Show(context.Context, session.Session) (session.Step, error) { return t.step, t.err }

func (t *terminal) Close(context.Context, session.Session) error { return t.err }

// withTerminal gives the world a configuration and a terminal.
func withTerminal(t *testing.T, settings string) (*world, *terminal) {
	t.Helper()
	w, term := newWorld(t), &terminal{skill: "Run `riposte hold`."}
	path := w.deps.Place.Path()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(settings), 0o600); err != nil {
		t.Fatal(err)
	}
	w.deps.Desk = func(memory session.Memory, settings config.Config) session.Desk {
		return session.Desk{
			Memory: memory, Tabs: term, Background: term, InRex: true, Config: settings, Now: w.deps.Now,
			Running: func(ctx context.Context) ([]session.Live, error) {
				if _, limited := ctx.Deadline(); term.stuck != nil && !limited {
					t.Error("this could wait forever")
				}
				return term.live, term.stuck
			},
			NewID: func() string { return "5f0c" },
			Skill: func(string) (string, error) { return term.skill, nil },
		}
	}
	w.deps.Hand = func(_ context.Context, command []string) error {
		term.handed = command
		return nil
	}
	return w, term
}

const settings = `owners = ["acme"]
[[team]]
key = "WEB"
repos = ["acme/web-app"]

[[repo]]
name = "acme/web-app"
folder = "~/code/web-app"
`

func TestStart(t *testing.T) {
	t.Parallel()
	const auto = "\n[[team]]\nkey = \"API\"\nfinish = \"auto\"\n"
	for name, test := range map[string]struct {
		settings string
		title    string
		args     []string
		prompt   string
	}{
		"the team's default": {settings, "WEB-311 Mark months", nil, "/attack " + link + " hold"},
		"auto for once":      {settings, "WEB-311 Mark months", []string{"--auto"}, "/attack " + link},
		"a team on auto":     {settings + auto, "API-7 Mark months", nil, "/attack " + link},
		"hold for once":      {settings + auto, "API-7 Mark months", []string{"--hold"}, "/attack " + link + " hold"},
		"no team":            {strings.Replace(settings, `repos = ["acme/web-app"]`, "", 1), "Mark months", nil, "/attack " + link + " hold"},
	} {
		w, term := withTerminal(t, test.settings)
		w.pr.Title = test.title
		code, text := w.run(t, append([]string{"start", "attack", link}, test.args...)...)
		if want := "🚀 /attack is starting on acme/web-app#95, in a new tab. `riposte go acme/web-app#95` takes you there.\n"; code != 0 || text != want {
			t.Errorf("%s: got %d %s", name, code, text)
		}
		if len(term.opened) != 1 || term.opened[0].Prompt != test.prompt || term.opened[0].Folder != filepath.Join(w.deps.Place.Home, "code/web-app") {
			t.Errorf("%s: opened %+v", name, term.opened)
		}
		code, text = w.run(t, "start", "attack", link)
		if code != 0 || !strings.HasPrefix(text, "Claude is on it already.") || len(term.opened) != 1 {
			t.Errorf("%s: the second time, got %d %s", name, code, text)
		}
	}
}

func TestStartNothing(t *testing.T) {
	t.Parallel()
	w, term := withTerminal(t, settings)
	for name, test := range map[string]struct {
		args []string
		code int
		text string
	}{
		"not mine":  {[]string{"start", "defend", link}, cli.ExitUsage, "acme/web-app#95 is by jonas, so that's `riposte start attack`"},
		"no update": {[]string{"start", "fleche", link}, cli.ExitUsage, "/fleche is only for package updates by bots, and acme/web-app#95 is by jonas, so that's `riposte start attack`"},
		"both":      {[]string{"start", "attack", link, "--auto", "--hold"}, cli.ExitUsage, "can't be used together"},
		"no skill":  {[]string{"start", "parry", link}, cli.ExitUsage, "must be one of"},
		"no number": {[]string{"start", "attack", "acme/web-app"}, cli.ExitUsage, "acme/web-app"},
	} {
		if code, text := w.run(t, test.args...); code != test.code || !strings.Contains(text, test.text) {
			t.Errorf("%s: got %d %s", name, code, text)
		}
	}
	w.pr.Author = aiko
	if code, text := w.run(t, "start", "attack", link); code != cli.ExitUsage || !strings.Contains(text, "is your own pull request") {
		t.Errorf("mine: got %d %s", code, text)
	}
	term.skill = "Merge it."
	if code, text := w.run(t, "start", "defend", link); code != cli.ExitFailed || !strings.Contains(text, "`riposte skills install`") || len(term.opened) != 0 {
		t.Errorf("can't hold: got %d %s", code, text)
	}
	term.skill = "Run `riposte hold`."
	term.err = errors.New("Workspace not trusted")
	if code, text := w.run(t, "start", "defend", link); code != cli.ExitFailed || !strings.Contains(text, "Workspace not trusted") {
		t.Errorf("not trusted: got %d %s", code, text)
	}
	if err := os.Remove(w.deps.Place.Path()); err != nil {
		t.Fatal(err)
	}
	if code, text := w.run(t, "start", "defend", link); code != cli.ExitFailed || !strings.Contains(text, "riposte setup") {
		t.Errorf("no configuration: got %d %s", code, text)
	}
}

// A session that was started by hand is known as soon as the skill has looked at the pull request.
func TestASessionStartedByHand(t *testing.T) {
	t.Parallel()
	w, term := withTerminal(t, settings)
	if _, text := w.run(t, "sessions"); text != "Claude isn't working on any pull request.\n" {
		t.Error(text)
	}
	if code, text := w.run(t, "go", link); code != cli.ExitFailed || text != "Claude isn't working on acme/web-app#95\n" {
		t.Errorf("got %d %s", code, text)
	}
	w.run(t, "state", link, "--role", "reviewer")
	if _, text := w.run(t, "sessions"); !strings.Contains(text, "isn't working") {
		t.Errorf("that was you, not Claude: %s", text)
	}

	w.deps.Inside = cli.Inside{Claude: "abcd", Tab: "block:7"}
	w.run(t, "state", link, "--role", "reviewer")
	term.live = []session.Live{{ID: "abcd", Status: session.Waiting, WaitingFor: "permission prompt"}}
	if _, text := w.run(t, "sessions"); text != "✋ acme/web-app#95  /attack  Claude asks for permission\n" {
		t.Error(text)
	}

	if code, text := w.run(t, "go", link); code != 0 || text != "" {
		t.Errorf("got %d %s", code, text)
	}
	term.step.Advice = "Open the other one."
	if code, text := w.run(t, "go", link); code != 0 || text != "Open the other one.\n" {
		t.Errorf("got %d %s", code, text)
	}
	term.step = session.Step{Run: []string{"claude", "attach", "abcd"}}
	if code, _ := w.run(t, "go"); code != 0 || cmp.Diff(term.step.Run, term.handed) != "" {
		t.Errorf("got %d, and ran %v", code, term.handed)
	}

	w.deps.In = strings.NewReader("n\n")
	if _, text := w.run(t, "stop", link); !strings.HasSuffix(text, "Stop /attack on acme/web-app#95 (Claude asks for permission)? [y/N] It goes on.\n") {
		t.Error(text)
	}
	w.deps.In = strings.NewReader("y\n")
	if code, text := w.run(t, "stop", link); code != 0 || !strings.Contains(text, "Stopped.") {
		t.Errorf("got %d %s", code, text)
	}
	if _, text := w.run(t, "sessions"); !strings.Contains(text, "isn't working") {
		t.Error(text)
	}
}

func TestDoneEndsTheSession(t *testing.T) {
	t.Parallel()
	w, term := withTerminal(t, settings)
	term.live = []session.Live{{ID: "abcd", Status: session.Busy}}
	w.deps.Inside = cli.Inside{Claude: "abcd"}
	w.run(t, "state", link, "--role", "reviewer")
	if _, text := w.run(t, "sessions"); text != "🔧 acme/web-app#95  /attack  Claude is working\n" {
		t.Error(text)
	}
	w.run(t, "done", link)
	if _, text := w.run(t, "sessions"); !strings.Contains(text, "isn't working") {
		t.Error(text)
	}
}

func TestEveryStateHasWords(t *testing.T) {
	t.Parallel()
	w, term := withTerminal(t, settings)
	now := w.deps.Now()
	memory, err := store.Open(t.Context(), filepath.Join(w.deps.Place.Home, "riposte.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = memory.Close() }()
	for i, s := range []struct {
		started, touched time.Time
		status           session.Status
	}{{now, time.Time{}, session.Idle}, {now, now, session.Idle}, {now.Add(-time.Hour), now.Add(-time.Hour), session.Idle}} {
		id := string(rune('a' + i))
		link := session.Link{Ref: pull.Ref{Owner: "acme", Repo: "api", Number: i + 9}, Role: pull.Author, Claude: id, Started: s.started, Touched: s.touched}
		if err := memory.LinkSession(t.Context(), link); err != nil {
			t.Fatal(err)
		}
		term.live = append(term.live, session.Live{ID: id, Status: s.status})
	}
	_, text := w.run(t, "sessions")
	want := "✋ acme/api#11  /defend  Claude stopped\n🚀 acme/api#9   /defend  starting\n👀 acme/api#10  /defend  watching for news\n"
	if diff := cmp.Diff(want, text); diff != "" {
		t.Error(diff)
	}
}

// Every command that the skills use in their rounds says where they run.
func TestTheWaitingCommandsLink(t *testing.T) {
	t.Parallel()
	for command, args := range map[string][]string{
		"watch": {"watch", link, "--role", "author"},
		"hold":  {"hold", link, "--role", "author", "--head", wholeHead, "--text-file"},
	} {
		w, term := withTerminal(t, settings)
		if command == "hold" {
			args = append(args, w.note(t, "Squash into main."))
		}
		w.pr.State = pull.Merged // ends the waiting right away
		w.deps.Inside = cli.Inside{Claude: "abcd"}
		term.live = []session.Live{{ID: "abcd", Status: session.Idle}}
		if code, text := w.run(t, args...); code != 0 {
			t.Fatalf("%s: %s", command, text)
		}
		if _, text := w.run(t, "sessions"); text != "👀 acme/web-app#95  /defend  watching for news\n" {
			t.Errorf("%s: %s", command, text)
		}
	}
}
