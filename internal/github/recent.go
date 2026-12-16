package github

import (
	"context"
	"fmt"
	"time"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/pull"
)

const viewerQuery = `query Viewer { viewer { login name } }`

// Viewer returns who is signed in.
func (c *Client) Viewer(ctx context.Context) (pull.Person, error) {
	var answer struct {
		Viewer struct {
			Login string `json:"login"`
			Name  string `json:"name"`
		} `json:"viewer"`
	}
	if err := c.query(ctx, viewerQuery, nil, &answer); err != nil {
		return pull.Person{}, err
	}
	return pull.Person{Login: clean.Line(answer.Viewer.Login), Name: clean.Line(answer.Viewer.Name)}, nil
}

const recentQuery = `query Recent($mine: String!, $others: String!) {
  mine: search(query: $mine, type: ISSUE, first: 100) { nodes { ...Summary } }
  others: search(query: $others, type: ISSUE, first: 100) { nodes { ...Summary } }
}
fragment Summary on PullRequest { number title repository { name owner { login } viewerPermission isArchived } }`

type summary struct {
	Number     int    `json:"number"`
	Title      string `json:"title"`
	Repository struct {
		Name  string `json:"name"`
		Owner struct {
			Login string `json:"login"`
		} `json:"owner"`
		ViewerPermission string `json:"viewerPermission"`
		IsArchived       bool   `json:"isArchived"`
	} `json:"repository"`
}

// Recent returns the pull requests that you opened or reviewed since a day. It leaves out repositories where you're only
// a guest, because a single fix for somebody's library doesn't make it yours.
func (c *Client) Recent(ctx context.Context, since time.Time) ([]pull.Summary, error) {
	var answer struct {
		Mine   nodes[summary] `json:"mine"`
		Others nodes[summary] `json:"others"`
	}
	filter := " created:>=" + since.Format(time.DateOnly) + " sort:updated-desc"
	variables := map[string]any{"mine": "is:pr author:@me" + filter, "others": "is:pr reviewed-by:@me -author:@me" + filter}
	if err := c.query(ctx, recentQuery, variables, &answer); err != nil {
		return nil, fmt.Errorf("look for your pull requests: %w", err)
	}
	var out []pull.Summary
	for _, found := range append(answer.Mine.Nodes, answer.Others.Nodes...) {
		repository, err := pull.NewRepository(found.Repository.Owner.Login, found.Repository.Name)
		if err != nil || found.Repository.IsArchived {
			continue
		}
		switch found.Repository.ViewerPermission {
		case "ADMIN", "MAINTAIN", "WRITE":
			ref := pull.Ref{Owner: repository.Owner, Repo: repository.Name, Number: found.Number}
			out = append(out, pull.Summary{Ref: ref, Title: clean.Line(found.Title)})
		}
	}
	return out, nil
}
