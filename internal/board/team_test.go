package board_test

import (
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
