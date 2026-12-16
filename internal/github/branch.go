package github

import (
	"context"
	"fmt"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/pull"
)

const branchQuery = `query Branch($owner: String!, $repo: String!, $branch: String!) {
  repository(owner: $owner, name: $repo) {
    pullRequests(headRefName: $branch, first: 50, orderBy: {field: CREATED_AT, direction: DESC}) { nodes { number state } }
  }
}`

// ForBranch finds the pull request of a branch: the newest open one, or else the newest.
func (c *Client) ForBranch(ctx context.Context, repository pull.Repository, branch string) (pull.Ref, error) {
	var answer struct {
		Repository *struct {
			PullRequests nodes[struct {
				Number int    `json:"number"`
				State  string `json:"state"`
			}] `json:"pullRequests"`
		} `json:"repository"`
	}
	variables := map[string]any{"owner": repository.Owner, "repo": repository.Name, "branch": branch}
	if err := c.query(ctx, branchQuery, variables, &answer); err != nil {
		return pull.Ref{}, fmt.Errorf("look for the pull request in %s: %w", repository, err)
	}
	if answer.Repository == nil {
		return pull.Ref{}, fmt.Errorf("read %s: %w", repository, pull.ErrNotFound)
	}
	found := answer.Repository.PullRequests.Nodes
	if len(found) == 0 {
		return pull.Ref{}, fmt.Errorf("the branch %q has no pull request in %s", clean.Line(branch), repository)
	}
	number := found[0].Number
	for _, candidate := range found {
		if state(candidate.State) == pull.Open {
			number = candidate.Number
			break
		}
	}
	return pull.Ref{Owner: repository.Owner, Repo: repository.Name, Number: number}, nil
}
