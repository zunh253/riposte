package pull_test

import (
	"slices"
	"testing"

	"github.com/zunh253/riposte/internal/pull"
)

func TestUpdates(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		author pull.Person
		listed pull.UpdateBots
		want   bool
	}{
		"a person":                      {jonas, nil, false},
		"another bot":                   {robot, nil, false},
		"Renovate":                      {pull.Person{Login: "renovate", Bot: true}, nil, true},
		"Dependabot, as REST writes it": {pull.Person{Login: "dependabot[bot]", Bot: true}, nil, true},
		"a person called renovate":      {pull.Person{Login: "renovate"}, nil, false},
		"a listed normal account":       {pull.Person{Login: "acme-renovate"}, pull.UpdateBots{"Acme-Renovate"}, true},
		"a listed app":                  {pull.Person{Login: "acme-updates", Bot: true}, pull.UpdateBots{"acme-updates[bot]"}, true},
		"listed, but someone else":      {jonas, pull.UpdateBots{"acme-renovate"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			pr := ready(test.author)
			if got := test.listed.Opened(pr); got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

func TestRoles(t *testing.T) {
	t.Parallel()
	renovate := pull.Person{Login: "renovate", Bot: true}
	for name, test := range map[string]struct {
		author pull.Person
		want   []pull.Role
	}{
		"your own":         {aiko, []pull.Role{pull.Author}},
		"someone else's":   {jonas, []pull.Role{pull.Reviewer}},
		"another bot's":    {robot, []pull.Role{pull.Reviewer}},
		"a package update": {renovate, []pull.Role{pull.Lander, pull.Reviewer}},
	} {
		if got := pull.UpdateBots(nil).Roles(ready(test.author)); !slices.Equal(got, test.want) {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}
