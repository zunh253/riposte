package program

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Lasting returns a path to a program that still works after an update, if there's one.
//
// Package managers keep each version in a folder of its own and delete the old one. So its path is only good until the next
// version, while something else always leads to the newest: a link in a folder of your PATH, or a neighbour called "latest".
func Lasting(path string) string {
	candidates := []string{filepath.Join(filepath.Dir(filepath.Dir(path)), "latest", filepath.Base(path))}
	if found, err := exec.LookPath(filepath.Base(path)); err == nil {
		candidates = append(candidates, found)
	}
	this, err := os.Stat(path)
	if err != nil {
		return path
	}
	for _, candidate := range candidates {
		if other, err := os.Stat(candidate); err == nil && os.SameFile(this, other) {
			return candidate
		}
	}
	return path
}
