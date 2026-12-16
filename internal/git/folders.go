package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/zunh253/riposte/internal/pull"
)

// Folder is a checkout on this computer.
type Folder struct {
	Path       string
	Repository pull.Repository
}

// Folders looks for checkouts beside the one that here is in, and in the places where people usually keep code.
func (c Checkout) Folders(ctx context.Context, here, home string) []Folder {
	places := []string{here}
	if top, err := c.Run(ctx, "git", "-C", here, "rev-parse", "--show-toplevel"); err == nil {
		places = []string{filepath.Dir(strings.TrimSpace(string(top)))}
	}
	for _, name := range []string{"code", "Code", "projects", "Projects", "src", "dev", "Developer", "repos", "git", "work"} {
		place := filepath.Join(home, name)
		places = append(places, place)
		for _, child := range folders(place) {
			if !isClone(child) {
				places = append(places, child)
			}
		}
	}

	var found []Folder
	seen := map[string]bool{}
	for _, place := range places {
		for _, child := range folders(place) {
			// On macOS, code and Code are the same folder. The real path tells.
			path, err := filepath.EvalSymlinks(child)
			if err != nil || seen[strings.ToLower(path)] || !isClone(child) {
				continue
			}
			seen[strings.ToLower(path)] = true
			if repository, err := c.Origin(ctx, child); err == nil {
				found = append(found, Folder{Path: child, Repository: repository})
			}
		}
	}
	return found
}

// isClone tells a clone from a worktree, where .git is a file. Worktrees come and go, so they're no place to start in.
func isClone(folder string) bool {
	info, err := os.Stat(filepath.Join(folder, ".git"))
	return err == nil && info.IsDir()
}

func folders(place string) []string {
	entries, err := os.ReadDir(place)
	if err != nil {
		return nil
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			out = append(out, filepath.Join(place, entry.Name()))
		}
	}
	return out
}
