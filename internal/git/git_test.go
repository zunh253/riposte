package git_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zunh253/riposte/internal/git"
)

func TestCurrent(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ remote, branch, problem string }{
		"normal":     {"git@github-work:acme/web-app.git\n", "web-311\n", ""},
		"no branch":  {"git@github.com:acme/web-app.git\n", "\n", "no branch is checked out"},
		"no origin":  {"", "web-311\n", "find the pull request of this folder"},
		"odd remote": {"/srv\n", "web-311\n", "no owner and repository"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			checkout := git.Checkout{Run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
				if args[0] == "branch" {
					return []byte(test.branch), nil
				}
				if test.remote == "" {
					return nil, errors.New("no such remote")
				}
				return []byte(test.remote), nil
			}}
			repository, branch, err := checkout.Current(t.Context())
			if test.problem != "" {
				if err == nil || !strings.Contains(err.Error(), test.problem) {
					t.Errorf("got %v", err)
				}
				return
			}
			if err != nil || repository.String() != "acme/web-app" || branch != "web-311" {
				t.Errorf("got %v %q %v", repository, branch, err)
			}
		})
	}
}
