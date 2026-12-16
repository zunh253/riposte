package setup_test

import (
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/git"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/setup"
)

var update = flag.Bool("update", false, "write the golden files instead of comparing them")

const home = "/home/aiko"

var now = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

func pr(owner, repo string, number int, title string) pull.Summary {
	return pull.Summary{Ref: pull.Ref{Owner: owner, Repo: repo, Number: number}, Title: title}
}

func folder(path, owner, repo string) git.Folder {
	return git.Folder{Path: path, Repository: pull.Repository{Owner: owner, Name: repo}}
}

// aiko works on three projects and has a look at a few other things.
func aiko() setup.Sources {
	return setup.Sources{
		Recent: func(context.Context, time.Time) ([]pull.Summary, error) {
			return []pull.Summary{
				pr("acme", "web-app", 95, "WEB-311: Mark months"), pr("acme", "web-app", 94, "WEB-310: Round up"), pr("acme", "web-app", 93, "WEB-309: Names"),
				pr("acme", "web-app", 92, "API-12: Use the new limits"), pr("acme", "web-app", 91, "Fix a typo"),
				pr("acme", "api", 40, "API-12: Add limits"), pr("acme", "api", 39, "api-11 Add pages"),
				pr("acme", "web-tools", 3, "WEB-300: Move scripts"),
				pr("acme", "docs", 7, "UTF-8 everywhere"),
				pr("aiko", "dotfiles", 1, "Add a prompt"),
			}, nil
		},
		Folders: func(context.Context) []git.Folder {
			return []git.Folder{
				folder(home+"/code/web-app-2", "acme", "web-app"), folder(home+"/code/web-app", "Acme", "Web-App"),
				folder(home+"/code/backend \"new\"", "acme", "api"), folder("/srv/dotfiles", "aiko", "dotfiles"), folder(home+"/code/other", "acme", "other"),
			}
		},
		Sessions: func(context.Context) ([]string, error) { return []string{"Web-App", "backend \"new\"", "notes"}, nil },
	}
}

func propose(t *testing.T, sources setup.Sources, current *config.Config) setup.Proposal {
	t.Helper()
	proposal, err := setup.Propose(t.Context(), sources, current, home, now)
	if err != nil {
		t.Fatal(err)
	}
	return proposal
}

func TestTheFirstProposal(t *testing.T) {
	t.Parallel()
	proposal := propose(t, aiko(), nil)
	path := filepath.Join("testdata", "first.toml")
	if *update {
		if err := os.WriteFile(path, []byte(proposal.Text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), proposal.Text); diff != "" {
		t.Error(diff)
	}
	if diff := cmp.Diff([]string{"No folder found for acme/docs, acme/web-tools. You'll see their pull requests, but can't start sessions there."}, proposal.Notes); diff != "" {
		t.Error(diff)
	}
	settings, err := config.Parse([]byte(proposal.Text), home, time.UTC)
	if err != nil {
		t.Fatalf("the proposal has a mistake: %v", err)
	}
	// Running it again with its own result changes nothing.
	if again := propose(t, aiko(), &settings); again.Text != "" || !again.Addition {
		t.Errorf("would add %s", again.Text)
	}
}

func TestOnlyWhatIsMissingIsAdded(t *testing.T) {
	t.Parallel()
	current, err := config.Parse([]byte(`
owners = ["acme"]
[[team]]
key = "WEB"
[[repo]]
name = "acme/web-app"
folder = "/somewhere/else"
`), home, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	proposal := propose(t, aiko(), &current)
	want := setup.Proposal{
		Addition: true,
		Text: `
[[team]]
key = "API"
repos = ["acme/api"]
finish = "hold"

[[repo]]
name = "acme/api"
folder = "~/code/backend \"new\""
rex_session = "backend \"new\""
`,
		Notes: []string{
			"You also have pull requests in aiko. Add it to owners to see them.",
			"No folder found for acme/docs, acme/web-tools. You'll see their pull requests, but can't start sessions there.",
		},
	}
	if diff := cmp.Diff(want, proposal); diff != "" {
		t.Error(diff)
	}
}

func TestWithoutAnythingToGoBy(t *testing.T) {
	t.Parallel()
	sources := aiko()
	sources.Recent = func(context.Context, time.Time) ([]pull.Summary, error) { return nil, nil }
	if _, err := setup.Propose(t.Context(), sources, nil, home, now); !errors.Is(err, setup.ErrNothingFound) {
		t.Errorf("got %v", err)
	}
	sources.Recent = func(_ context.Context, since time.Time) ([]pull.Summary, error) {
		return nil, errors.New("offline since " + since.Format(time.DateOnly))
	}
	if _, err := setup.Propose(t.Context(), sources, nil, home, now); err == nil || err.Error() != "offline since 2026-09-15" {
		t.Errorf("got %v", err)
	}
	sources = aiko()
	sources.Sessions = func(context.Context) ([]string, error) { return nil, errors.New("no Rex") }
	if proposal := propose(t, sources, nil); strings.Contains(proposal.Text, "rex_session") {
		t.Error("there can't be a session without Rex")
	}
}

// Names of folders and sessions can contain anything.
func TestOddNamesStayIntact(t *testing.T) {
	t.Parallel()
	for _, name := range []string{`quo"te`, `back\slash`, "tab\tnew\nline", "häuser 🏠", "bell\x07"} {
		sources := aiko()
		sources.Folders = func(context.Context) []git.Folder { return []git.Folder{folder(home+"/"+name, "acme", "api")} }
		sources.Sessions = func(context.Context) ([]string, error) { return []string{name}, nil }
		settings, err := config.Parse([]byte(propose(t, sources, nil).Text), home, time.UTC)
		if err != nil {
			t.Errorf("%q: %v", name, err)
			continue
		}
		if repo, _ := settings.Repo(pull.Repository{Owner: "acme", Name: "api"}); repo.Folder != home+"/"+name || repo.RexSession != name {
			t.Errorf("%q: got %q", name, repo)
		}
	}
}
