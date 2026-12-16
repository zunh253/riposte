package cli_test

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/doctor"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/skills"
)

func (w *world) settings(t *testing.T) string {
	t.Helper()
	text, err := os.ReadFile(w.deps.Place.Path())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return string(text)
}

func TestSetupSavesOnlyAfterAYes(t *testing.T) {
	t.Parallel()
	for answer, saved := range map[string]bool{"y\n": true, "YES\n": true, "y": true, "n\n": false, "\n": false, "": false, "yeah\n": false} {
		w := newWorld(t)
		w.recent = []pull.Summary{{Ref: ref, Title: "WEB-1: Go"}, {Ref: ref, Title: "WEB-2: On"}}
		w.deps.In = strings.NewReader(answer)
		code, out := w.run(t, "setup")
		if code != cli.ExitFine || !strings.Contains(out, "This would be your "+w.deps.Place.Path()) || !strings.Contains(out, "[[team]]\nkey = \"WEB\"") {
			t.Errorf("%q: ended with %d: %s", answer, code, out)
		}
		if got := w.settings(t) != ""; got != saved || strings.Contains(out, "✅ Saved.") != saved || strings.Contains(out, "Nothing was saved.") == saved {
			t.Errorf("%q: saved %v: %s", answer, got, out)
		}
	}
}

func TestSetupAgainOnlyAdds(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.recent = []pull.Summary{{Ref: ref, Title: "WEB-1: Go"}, {Ref: ref, Title: "WEB-2: On"}}
	const mine = "owners = [ 'acme' ]   # don't touch\n"
	if err := config.Create(w.deps.Place.Path(), mine, w.deps.Place.Home); err != nil {
		t.Fatal(err)
	}
	code, out := w.run(t, "setup", "--yes")
	if code != cli.ExitFine || !strings.Contains(out, "This would go to the end of") || strings.Contains(out, "[y/N]") {
		t.Errorf("ended with %d: %s", code, out)
	}
	first := w.settings(t)
	if !strings.HasPrefix(first, mine+"\n[[team]]") || !strings.Contains(first, `folder = "~/code/web-app"`) {
		t.Errorf("got %s", first)
	}
	if code, out = w.run(t, "setup", "--yes"); code != cli.ExitFine || !strings.Contains(out, "has everything already") || w.settings(t) != first {
		t.Errorf("ended with %d: %s", code, out)
	}
}

func TestSetupLeavesABrokenFileAlone(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	path := w.deps.Place.Path()
	if err := config.Create(path, `owners = ["acme"]`, w.deps.Place.Home); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("owner = 1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, out := w.run(t, "setup", "--yes"); code != cli.ExitFailed || !strings.Contains(out, `Did you mean "owners"?`) || w.settings(t) != "owner = 1" {
		t.Errorf("ended with %d: %s", code, out)
	}
}

func TestSetupReportsProblems(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	if code, out := w.run(t, "setup"); code != cli.ExitFailed || !strings.Contains(out, "no pull requests") {
		t.Errorf("ended with %d: %s", code, out)
	}
	w.deps.GitHub = func() (cli.GitHub, error) { return nil, pull.ErrSignedOut }
	if code, _ := w.run(t, "setup"); code != cli.ExitSignedOut {
		t.Errorf("ended with %d", code)
	}
}

func TestSetupCanBeInterruptedWhileItAsks(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.recent = []pull.Summary{{Ref: ref, Title: "WEB-1: Go"}}
	reader, writer := io.Pipe()
	defer func() { _ = writer.Close() }()
	w.deps.In = reader
	ctx, cancel := context.WithCancel(t.Context())
	w.deps.Out = writerFunc(func(text []byte) (int, error) {
		if strings.Contains(string(text), "[y/N]") {
			cancel()
		}
		return len(text), nil
	})
	if code := cli.Run(ctx, []string{"setup"}, w.deps); code != cli.ExitInterrupted || w.settings(t) != "" {
		t.Errorf("ended with %d, saved %q", code, w.settings(t))
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(text []byte) (int, error) { return f(text) }

func TestDoctor(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.deps.Parts = doctor.Parts{
		Viewer: func(context.Context) (pull.Person, error) { return aiko, nil },
		Run:    func(_ context.Context, name string, _ ...string) ([]byte, error) { return []byte(name + " 1.2"), nil },
		Config: func() (config.Config, error) { return config.Config{}, nil },
		Skills: func() ([]skills.Skill, error) {
			return []skills.Skill{{Name: "attack", State: skills.Current}, {Name: "defend", State: skills.Current}, {Name: "riposte", State: skills.Current}}, nil
		},
	}
	code, out := w.run(t, "doctor")
	golden(t, "doctor-fine", out)
	if code != cli.ExitFine {
		t.Errorf("a hint isn't a failure, but it ended with %d", code)
	}
	w.deps.Parts.Config = func() (config.Config, error) {
		return config.Config{}, errors.New("config.toml has mistakes:\n  line 3: one\n  line 4: two")
	}
	code, out = w.run(t, "doctor")
	golden(t, "doctor-broken", out)
	if code != cli.ExitFailed {
		t.Errorf("ended with %d", code)
	}
}
