package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/store"
)

const archived = "Should the export include archived items?\nMina expects them.\n- Leave them out: as today\n- Include them: what Mina asked for\n"

// answer closes a question in another process, as the dashboard does.
func (w *world) answer(t *testing.T, id int64, outcome question.Outcome, answer string) {
	t.Helper()
	dashboard, err := store.Open(t.Context(), filepath.Join(w.deps.Place.Home, "riposte.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dashboard.Close() }()
	if err := dashboard.EndQuestion(t.Context(), id, outcome, answer, w.deps.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestAQuestionAndItsAnswer(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	ask := func(text string, more ...string) (int, string) {
		return w.run(t, append([]string{"ask", link, "--role", "reviewer", "--text-file", w.note(t, text)}, more...)...)
	}
	has := func(text string, parts ...string) {
		t.Helper()
		for _, part := range parts {
			if !strings.Contains(text, part) {
				t.Errorf("%q is missing in:\n%s", part, text)
			}
		}
	}
	state := func() string {
		t.Helper()
		_, text := w.run(t, "state", link, "--role", "reviewer")
		return text
	}

	code, text := ask(archived)
	if want := "ASKED question 1. Go on with everything that doesn't depend on it, then `watch`: it ends when the answer arrives.\n"; code != 0 || text != want {
		t.Errorf("got %d %s", code, text)
	}
	_, _ = ask("Approve it?\n- Yes\n- No")
	_, _ = ask("Keep the name?\n- Yes\n- No")
	has(state(), "\nWaiting for the user's answer:\n  - question 1, asked Mon 14 Dec 14:20: Should the export include archived items?\n  - question 2,", "  - question 3,")

	// Answers come before everything else, and only once.
	w.answer(t, 1, question.Answered, "Include them, but marked as archived")
	w.answer(t, 2, question.Left, "")
	_, text = w.run(t, "watch", link, "--role", "reviewer")
	const first = `ANSWER to question 1: Should the export include archived items?
The user says: Include them, but marked as archived

ANSWER to question 2: Approve it?
The user leaves it to you. Go with your recommendation: Yes

WEB-311 Mark months`
	if !strings.HasPrefix(text, first) {
		t.Errorf("got:\n%s", text)
	}
	if text = state(); strings.Contains(text, "ANSWER") || strings.Contains(text, "question 1") {
		t.Errorf("told twice:\n%s", text)
	}

	code, text = ask("Mina and Jonas agreed on the old name.", "--settled", "3")
	if code != 0 || text != "Question 3 is closed.\n" {
		t.Errorf("got %d %s", code, text)
	}
	if text = state(); strings.Contains(text, "Waiting for the user") {
		t.Errorf("nothing is open any more:\n%s", text)
	}
	_, text = w.run(t, "history", link)
	has(text, "Claude asked: Should the export include archived items?", "Aiko (aiko) answered: Include them, but marked as archived", "Aiko (aiko) left it to Claude: Yes", "Claude closed the question: Mina and Jonas agreed on the old name.")
}

func TestAskTheWrongWay(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	for text, test := range map[string]struct {
		more []string
		code int
		want string
	}{
		"Keep it?":        {nil, cli.ExitUsage, "that's no question yet: it needs 2 to 4 options"},
		" ":               {nil, cli.ExitUsage, "is empty"},
		"They agreed.":    {[]string{"--settled", "7"}, cli.ExitUsage, "acme/web-app#95 has no question 7"},
		"They all agreed": {[]string{"--settled", "x"}, cli.ExitUsage, "--settled"},
	} {
		code, got := w.run(t, append([]string{"ask", link, "--role", "author", "--text-file", w.note(t, text)}, test.more...)...)
		if code != test.code || !strings.Contains(got, test.want) {
			t.Errorf("%q: got %d %s", text, code, got)
		}
	}
}

func TestAMergeClosesQuestions(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.run(t, "ask", link, "--role", "author", "--text-file", w.note(t, archived))
	w.pr.State = pull.Merged
	if _, text := w.run(t, "state", link, "--role", "author"); strings.Contains(text, "Waiting for the user") {
		t.Errorf("still open after the merge:\n%s", text)
	}
	code, text := w.run(t, "ask", link, "--role", "author", "--settled", "1", "--text-file", w.note(t, "Late."))
	if diff := cmp.Diff("this question isn't open any more\n", text); diff != "" || code != cli.ExitFailed {
		t.Errorf("got %d %s", code, diff)
	}
}

func TestOnlyOneTellsTheUser(t *testing.T) {
	t.Parallel()
	const dashboard, claude = "NOTIFICATIONS: the dashboard is open and tells the user. Don't send any yourself.\n", "NOTIFICATIONS: yours to send, with PushNotification.\n"
	for name, test := range map[string]struct {
		settings string
		session  string
		open     bool
		want     string
	}{
		"no dashboard":       {settings, "abcd", false, claude},
		"the dashboard does": {settings, "abcd", true, dashboard},
		"on the phone too":   {settings + "\n[alerts]\nphone = true\n", "abcd", true, claude},
		"not for people":     {settings, "", true, ""},
	} {
		w, _ := withTerminal(t, test.settings)
		w.deps.Inside.Claude = test.session
		memory, err := w.deps.Memory(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if test.open {
			if err := memory.DashboardHere(t.Context(), w.deps.Now()); err != nil {
				t.Fatal(err)
			}
		}
		if err := memory.Close(); err != nil {
			t.Fatal(err)
		}
		_, out := w.run(t, "state", link, "--role", "reviewer")
		if _, line, found := strings.Cut(out, "NOTIFICATIONS"); (found || test.want != "") && "NOTIFICATIONS"+line != test.want {
			t.Errorf("%s: got %s", name, out)
		}
		_, out = w.run(t, "ask", link, "--role", "reviewer", "--text-file", w.note(t, "Round up?\n- Yes\n- No"))
		if !strings.HasSuffix(out, test.want) || test.want == "" && strings.Contains(out, "NOTIFICATIONS") {
			t.Errorf("%s: got %s", name, out)
		}
	}
}
