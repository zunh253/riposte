package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/week"
)

const everything = `
owners = ["acme"]
update_bots = ["acme-renovate"]

[me]
work_days = ["mon", "Tue"]
work_hours = "08:30-16:30"
respond_within = "4h"
days_off = ["2026-12-24"]

[[team]]
key = "web"
repos = ["acme/web-app"]

[[team]]
key = "API"
repos = ["acme/api"]
finish = "auto"

[[repo]]
name = "acme/web-app"
folder = "~/code/web-app"
rex_session = "web"

[[repo]]
name = "acme/api"
folder = "/srv/api/"

[alerts]
phone = true
notify = false
quiet = "18:00-08:00"

[look]
motion = false
`

func parse(text string) (config.Config, error) {
	return config.Parse([]byte(text), "/home/aiko", time.UTC)
}

func TestParseEverything(t *testing.T) {
	t.Parallel()
	got, err := parse(everything)
	if err != nil {
		t.Fatal(err)
	}
	clock := func(hour, minute int) week.Clock {
		return week.Clock(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
	}
	web, api := pull.Repository{Owner: "acme", Name: "web-app"}, pull.Repository{Owner: "acme", Name: "api"}
	want := config.Config{
		Owners:     []string{"acme"},
		UpdateBots: pull.UpdateBots{"acme-renovate"},
		Teams:      board.Teams{{Key: "WEB", Repos: []pull.Repository{web}, Finish: board.Hold}, {Key: "API", Repos: []pull.Repository{api}, Finish: board.Auto}},
		Repos:      []config.Repo{{Name: web, Folder: "/home/aiko/code/web-app", RexSession: "web"}, {Name: api, Folder: "/srv/api", RexSession: "api"}},
		Calendar: week.Calendar{
			Days: map[time.Weekday]bool{time.Monday: true, time.Tuesday: true}, Hours: week.Span{From: clock(8, 30), To: clock(16, 30)},
			Off: map[week.Date]bool{{Year: 2026, Month: time.December, Day: 24}: true},
		},
		RespondWithin: 4 * time.Hour,
		Keys:          config.DefaultKeys(),
		Alerts:        config.Alerts{Sound: true, Phone: true, Quiet: week.Span{From: clock(18, 0), To: clock(8, 0)}},
		Look:          config.Look{Emoji: true},
	}
	zone := cmp.FilterPath(func(p cmp.Path) bool { return p.Last().String() == ".Zone" }, cmp.Ignore())
	if diff := cmp.Diff(want, got, zone); diff != "" {
		t.Error(diff)
	}
	if repo, ok := got.Repo(pull.Repository{Owner: "Acme", Name: "API"}); !ok || repo.Folder != "/srv/api" {
		t.Errorf("got %v, %v", repo, ok)
	}
}

func TestTheSmallestFileHasDefaults(t *testing.T) {
	t.Parallel()
	got, err := parse(`owners = ["acme"]`)
	if err != nil {
		t.Fatal(err)
	}
	if got.RespondWithin != 8*time.Hour || len(got.Calendar.Days) != 5 || got.Calendar.Days[time.Sunday] || !got.Alerts.Notify || !got.Look.Emoji {
		t.Errorf("got %+v", got)
	}
	if _, found := got.Repo(pull.Repository{Owner: "acme", Name: "api"}); found {
		t.Error("found a repository that isn't there")
	}
}

func TestMistakesNameTheLineAndTheFix(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ file, want string }{
		"typo":             {"owners = [\"acme\"]\n[me]\nrespond_witin = \"8h\"", `line 3: there's no setting "me.respond_witin". Did you mean "respond_within"?`},
		"typo in a list":   {"owners = [\"acme\"]\n[[team]]\nkey = \"WEB\"\nfinsh = \"auto\"", `line 4: there's no setting "team.finsh". Did you mean "finish"?`},
		"typo in a table":  {"owners = [\"acme\"]\n[alert]\nsound = true", `line 2: there's no setting "alert". Did you mean "alerts"?`},
		"nothing close":    {"owners = [\"acme\"]\ncolor = 1", `line 2: there's no setting "color"`},
		"wrong kind":       {"owners = [\"acme\"]\n[alerts]\nsound = \"loud\"", `line 3: "alerts.sound" has the wrong kind of value`},
		"no TOML":          {"owners = [\"acme\"]\n[me\n", "line 2: "},
		"empty":            {"", `"owners" is missing`},
		"odd owner":        {"\nowners = [\"ac me\"]", "line 2: "},
		"odd update bot":   {"owners = [\"acme\"]\nupdate_bots = [\"re novate\"]", `line 2: "re novate" is no GitHub login`},
		"odd day":          {"owners = [\"acme\"]\n[me]\nwork_days = [\"mo\"]", `line 3: "mo" is no day`},
		"odd hours":        {"owners = [\"acme\"]\n[me]\nwork_hours = \"9-17\"", `line 3: "9-17" is no span of time`},
		"night shift":      {"owners = [\"acme\"]\n[me]\nwork_hours = \"22:00-06:00\"", "line 3: working hours can't go past midnight"},
		"odd time":         {"owners = [\"acme\"]\n[me]\nrespond_within = \"8\"", `line 3: "8" is no length of time`},
		"odd date":         {"owners = [\"acme\"]\n[me]\ndays_off = [\"24.12.2026\"]", `line 3: "24.12.2026" is no date`},
		"odd quiet":        {"owners = [\"acme\"]\n[alerts]\nquiet = \"night\"", `line 3: "night" is no span of time`},
		"team without key": {"owners = [\"acme\"]\n[[team]]\nfinish = \"auto\"", `line 2: a team needs a "key"`},
		"team twice":       {"owners = [\"acme\"]\n[[team]]\nkey = \"WEB\"\n[[team]]\nkey = \"web\"", `line 5: the team "web" is here twice`},
		"odd finish":       {"owners = [\"acme\"]\n[[team]]\nkey = \"WEB\"\nfinish = \"yes\"", `line 4: "finish" is "yes", but has to be "hold" or "auto"`},
		"odd team repo":    {"owners = [\"acme\"]\n[[team]]\nkey = \"WEB\"\nrepos = [\"web-app\"]", `line 4: "web-app" is no repository`},
		"repo, no name":    {"owners = [\"acme\"]\n[[repo]]\nfolder = \"/srv\"", `line 2: a repo needs a "name"`},
		"repo, no folder":  {"owners = [\"acme\"]\n[[repo]]\nname = \"acme/api\"", `line 2: the "folder" of acme/api`},
		"relative folder":  {"owners = [\"acme\"]\n[[repo]]\nname = \"acme/api\"\nfolder = \"code\"", `line 4: the "folder" of acme/api: "code" has to start with / or ~/`},
		"repo twice":       {"owners = [\"acme\"]\n[[repo]]\nname = \"acme/api\"\nfolder = \"/a\"\n[[repo]]\nname = \"Acme/API\"\nfolder = \"/b\"", `line 6: the repo "Acme/API" is here twice`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := parse(test.file); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("got %v\nwant %s", err, test.want)
			}
		})
	}
	_, err := parse("[me]\nwork_hours = \"x\"\nrespond_within = \"y\"")
	if err == nil || strings.Count(err.Error(), "\n") != 2 {
		t.Errorf("all the mistakes should be there at once: %v", err)
	}
}

