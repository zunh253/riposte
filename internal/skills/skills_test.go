package skills_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/skills"
	content "github.com/zunh253/riposte/skills"
)

const first = "---\nname: defend\ndescription: Get it merged.\n---\n\n# Defend\n\nOne\nTwo\nThree\n"

var now = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

func program(t *testing.T, text string) skills.Skills {
	t.Helper()
	home := t.TempDir()
	return skills.Skills{
		Content: fstest.MapFS{"defend/SKILL.md": {Data: []byte(text)}, "skills.go": {}},
		Folder:  filepath.Join(home, "skills"), Backups: filepath.Join(home, "old"), Version: "v1.0.0",
	}
}

func status(t *testing.T, s skills.Skills) skills.Skill {
	t.Helper()
	all, err := s.Status()
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("got %d skills", len(all))
	}
	return all[0]
}

func install(t *testing.T, s skills.Skills) string {
	t.Helper()
	backup, err := s.Install(status(t, s), now)
	if err != nil {
		t.Fatal(err)
	}
	return backup
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestTheLifeOfASkill(t *testing.T) {
	t.Parallel()
	s := program(t, first)
	if got := status(t, s); got.State != skills.Missing || !strings.HasSuffix(got.Path, "/skills/defend/SKILL.md") {
		t.Errorf("got %+v", got)
	}
	if backup := install(t, s); backup != "" {
		t.Errorf("there was nothing to keep, but got %s", backup)
	}
	skill := status(t, s)
	if skill.State != skills.Current || skill.Version != "v1.0.0" || skill.Stale || len(skill.Changes()) != 0 {
		t.Errorf("got %+v", skill)
	}
	if text := read(t, skill.Path); !strings.HasPrefix(text, "---\nname: defend\ndescription: Get it merged.\nmetadata: {riposte: \"v1.0.0 ") || !strings.HasSuffix(text, "\"}\n---\n\n# Defend\n\nOne\nTwo\nThree\n") {
		t.Errorf("got %s", text)
	}

	// A new version of the program, with the same text: nothing to do.
	s.Version = "v1.1.0"
	if got := status(t, s); got.State != skills.Current {
		t.Errorf("got %+v", got)
	}
	// And with a new text.
	s.Content = fstest.MapFS{"defend/SKILL.md": {Data: []byte(strings.Replace(first, "Two\n", "Two!\n", 1))}}
	skill = status(t, s)
	if skill.State != skills.Outdated || !skill.Stale || skill.Protected() {
		t.Errorf("got %+v", skill)
	}
	if diff := cmp.Diff([]string{"-   9  Two", "+   9  Two!"}, skill.Changes()); diff != "" {
		t.Error(diff)
	}
	if backup := install(t, s); backup != "" || status(t, s).State != skills.Current {
		t.Errorf("got the backup %q and %+v", backup, status(t, s))
	}

	// Somebody edits it, and a new version comes out.
	mine := strings.Replace(read(t, skill.Path), "Three", "Three, and be nice", 1)
	if err := os.WriteFile(skill.Path, []byte(mine), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := status(t, s); got.State != skills.Edited || got.Stale || !got.Protected() {
		t.Errorf("got %+v", got)
	}
	s.Content = fstest.MapFS{"defend/SKILL.md": {Data: []byte(first)}}
	if got := status(t, s); got.State != skills.Edited || !got.Stale || got.Version != "v1.1.0" {
		t.Errorf("got %+v", got)
	}
	backup := install(t, s)
	if read(t, backup) != mine || filepath.Base(backup) != "defend-2026-12-14-120000.md" || status(t, s).State != skills.Current {
		t.Errorf("got %s: %s", backup, read(t, backup))
	}
}

// Before there was Riposte, the skill may have had a script that a session is still using.
func TestASkillFromSomewhereElse(t *testing.T) {
	t.Parallel()
	s := program(t, first)
	script := filepath.Join(s.Folder, "defend", "scripts", "pr.py")
	if err := os.MkdirAll(filepath.Dir(script), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, text := range map[string]string{script: "print()", filepath.Join(s.Folder, "defend", "SKILL.md"): "My own skill"} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	skill := status(t, s)
	if skill.State != skills.Foreign || !skill.Protected() || skill.Changes()[0] != "-   1  My own skill" {
		t.Errorf("got %+v", skill)
	}
	if backup := install(t, s); read(t, backup) != "My own skill" {
		t.Errorf("got %s", read(t, backup))
	}
	if read(t, script) != "print()" {
		t.Error("the script is gone")
	}
}

func TestTheRealSkillsAreInTheProgram(t *testing.T) {
	t.Parallel()
	s := program(t, "")
	s.Content = content.Content
	s.Version = `odd "version\ with spaces`
	all, err := s.Status()
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, skill := range all {
		names = append(names, skill.Name)
		if _, err := s.Install(skill, now); err != nil {
			t.Fatal(err)
		}
	}
	if diff := cmp.Diff([]string{"attack", "defend", "fleche", skills.Helper}, names); diff != "" {
		t.Error(diff)
	}
	again, err := s.Status()
	if err != nil {
		t.Fatal(err)
	}
	for _, skill := range again {
		text := read(t, skill.Path)
		header, _, found := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
		if skill.State != skills.Current || !found {
			t.Errorf("got %+v", skill)
		}
		for _, key := range []string{"name: " + skill.Name + "\n", "description: ", "argument-hint: ", "allowed-tools: ", "metadata: "} {
			if !strings.Contains(header+"\n", key) {
				t.Errorf("/%s has no %q", skill.Name, key)
			}
		}
	}
}

func TestProblemsAreReported(t *testing.T) {
	t.Parallel()
	s := program(t, first)
	if err := os.WriteFile(s.Folder, []byte("no folder"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Status(); err == nil {
		t.Error("the folder is a file, which is a problem")
	}
	if _, err := s.Install(skills.Skill{Name: "defend", Path: filepath.Join(s.Folder, "defend", "SKILL.md")}, now); err == nil {
		t.Error("it can't be installed there")
	}
}
