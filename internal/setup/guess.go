// Package setup proposes a configuration from what it finds on the computer and on GitHub.
package setup

import (
	"cmp"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/git"
	"github.com/zunh253/riposte/internal/pull"
)

// certain is how many pull requests with the same key make a team. A single one may just look like a key.
const certain = 2

// guess is what the file should contain.
type guess struct {
	owners []string
	teams  []board.Team
	repos  []config.Repo
	// missing are repositories without a folder on this computer.
	missing []pull.Repository
}

// makeGuess works out teams, repositories and folders. The ones you use most come first.
func makeGuess(work []pull.Summary, folders []git.Folder, sessions []string) guess {
	owners, keys, repos := map[string]int{}, map[string]int{}, map[pull.Repository]int{}
	keysOf := map[pull.Repository]map[string]int{}
	for _, pr := range work {
		repository := pull.Repository{Owner: pr.Ref.Owner, Name: pr.Ref.Repo}
		owners[repository.Owner]++
		repos[repository]++
		if key := board.IssueKey(pr.Title); key != "" {
			keys[key]++
			if keysOf[repository] == nil {
				keysOf[repository] = map[string]int{}
			}
			keysOf[repository][key]++
		}
	}
	maps.DeleteFunc(keys, func(_ string, count int) bool { return count < certain })

	out := guess{owners: mostFirst(owners, strings.Compare)}
	for _, key := range mostFirst(keys, strings.Compare) {
		out.teams = append(out.teams, board.Team{Key: key, Finish: board.Hold})
	}
	for _, repository := range mostFirst(repos, func(a, b pull.Repository) int { return strings.Compare(a.String(), b.String()) }) {
		if most := mostFirst(keysOf[repository], strings.Compare); len(most) > 0 {
			if i := slices.IndexFunc(out.teams, func(t board.Team) bool { return t.Key == most[0] }); i >= 0 {
				out.teams[i].Repos = append(out.teams[i].Repos, repository)
			}
		}
		folder := folderOf(repository, folders)
		if folder == "" {
			out.missing = append(out.missing, repository)
			continue
		}
		out.repos = append(out.repos, config.Repo{Name: repository, Folder: folder, RexSession: sessionOf(repository, folder, sessions)})
	}
	return out
}

// folderOf prefers the folder with the repository's own name, because a second clone usually has a longer one.
func folderOf(repository pull.Repository, folders []git.Folder) string {
	best := ""
	for _, folder := range folders {
		if !folder.Repository.Same(repository) {
			continue
		}
		if strings.EqualFold(filepath.Base(folder.Path), repository.Name) {
			return folder.Path
		}
		if best == "" {
			best = folder.Path
		}
	}
	return best
}

// sessionOf finds the Rex session that belongs to a repository. Without one, Riposte opens a new session with the
// repository's name.
func sessionOf(repository pull.Repository, folder string, sessions []string) string {
	for _, name := range []string{repository.Name, filepath.Base(folder)} {
		for _, session := range sessions {
			if strings.EqualFold(session, name) {
				return session
			}
		}
	}
	return repository.Name
}

// mostFirst sorts by how often something was seen, and then by name, so that the result is always the same.
func mostFirst[K comparable](counts map[K]int, name func(a, b K) int) []K {
	return slices.SortedFunc(maps.Keys(counts), func(a, b K) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), name(a, b))
	})
}
