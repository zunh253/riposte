// Package skills puts the Claude Code skills in place and notices when they don't match the program.
package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/disk"
)

// Helper is the skill for the configuration. The dashboard works without it.
const Helper = "riposte"

const fileName = "SKILL.md"

// State says how an installed skill compares to the one in the program.
type State int

// The states of a skill.
const (
	// Missing is a skill that isn't installed.
	Missing State = iota
	// Current is exactly what the program contains.
	Current
	// Outdated was installed by another version and not changed since.
	Outdated
	// Edited is different from what Riposte wrote.
	Edited
	// Foreign has the same name but didn't come from Riposte.
	Foreign
)

// Skill is one skill and where it is.
type Skill struct {
	Name  string
	Path  string
	State State
	// Version is the one that installed it. It's empty for a missing or foreign skill.
	Version string
	// Stale says that the program contains something newer than what the skill is based on.
	Stale bool

	installed string
	ours      string
}

// Changes shows what installing would change, line by line.
func (s Skill) Changes() []string { return diff(s.installed, s.ours) }

// Protected says that installing would lose something that Riposte didn't write.
func (s Skill) Protected() bool { return s.State == Edited || s.State == Foreign }

// Skills are the skills in the program and the place where Claude Code looks for them.
type Skills struct {
	// Content has a folder with a SKILL.md for each skill.
	Content fs.FS
	// Folder is where Claude Code finds skills for every project.
	Folder string
	// Backups is where replaced skills go. It's outside of Folder, because Claude Code would use them otherwise.
	Backups string
	// Version of the program.
	Version string
}

// Status compares what's installed with the program.
func (s Skills) Status() ([]Skill, error) {
	entries, err := fs.ReadDir(s.Content, ".")
	if err != nil {
		return nil, fmt.Errorf("read the skills in the program: %w", err)
	}
	var out []Skill
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		skill, err := s.status(entry.Name())
		if err != nil {
			return nil, err
		}
		out = append(out, skill)
	}
	return out, nil
}

func (s Skills) status(name string) (Skill, error) {
	ours, err := fs.ReadFile(s.Content, name+"/"+fileName)
	if err != nil {
		return Skill{}, fmt.Errorf("read the skill %s in the program: %w", name, err)
	}
	skill := Skill{Name: name, Path: s.path(name), ours: string(ours)}
	installed, err := s.Installed(name)
	if err != nil || installed == "" {
		return skill, err
	}

	text, version, written := unmark(installed)
	skill.installed, skill.Version, skill.Stale = text, version, written != fingerprint(skill.ours)
	switch {
	case written == "":
		skill.State = Foreign
	case written != fingerprint(text):
		skill.State = Edited
	case skill.Stale:
		skill.State = Outdated
	default:
		skill.State = Current
	}
	return skill, nil
}

// Installed returns the text of a skill that Claude Code finds, wherever it came from. It's empty if there's none.
func (s Skills) Installed(name string) (string, error) {
	text, err := os.ReadFile(s.path(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("read the installed skill %s: %w", name, err)
	}
	return string(text), nil
}

func (s Skills) path(name string) string { return filepath.Join(s.Folder, name, fileName) }

// Install writes a skill. What would be lost goes to a backup first, and its path is returned. Other files in the
// skill's folder stay, because a running session may still need them.
func (s Skills) Install(skill Skill, now time.Time) (backup string, err error) {
	if skill.Protected() {
		backup = filepath.Join(s.Backups, fmt.Sprintf("%s-%s.md", skill.Name, now.Format("2006-01-02-150405")))
		old, err := os.ReadFile(skill.Path)
		if err != nil {
			return "", fmt.Errorf("back up %s: %w", skill.Name, err)
		}
		if err := disk.Write(backup, old); err != nil {
			return "", fmt.Errorf("back up %s: %w", skill.Name, err)
		}
	}
	if err := disk.Write(skill.Path, []byte(mark(skill.ours, s.Version))); err != nil {
		return backup, fmt.Errorf("install %s: %w", skill.Name, err)
	}
	return backup, nil
}

// The mark is a line at the end of the skill's header. It carries the version and a fingerprint of the text that was
// written, which tells later whether somebody has changed it.
var markLine = regexp.MustCompile(`(?m)^metadata: \{riposte: "([^" ]*) ([0-9a-f]{16})"\}\n`)

func mark(text, version string) string {
	const header = "\n---\n"
	before, after, _ := strings.Cut(text, header)
	version = strings.Map(func(r rune) rune {
		if r == '"' || r == ' ' || r == '\\' {
			return '_'
		}
		return r
	}, version)
	return fmt.Sprintf("%s\nmetadata: {riposte: \"%s %s\"}%s%s", before, version, fingerprint(text), header, after)
}

func unmark(text string) (rest, version, written string) {
	place := markLine.FindStringSubmatchIndex(text)
	if place == nil {
		return text, "", ""
	}
	return text[:place[0]] + text[place[1]:], text[place[2]:place[3]], text[place[4]:place[5]]
}

func fingerprint(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:8])
}
