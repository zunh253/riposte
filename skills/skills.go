// Package skills contains the two Claude Code skills, so that the program can install them.
package skills

import "embed"

// Content has a folder for each skill.
//
//go:embed */SKILL.md
var Content embed.FS
