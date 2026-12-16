package cli_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/doctor"
	"github.com/zunh253/riposte/internal/pull"
)

func TestConfigDocsAndPath(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	code, out := w.run(t, "config", "docs")
	if code != cli.ExitFine || !strings.HasPrefix(out, "# Configuration\n") || !strings.Contains(out, "| `respond_within` |") {
		t.Errorf("got %d %s", code, out)
	}
	if strings.Contains(out, "](product.md") || !strings.Contains(out, "](https://github.com/zunh253/riposte/blob/main/docs/product.md#") {
		t.Error("links to other pages should work from anywhere")
	}
	if code, out := w.run(t, "config", "path"); code != cli.ExitFine || out != w.deps.Place.Path()+"\n" {
		t.Errorf("got %d %s", code, out)
	}
}

func TestConfigCheck(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		text string // nothing means that there's no file
		code int
		want string
	}{
		"fine":         {settings, cli.ExitFine, "✅ Configuration  1 team, 1 repository\n"},
		"auto":         {settings + "[[team]]\nkey = \"API\"\nfinish = \"auto\"\n", cli.ExitFine, "2 teams, 1 repository. Claude merges and approves by itself for API\n"},
		"a mistake":    {"owners = [\"acme\"]\n[alerts]\nqiet = \"18:00-08:30\"\n", cli.ExitFailed, "line 3: there's no setting \"alerts.qiet\". Did you mean \"quiet\"?"},
		"no file":      {"", cli.ExitFailed, "there's none yet\n                  Run `riposte setup`."},
		"wrong folder": {strings.Replace(settings, "web-app\"\nfolder", "gone\"\nfolder", 1), cli.ExitFine, "💡 acme/gone"},
	} {
		w, _ := withTerminal(t, test.text)
		path := w.deps.Place.Path()
		if test.text == "" {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.MkdirAll(filepath.Join(w.deps.Place.Home, "code", "web-app"), 0o700); err != nil {
			t.Fatal(err)
		}
		w.deps.Parts = doctor.Parts{
			Config: func() (config.Config, error) { return config.Load(path, w.deps.Place.Home, time.UTC) },
			Origin: func(context.Context, string) (pull.Repository, error) {
				return pull.Repository{Owner: "acme", Name: "web-app"}, nil
			},
		}
		code, out := w.run(t, "config", "check")
		if code != test.code || !strings.Contains(out, test.want) {
			t.Errorf("%s: got %d\n%s", name, code, out)
		}
		if after, err := os.ReadFile(path); string(after) != test.text {
			t.Errorf("%s: the file changed (%v)", name, err)
		}
	}
}
