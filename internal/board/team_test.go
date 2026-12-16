package board_test

import (
	"slices"
	"testing"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

func TestTeam(t *testing.T) {
	t.Parallel()
	web, api := pull.Repository{Owner: "acme", Name: "web-app"}, pull.Repository{Owner: "acme", Name: "api"}
	teams := board.Teams{{Key: "WEB", Repos: []pull.Repository{web}}, {Key: "API", Repos: []pull.Repository{api}}}
	for title, test := range map[string]struct {
		repository pull.Repository
		want       string
	}{
		"API-12: Add limits":              {web, "API"},
		"[api-12] Add limits":             {web, "API"},
		"Add limits":                      {web, "WEB"},
		"Add limits for API-12":           {web, "WEB"},
		"UTF-8 in names":                  {web, "WEB"},
		"Add limits to an unknown":        {pull.Repository{Owner: "acme", Name: "design-kit"}, ""},
		"Upper and lower case":            {pull.Repository{Owner: "Acme", Name: "Web-App"}, "WEB"},
		"KIT-9: Unknown key, known repo":  {api, "API"},
		"WEB-3: Known key, unknown place": {pull.Repository{Owner: "acme", Name: "design-kit"}, "WEB"},
	} {
		team, found := teams.Of(title, test.repository)
		if team.Key != test.want || found != (test.want != "") {
			t.Errorf("%s: got %q, %v", title, team.Key, found)
		}
	}
}

// Whoever changes the file, you should learn about everything for which Claude stops asking, and about nothing else.
func TestUnasked(t *testing.T) {
	t.Parallel()
	web, api, billing := pull.Repository{Owner: "acme", Name: "web-app"}, pull.Repository{Owner: "acme", Name: "api"}, pull.Repository{Owner: "acme", Name: "billing"}
	team := func(key string, finish board.Finish, repos ...pull.Repository) board.Team {
		return board.Team{Key: key, Finish: finish, Repos: repos}
	}
	asks := board.Teams{team("WEB", board.Hold, web), team("API", board.Hold, api)}
	apiAuto := board.Teams{team("WEB", board.Hold, web), team("API", board.Auto, api)}
	joined := board.Teams{team("WEB", board.Hold, web), team("API", board.Auto, api, billing)}
	for name, test := range map[string]struct {
		before board.Teams
		unseen []string
		now    board.Teams
		want   []string
	}{
		"nothing":                       {asks, nil, asks, nil},
		"a team":                        {asks, nil, apiAuto, []string{"API"}},
		"a new team":                    {asks[:1], nil, apiAuto, []string{"API"}},
		"a team with a new repo":        {asks, nil, joined, []string{"API"}},
		"known since the start":         {apiAuto, nil, apiAuto, nil},
		"not seen yet":                  {apiAuto, []string{"API"}, apiAuto, []string{"API"}},
		"changed back":                  {apiAuto, []string{"API"}, asks, nil},
		"a team that's gone":            {apiAuto, []string{"API"}, asks[:1], nil},
		"a repo joins":                  {apiAuto, nil, joined, []string{"acme/billing"}},
		"a repo not seen yet":           {joined, []string{"acme/billing"}, joined, []string{"acme/billing"}},
		"a repo in another spelling":    {joined, []string{"Acme/Billing"}, joined, []string{"acme/billing"}},
		"a repo leaves again":           {joined, []string{"acme/billing"}, apiAuto, nil},
		"a repo joins an unseen team":   {apiAuto, []string{"API"}, joined, []string{"API"}},
		"one more of both":              {apiAuto, nil, board.Teams{team("WEB", board.Auto, web), team("API", board.Auto, api, billing)}, []string{"WEB", "acme/billing"}},
		"a repo of a team that asks":    {apiAuto, nil, board.Teams{team("WEB", board.Hold, web, billing), team("API", board.Auto, api)}, nil},
		"a repo that counts for others": {apiAuto, nil, board.Teams{team("WEB", board.Hold, web, billing), team("API", board.Auto, api, billing)}, nil},
		"a repo counts for this now":    {board.Teams{team("WEB", board.Hold, web), team("API", board.Auto, api, web)}, nil, board.Teams{team("API", board.Auto, api, web)}, []string{"acme/web-app"}},
		"a repo moves":                  {board.Teams{team("API", board.Auto, api), team("KIT", board.Auto)}, nil, board.Teams{team("API", board.Auto), team("KIT", board.Auto, api)}, nil},
		"a repo of an unseen team moves": {
			board.Teams{team("API", board.Auto, api), team("KIT", board.Auto)},
			[]string{"API"},
			board.Teams{team("API", board.Hold), team("KIT", board.Auto, api)},
			[]string{"acme/api"},
		},
		"a repo twice": {apiAuto, nil, board.Teams{team("API", board.Auto, api, billing, billing)}, []string{"acme/billing"}},
	} {
		if got := test.now.Unasked(test.before, test.unseen); !slices.Equal(got, test.want) {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}

func TestIssueKey(t *testing.T) {
	t.Parallel()
	for title, want := range map[string]string{
		"WEB-311: Mark months": "WEB", "web-311 Mark months": "WEB", "  (WEB-311) Mark": "WEB", "W2-1 x": "W2",
		"WEB-": "", "WEB 311": "", "-311": "", "": "", "2WEB-1": "", "WEB-31a": "",
	} {
		if got := board.IssueKey(title); got != want {
			t.Errorf("%q: got %q, want %q", title, got, want)
		}
	}
}
