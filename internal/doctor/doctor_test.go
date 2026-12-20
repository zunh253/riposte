package doctor_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/doctor"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/skills"
)

var api = pull.Repository{Owner: "acme", Name: "api"}

// healthy is a computer where everything works.
func healthy(t *testing.T) doctor.Parts {
	t.Helper()
	folder := t.TempDir()
	if err := os.Chmod(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	return doctor.Parts{
		Viewer: func(context.Context) (pull.Person, error) { return pull.Person{Login: "aiko"}, nil },
		Run: func(_ context.Context, name string, _ ...string) ([]byte, error) {
			return []byte(name + " 1.2\nmore\n"), nil
		},
		Config: func() (config.Config, error) {
			return config.Config{Teams: board.Teams{{Key: "API"}}, Repos: []config.Repo{{Name: api, Folder: folder}}}, nil
		},
		Origin:  func(context.Context, string) (pull.Repository, error) { return api, nil },
		Private: []string{folder, filepath.Join(folder, "missing")},
		InRex:   true,
		Skills: func() ([]skills.Skill, error) {
			return []skills.Skill{{Name: "attack", State: skills.Edited}, {Name: "defend", State: skills.Current}, {Name: "riposte", State: skills.Current}}, nil
		},
	}
}

func without(missing string) func(context.Context, string, ...string) ([]byte, error) {
	return func(_ context.Context, name string, args ...string) ([]byte, error) {
		if strings.HasPrefix(name+" "+strings.Join(args, " "), missing) {
			return nil, errors.New(missing + " isn't installed")
		}
		return []byte("1.2"), nil
	}
}

func TestEverythingWorks(t *testing.T) {
	t.Parallel()
	want := []doctor.Finding{
		{Part: "GitHub", Text: "signed in as aiko"},
		{Part: "GitHub CLI", Text: "gh 1.2"},
		{Part: "Claude Code", Text: "claude 1.2"},
		{Part: "Skills", Text: "/attack, /defend and /riposte are up to date"},
		{Part: "Terminal", Text: "Rex, so sessions open as tabs"},
		{Part: "Configuration", Text: "1 team, 1 repository"},
		{Part: "Privacy", Text: "only you can read Riposte's files"},
	}
	if diff := cmp.Diff(want, doctor.Check(t.Context(), healthy(t))); diff != "" {
		t.Error(diff)
	}
}

func TestSaysWhoFinishesByItself(t *testing.T) {
	t.Parallel()
	parts := healthy(t)
	parts.Config = func() (config.Config, error) {
		return config.Config{Teams: board.Teams{{Key: "WEB", Finish: board.Auto}, {Key: "API", Finish: board.Hold}, {Key: "KIT", Finish: board.Auto}}}, nil
	}
	want := []doctor.Finding{{Part: "Configuration", Text: "3 teams, 0 repositories. Claude merges and approves by itself for WEB and KIT"}}
	if diff := cmp.Diff(want, parts.Configuration(t.Context())); diff != "" {
		t.Error(diff)
	}
}

func TestWhatCanBeWrong(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		breaks func(*testing.T, *doctor.Parts)
		level  doctor.Level
		text   string
		fix    string
	}{
		"signed out": {func(_ *testing.T, p *doctor.Parts) {
			p.Viewer = func(context.Context) (pull.Person, error) { return pull.Person{}, pull.ErrSignedOut }
		}, doctor.Problem, "you're signed out", "gh auth login"},
		"offline": {func(_ *testing.T, p *doctor.Parts) {
			p.Viewer = func(context.Context) (pull.Person, error) { return pull.Person{}, errors.New("can't connect") }
		}, doctor.Problem, "can't connect", "without GitHub"},
		"no gh":      {func(_ *testing.T, p *doctor.Parts) { p.Run = without("gh") }, doctor.Problem, "gh isn't installed", "cli.github.com"},
		"old gh":     {func(_ *testing.T, p *doctor.Parts) { p.Run = without("gh event") }, doctor.Hint, "can't listen for events", "Update it"},
		"no claude":  {func(_ *testing.T, p *doctor.Parts) { p.Run = without("claude") }, doctor.Problem, "claude isn't installed", "claude.com"},
		"old claude": {func(_ *testing.T, p *doctor.Parts) { p.Run = without("claude agents") }, doctor.Problem, "can't list its sessions", "claude update"},
		"no skills": {func(_ *testing.T, p *doctor.Parts) {
			p.Skills = func() ([]skills.Skill, error) { return []skills.Skill{{Name: "attack"}, {Name: "defend"}}, nil }
		}, doctor.Problem, "/attack and /defend missing", "skills install"},
		"no flèche": {func(_ *testing.T, p *doctor.Parts) {
			p.Skills = func() ([]skills.Skill, error) {
				return []skills.Skill{{Name: "attack", State: skills.Current}, {Name: "defend", State: skills.Current}, {Name: "fleche"}, {Name: "riposte", State: skills.Current}}, nil
			}
		}, doctor.Problem, "/fleche missing", "skills install"},
		"no helper": {func(_ *testing.T, p *doctor.Parts) {
			p.Skills = func() ([]skills.Skill, error) {
				return []skills.Skill{{Name: "defend", State: skills.Current}, {Name: "riposte"}}, nil
			}
		}, doctor.Hint, "/riposte missing", "skills install"},
		"old skills": {func(_ *testing.T, p *doctor.Parts) {
			p.Skills = func() ([]skills.Skill, error) {
				return []skills.Skill{{Name: "defend", State: skills.Outdated, Stale: true}}, nil
			}
		}, doctor.Hint, "/defend from another version", "skills install"},
		"no helper and old skills": {func(_ *testing.T, p *doctor.Parts) {
			p.Skills = func() ([]skills.Skill, error) {
				return []skills.Skill{{Name: "attack", State: skills.Outdated, Stale: true}, {Name: "defend", State: skills.Current}, {Name: "riposte"}}, nil
			}
		}, doctor.Hint, "/riposte missing, /attack from another version", "skills install"},
		"one missing, one old": {func(_ *testing.T, p *doctor.Parts) {
			p.Skills = func() ([]skills.Skill, error) {
				return []skills.Skill{{Name: "attack"}, {Name: "defend", State: skills.Outdated, Stale: true}}, nil
			}
		}, doctor.Problem, "/attack missing, /defend from another version", "skills install"},
		"unreadable skills": {func(_ *testing.T, p *doctor.Parts) {
			p.Skills = func() ([]skills.Skill, error) { return nil, errors.New("no access") }
		}, doctor.Problem, "no access", "skills install"},
		"not in Rex": {func(_ *testing.T, p *doctor.Parts) { p.InRex = false }, doctor.Hint, "this isn't it", "Open Riposte in Rex"},
		"no Rex":     {func(_ *testing.T, p *doctor.Parts) { p.InRex, p.Run = false, without("rex") }, doctor.Hint, "in the background", "With Rex"},
		"no configuration": {func(_ *testing.T, p *doctor.Parts) {
			p.Config = func() (config.Config, error) { return config.Config{}, config.ErrMissing }
		}, doctor.Problem, "there's none yet", "riposte setup"},
		"broken configuration": {func(_ *testing.T, p *doctor.Parts) {
			p.Config = func() (config.Config, error) { return config.Config{}, errors.New("line 3: typo") }
		}, doctor.Problem, "line 3: typo", "editor"},
		"folder is gone": {func(_ *testing.T, p *doctor.Parts) {
			p.Config = func() (config.Config, error) {
				return config.Config{Repos: []config.Repo{{Name: api, Folder: "/nowhere"}}}, nil
			}
		}, doctor.Hint, "/nowhere isn't there", "Correct its folder"},
		"no clone": {func(_ *testing.T, p *doctor.Parts) {
			p.Origin = func(context.Context, string) (pull.Repository, error) {
				return pull.Repository{}, errors.New("no remote")
			}
		}, doctor.Hint, "is no clone", "Correct its folder"},
		"wrong clone": {func(_ *testing.T, p *doctor.Parts) {
			p.Origin = func(context.Context, string) (pull.Repository, error) {
				return pull.Repository{Owner: "acme", Name: "web-app"}, nil
			}
		}, doctor.Hint, "is a clone of acme/web-app", "Correct its folder"},
		"open files": {func(t *testing.T, p *doctor.Parts) {
			t.Helper()
			if err := os.Chmod(p.Private[0], 0o755); err != nil {
				t.Fatal(err)
			}
		}, doctor.Hint, "others on this computer may read", "chmod go= "},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			parts := healthy(t)
			test.breaks(t, &parts)
			var wrong []doctor.Finding
			for _, finding := range doctor.Check(t.Context(), parts) {
				if finding.Level != doctor.Good {
					wrong = append(wrong, finding)
				}
			}
			if len(wrong) != 1 || wrong[0].Level != test.level || !strings.Contains(wrong[0].Text, test.text) || !strings.Contains(wrong[0].Fix, test.fix) {
				t.Errorf("got %+v", wrong)
			}
		})
	}
}
