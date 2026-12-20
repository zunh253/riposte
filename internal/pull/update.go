package pull

import (
	"slices"
	"strings"
)

// UpdateBots are the accounts that open package updates, besides Renovate and Dependabot.
type UpdateBots []string

// Opened reports whether a pull request is a package update. Renovate and Dependabot count only as apps: their logins
// can't be taken by people, unlike the same names without the app behind them.
func (u UpdateBots) Opened(p PR) bool {
	login := botless(p.Author.Login)
	if p.Author.Bot && (login == "renovate" || login == "dependabot") {
		return true
	}
	return slices.ContainsFunc(u, func(listed string) bool { return botless(listed) == login })
}

// botless is a login as GraphQL writes it: GitHub's REST API adds "[bot]" to an app's login.
func botless(login string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(login)), "[bot]")
}

// Roles are the ways in which you can work on a pull request, the most fitting first: as the author of your own, as a
// reviewer of someone else's, and for a package update also as whoever lands it, because its bot won't merge it.
func (u UpdateBots) Roles(p PR) []Role {
	switch {
	case p.MyRole() == Author:
		return []Role{Author}
	case u.Opened(p):
		return []Role{Lander, Reviewer}
	}
	return []Role{Reviewer}
}
