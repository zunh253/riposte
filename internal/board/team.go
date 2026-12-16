// Package board holds the rules about the whole list of pull requests.
package board

import (
	"regexp"
	"slices"
	"strings"

	"github.com/zunh253/riposte/internal/pull"
)

// Finish says who does the last step, the merge or the approval.
type Finish string

// The two ways to finish. Hold is the default everywhere.
const (
	Hold Finish = "hold"
	Auto Finish = "auto"
)

// Team is a group of people you work with, known by the key of its issues.
type Team struct {
	Key    string
	Repos  []pull.Repository
	Finish Finish
}

// Teams are your teams, in the order in which you want to see them.
type Teams []Team

// Has reports whether there's a team with this key.
func (t Teams) Has(key string) bool {
	return slices.ContainsFunc(t, func(team Team) bool { return strings.EqualFold(team.Key, key) })
}

// Auto returns the keys of the teams for which Claude merges and approves without asking.
func (t Teams) Auto() []string {
	var keys []string
	for _, team := range t {
		if team.Finish == Auto {
			keys = append(keys, team.Key)
		}
	}
	return keys
}

// Unasked returns the teams and repositories for which Claude now finishes without asking, and didn't before. What was
// unseen stays in there for as long as it's true. A repository is only named when its team isn't.
func (t Teams) Unasked(before Teams, unseen []string) []string {
	var out []string
	known := func(team Team, name string) bool {
		return team.Finish == Auto && !slices.ContainsFunc(unseen, func(u string) bool { return strings.EqualFold(u, team.Key) || strings.EqualFold(u, name) })
	}
	for _, team := range t {
		if team.Finish != Auto {
			continue
		}
		i := slices.IndexFunc(before, func(b Team) bool { return b.Key == team.Key })
		if i < 0 || !known(before[i], team.Key) {
			out = append(out, team.Key)
			continue
		}
		for _, repository := range team.Repos {
			name := repository.String()
			now, _ := t.Of("", repository)
			was, _ := before.Of("", repository)
			if now.Key == team.Key && !known(was, name) && !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	return out
}

// Of finds the team of a pull request by the issue key in its title, or else by its repository.
func (t Teams) Of(title string, repository pull.Repository) (Team, bool) {
	if key := IssueKey(title); key != "" {
		if i := slices.IndexFunc(t, func(team Team) bool { return strings.EqualFold(team.Key, key) }); i >= 0 {
			return t[i], true
		}
	}
	i := slices.IndexFunc(t, func(team Team) bool {
		return slices.ContainsFunc(team.Repos, func(r pull.Repository) bool { return r.Same(repository) })
	})
	if i < 0 {
		return Team{}, false
	}
	return t[i], true
}

// Headline is a title without the issue keys that it starts with, because they say little in a list. The first one has to
// be the team's.
func Headline(title, team string) string {
	if team == "" {
		return title
	}
	key := regexp.MustCompile(`(?i)^\s*[\[(]?` + regexp.QuoteMeta(team) + `-\d+[\])]?(\s*(,|&|\+|/|and)\s*[\[(]?[a-z][a-z0-9]*-\d+[\])]?)*(\s*[:–—-])?\s+`)
	return key.ReplaceAllString(title, "")
}

// IssueKey returns the team's part of the issue key that a title starts with: WEB for "WEB-311: Mark months". It's empty
// if there's none.
func IssueKey(title string) string {
	match := regexp.MustCompile(`^\s*[\[(]?([A-Za-z][A-Za-z0-9]{0,9})-\d+\b`).FindStringSubmatch(title)
	if match == nil {
		return ""
	}
	return strings.ToUpper(match[1])
}
