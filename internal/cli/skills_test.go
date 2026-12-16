package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/zunh253/riposte/internal/cli"
	"github.com/zunh253/riposte/internal/pull"
)

const skillText = "---\nname: x\n---\n\nOne\n"

// withSkills is a program that contains two skills.
func withSkills(t *testing.T) *world {
	t.Helper()
	w := newWorld(t)
	w.offer(skillText)
	return w
}

func (w *world) offer(text string) {
	w.deps.Skills.Content = fstest.MapFS{"attack/SKILL.md": {Data: []byte(text)}, "defend/SKILL.md": {Data: []byte(text)}}
}

func (w *world) skill(name string) string {
	return filepath.Join(w.deps.Skills.Folder, name, "SKILL.md")
}

// edit adds a line to an installed skill.
func (w *world) edit(t *testing.T, name string) {
	t.Helper()
	text, err := os.ReadFile(w.skill(name))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(w.skill(name), append(text, "Mine\n"...), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSkillsInstallAndStatus(t *testing.T) {
	t.Parallel()
	w := withSkills(t)
	step := func(want string, args ...string) {
		t.Helper()
		code, out := w.run(t, append([]string{"skills"}, args...)...)
		out = strings.ReplaceAll(out, w.deps.Place.Home, "~")
		if code != cli.ExitFine || out != want {
			t.Errorf("%v ended with %d: %s\nwant %s", args, code, out, want)
		}
	}
	step("❌ /attack isn't installed. Run `riposte skills install`.\n❌ /defend isn't installed. Run `riposte skills install`.\n", "status")
	step("✅ /attack is installed\n✅ /defend is installed\n", "install")
	step("✅ /attack is up to date\n✅ /defend is up to date\n", "install")
	w.edit(t, "defend")
	step("✅ /attack is up to date\n✅ /defend is up to date, with your own changes\n", "status")
	w.offer(skillText + "Two\n")
	step("💡 /attack is from v1.2.3. Update it with `riposte skills install`.\n"+
		"💡 /defend has your own changes and is based on v1.2.3. See what's new with `riposte skills install`.\n", "status")

	const question = "/defend has your own changes (~/skills/defend/SKILL.md). Installing would change this:\n\n-   6  Mine\n+   6  Two\n\nReplace it? A copy of the old one is kept. [y/N] "
	w.deps.In = strings.NewReader("no\n")
	step(question+"✅ /attack is installed\n", "install")
	w.deps.In = strings.NewReader("yes\n")
	step("✅ /attack is up to date\n"+question+"✅ /defend is installed\n   The old one is in ~/old/defend-2026-12-14-122000.md\n", "install")

	if err := os.WriteFile(w.skill("attack"), []byte("Something else"), 0o600); err != nil {
		t.Fatal(err)
	}
	step("💡 /attack didn't come from Riposte. Compare it with `riposte skills install`.\n✅ /defend is up to date\n", "status")
	step("✅ /defend is up to date\n✅ /attack is installed\n   The old one is in ~/old/attack-2026-12-14-122000.md\n", "install", "--replace")
}

func TestNobodyToAsk(t *testing.T) {
	t.Parallel()
	w := withSkills(t)
	w.run(t, "skills", "install")
	w.edit(t, "defend")
	w.offer(skillText + "Two\n")
	code, out := w.run(t, "skills", "install")
	if code != cli.ExitFailed || !strings.Contains(out, "nobody is here to ask. Nothing was changed.") {
		t.Errorf("ended with %d: %s", code, out)
	}
	if _, status := w.run(t, "skills", "status"); !strings.Contains(status, "/attack is from v1.2.3") {
		t.Errorf("something was changed: %s", status)
	}
}

func TestALongDifferenceIsCutOff(t *testing.T) {
	t.Parallel()
	w := withSkills(t)
	w.offer(skillText + strings.Repeat("New\n", 200))
	if err := os.MkdirAll(filepath.Dir(w.skill("attack")), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(w.skill("attack"), []byte("Old \x1b[2J\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, out := w.run(t, "skills", "install")
	if !strings.Contains(out, "-   1  Old \n") || !strings.Contains(out, "more lines\n") || strings.Count(out, "\n") > 90 {
		t.Errorf("got %.300q", out)
	}
}

func TestSetupOffersTheSkills(t *testing.T) {
	t.Parallel()
	for answers, want := range map[string]struct{ saved, installed bool }{"y\ny\n": {true, true}, "y\nn\n": {true, false}, "n\ny\n": {false, true}, "": {false, false}} {
		w := withSkills(t)
		w.recent = []pull.Summary{{Ref: ref, Title: "WEB-1: Go"}}
		w.deps.In = strings.NewReader(answers)
		code, out := w.run(t, "setup")
		_, err := os.Stat(w.skill("attack"))
		if code != cli.ExitFine || !strings.Contains(out, "Install /attack and /defend for Claude Code? [y/N]") || (w.settings(t) != "") != want.saved || (err == nil) != want.installed {
			t.Errorf("%q: ended with %d: %s", answers, code, out)
		}
	}
	w := withSkills(t)
	w.recent = []pull.Summary{{Ref: ref, Title: "WEB-1: Go"}}
	w.run(t, "setup", "--yes")
	w.edit(t, "defend")
	w.offer(skillText + "Two\n")
	if code, out := w.run(t, "setup", "--yes"); code != cli.ExitFine || !strings.Contains(out, "/defend has your own changes") || !strings.Contains(out, "✅ /attack is installed") || strings.Contains(out, "✅ /defend") {
		t.Errorf("ended with %d: %s", code, out)
	}
}

func TestASessionHearsAboutOldSkills(t *testing.T) {
	t.Parallel()
	const note = "the installed skills don't match this version of Riposte. `riposte skills install` updates them."
	w := withSkills(t)
	look := func() string {
		code, out := w.run(t, "state", link, "--role", "reviewer")
		if code != cli.ExitFine || !strings.Contains(out, "Merge: ") {
			t.Errorf("ended with %d: %s", code, out)
		}
		return out
	}
	if strings.Contains(look(), note) {
		t.Error("without skills there's nothing to say")
	}
	w.run(t, "skills", "install")
	if strings.Contains(look(), note) {
		t.Error("they do match")
	}
	w.offer(skillText + "Two\n")
	if !strings.HasSuffix(look(), note+"\n") {
		t.Error("the note is missing")
	}
}
