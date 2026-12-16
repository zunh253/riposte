package cli_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/store"
)

const teams = settings + "\n[[team]]\nkey = \"API\"\n"

// listed are pull requests for every part of the list.
func listed() []pull.PR {
	at := func(d time.Duration) time.Time { return noon.Add(-d) }
	plain := func(repo string, number int, title string, author pull.Person, opened time.Duration) pull.PR {
		return pull.PR{
			Ref: pull.Ref{Owner: "acme", Repo: repo, Number: number}, Title: title, State: pull.Open, Me: aiko, Author: author, Pusher: author,
			Opened: at(opened), PushedAt: at(opened), Head: "3f9c2ab", Base: "main", Mergeable: pull.MergeableYes, Status: pull.StatusBlocked,
		}
	}
	approved := plain("design-kit", 166, "KIT-205 Tooltips for touch screens", aiko, 50*time.Hour)
	approved.Status, approved.Opinions = pull.StatusClean, []pull.Review{{Author: mina, Verdict: pull.Approved, At: at(time.Hour)}}
	asked := plain("api", 121, "API-9 Rate limit the export", mina, 80*time.Hour)
	asked.Requested, asked.Requests = []pull.Person{aiko}, []pull.Request{{Of: aiko, At: at(75 * time.Hour)}}
	question := plain("web-app", 95, "WEB-311 Mark months held at the floor", jonas, 20*time.Hour)
	waiting := plain("web-app", 88, "WEB-300 Faster first paint", aiko, 30*time.Hour)
	waiting.Requested, waiting.Requests = []pull.Person{mina}, []pull.Request{{Of: mina, At: at(26 * time.Hour)}}
	merged := plain("api", 109, "API-7 Cache the exchange rates", aiko, 50*time.Hour)
	merged.State, merged.MergedAt = pull.Merged, at(2*time.Hour)
	merged.Threads = []pull.Thread{{Resolved: true, Comments: []pull.Comment{{Author: mina, Body: "Why?", At: at(40 * time.Hour)}}}}
	return []pull.PR{approved, asked, question, waiting, merged}
}

func TestList(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	w.listed = listed()
	if code, out := w.run(t, "list"); code != cli.ExitFine {
		t.Errorf("got %d %s", code, out)
	} else {
		golden(t, "list", out)
	}
	if _, out := w.run(t, "list", "--team", "api"); strings.Contains(out, "web-app") || !strings.Contains(out, "api#121") {
		t.Errorf("one team: %s", out)
	}
	if code, out := w.run(t, "list", "--team", "NO"); code != cli.ExitUsage || !strings.Contains(out, `there's no team "NO"`) {
		t.Errorf("no such team: got %d %s", code, out)
	}

	code, out := w.run(t, "list", "--json")
	if code != cli.ExitFine || !json.Valid([]byte(out)) {
		t.Fatalf("got %d %s", code, out)
	}
	golden(t, "list-json", out)
}

func TestListShowsQuestions(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	w.listed = listed()
	memory, err := w.deps.Memory(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := memory.Ask(t.Context(), question.Question{Ref: ref, Role: pull.Reviewer, Text: "Round up?", Options: []string{"Yes", "No"}, Asked: noon}); err != nil {
		t.Fatal(err)
	}
	if err := memory.Close(); err != nil {
		t.Fatal(err)
	}
	if _, out := w.run(t, "list"); !strings.Contains(out, "by jonas: Claude asks: Round up?, 20 min.") {
		t.Errorf("got %s", out)
	}
}

func TestListWithoutAnything(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	if code, out := w.run(t, "list"); code != cli.ExitFine || out != "Nobody's waiting for you.\n" {
		t.Errorf("got %d %s", code, out)
	}
	if code, out := w.run(t, "list", "--json"); code != cli.ExitFine || !strings.Contains(out, `"pull_requests": []`) {
		t.Errorf("got %d %s", code, out)
	}
	if code, out := newWorld(t).run(t, "list"); code != cli.ExitFailed || !strings.Contains(out, "riposte setup") {
		t.Errorf("no configuration: got %d %s", code, out)
	}
}

func TestListWhenSomethingIsWrong(t *testing.T) {
	t.Parallel()
	w, _ := withTerminal(t, teams)
	w.listed = listed()
	w.err = errors.New("offline")
	if code, out := w.run(t, "list"); code != cli.ExitFailed || out != "offline\n" {
		t.Errorf("nothing known: got %d %s", code, out)
	}
	w.err = nil
	w.run(t, "list")
	w.err = errors.New("offline")
	if code, out := w.run(t, "list", "--known"); code != cli.ExitFine || !strings.Contains(out, "design-kit#166") {
		t.Errorf("known: got %d %s", code, out)
	}
	w.deps.Now = func() time.Time { return noon.Add(time.Hour) }
	if code, out := w.run(t, "list"); code != cli.ExitFailed || !strings.Contains(out, "design-kit#166") || !strings.Contains(out, "this list is from Mon 14 Dec 14:20: offline") {
		t.Errorf("offline: got %d %s", code, out)
	}

	w.err = nil
	memory, err := store.Open(t.Context(), filepath.Join(w.deps.Place.Home, "riposte.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := memory.LinkSession(t.Context(), session.Link{Ref: ref, Role: pull.Reviewer, Claude: "5f0c", Started: noon, Touched: noon}); err != nil {
		t.Fatal(err)
	}
	if err := memory.Close(); err != nil {
		t.Fatal(err)
	}
	desk := w.deps.Desk
	w.deps.Desk = func(memory session.Memory, settings config.Config) session.Desk {
		d := desk(memory, settings)
		d.Running = func(context.Context) ([]session.Live, error) { return nil, errors.New("no Claude Code here") }
		return d
	}
	if code, out := w.run(t, "list"); code != cli.ExitFailed || !strings.Contains(out, "design-kit#166") || !strings.Contains(out, "no Claude Code here") {
		t.Errorf("no Claude Code: got %d %s", code, out)
	}
}