func TestPlaces(t *testing.T) {
	t.Parallel()
	env := map[string]string{}
	place := config.Place{Home: "/home/aiko", Env: func(name string) string { return env[name] }}
	if got := place.Path() + " " + place.Data(); got != "/home/aiko/.config/riposte/config.toml /home/aiko/.local/share/riposte" {
		t.Errorf("got %s", got)
	}
	if got := place.Rex(); got != "/home/aiko/.config/rex/init.lua" {
		t.Errorf("got %s", got)
	}
	env["XDG_CONFIG_HOME"], env["XDG_DATA_HOME"] = "/srv/config", "relative"
	if got := place.Path() + " " + place.Data(); got != "/srv/config/riposte/config.toml /home/aiko/.local/share/riposte" {
		t.Errorf("got %s", got)
	}
	if got := place.Rex(); got != "/srv/config/rex/init.lua" {
		t.Errorf("got %s", got)
	}
	env["REX_CONFIG"] = "/srv/mine.lua"
	if got := place.Rex(); got != "/srv/mine.lua" {
		t.Errorf("got %s", got)
	}
}

func TestCreateAppendAndLoad(t *testing.T) {
	t.Parallel()
	const home = "/home/aiko"
	folder := t.TempDir()
	path := filepath.Join(folder, "riposte", "config.toml")
	if _, err := config.Load(path, home, time.UTC); !errors.Is(err, config.ErrMissing) {
		t.Errorf("got %v", err)
	}
	if err := config.Append(path, everything, home); err == nil {
		t.Error("there's nothing to add to")
	}
	if err := config.Create(path, "owner = 1", home); err == nil || !strings.Contains(err.Error(), "nothing was saved") {
		t.Errorf("got %v", err)
	}
	const first = "owners = [\"acme\"] # mine"
	if err := config.Create(path, first, home); err != nil {
		t.Fatal(err)
	}
	if err := config.Create(path, everything, home); err == nil {
		t.Error("an existing file must stay")
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("got %v, %v", info.Mode(), err)
	}

	// Many people keep their settings in a repository and link to them.
	link := filepath.Join(folder, "link.toml")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := config.Append(link, "\n[[team]]\nkey = \"WEB\"\n", home); err != nil {
		t.Fatal(err)
	}
	if target, err := os.Readlink(link); err != nil || target != path {
		t.Errorf("the link is gone: %s, %v", target, err)
	}
	if text, err := os.ReadFile(path); err != nil || string(text) != first+"\n\n[[team]]\nkey = \"WEB\"\n" {
		t.Errorf("got %q, %v", text, err)
	}
	if err := config.Append(path, "\n[[team]]\nkey = \"WEB\"\n", home); err == nil {
		t.Error("the same team twice is a mistake")
	}
	if got, err := config.Load(path, home, time.UTC); err != nil || len(got.Teams) != 1 {
		t.Errorf("got %v, %v", got, err)
	}

	if err := os.WriteFile(path, []byte("wrong"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(path, home, time.UTC); err == nil || !strings.HasPrefix(err.Error(), path+" has a mistake:\n  line 1: ") {
		t.Errorf("got %v", err)
	}
	if left, err := filepath.Glob(filepath.Join(folder, "riposte", ".config-*")); err != nil || len(left) > 0 {
		t.Errorf("left %v behind, %v", left, err)
	}
}

func TestChangesWhileRunning(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.toml")
	write := func(text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(`owners = ["acme"]`)
	start, err := config.Load(path, "/home/aiko", time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	live := config.Follow(path, "/home/aiko", time.UTC, start)
	for _, step := range []struct {
		name, file string
		changed    bool
		owner      string
		mistake    string
	}{
		{"nothing happened", "", false, "acme", ""},
		{"a good change", `owners = ["acme-labs"]`, true, "acme-labs", ""},
		{"a mistake", "owners = [\"acme-labs\"]\nlok = 1", true, "acme-labs", "line 2"},
		{"still the same mistake", "", false, "acme-labs", ""},
		{"repaired", `owners = ["acme-tools"]`, true, "acme-tools", ""},
	} {
		if step.file != "" {
			write(step.file)
		}
		got, changed, err := live.Refresh()
		if changed != step.changed || got.Owners[0] != step.owner || (err == nil) != (step.mistake == "") || (err != nil && !strings.Contains(err.Error(), step.mistake)) {
			t.Errorf("%s: got %v, %v, %v", step.name, got.Owners, changed, err)
		}
	}
}
