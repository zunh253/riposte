package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/pull"
)

// The merge status would make this query twice as slow, and the details have it anyway.
const overviewQuery = `query Overview($mine: String!, $asked: String!, $reviewed: String!, $myMerged: String!, $theirMerged: String!) {
  rateLimit { remaining resetAt }
  mine: search(query: $mine, type: ISSUE, first: 50) { nodes { ...Glance } }
  asked: search(query: $asked, type: ISSUE, first: 50) { nodes { ...Glance } }
  reviewed: search(query: $reviewed, type: ISSUE, first: 50) { nodes { ...Glance } }
  myMerged: search(query: $myMerged, type: ISSUE, first: 50) { nodes { ...Glance } }
  theirMerged: search(query: $theirMerged, type: ISSUE, first: 50) { nodes { ...Glance } }
}
fragment Glance on PullRequest {
  number updatedAt state isDraft headRefOid reviewDecision repository { name owner { login } }
  commits(last: 1) { nodes { commit { statusCheckRollup { state } } } }
}`

type glance struct {
	Number     int    `json:"number"`
	Updated    string `json:"updatedAt"`
	State      string `json:"state"`
	Draft      bool   `json:"isDraft"`
	Head       string `json:"headRefOid"`
	Decision   string `json:"reviewDecision"`
	Repository struct {
		Name  string `json:"name"`
		Owner struct {
			Login string `json:"login"`
		} `json:"owner"`
	} `json:"repository"`
	Commits nodes[struct {
		Commit struct {
			Rollup *struct {
				State string `json:"state"`
			} `json:"statusCheckRollup"`
		} `json:"commit"`
	}] `json:"commits"`
}

// mark changes with everything that the overview shows.
func (g glance) mark(asked bool) string {
	checks := ""
	for _, c := range g.Commits.Nodes {
		if c.Commit.Rollup != nil {
			checks = c.Commit.Rollup.State
		}
	}
	return clean.Line(fmt.Sprintf("%s %s %v %s %s %s %v", g.Updated, g.State, g.Draft, g.Head, g.Decision, checks, asked))
}

// Overview returns the pull requests that matter to you in the repositories of these owners: your open ones, those that
// want your review or had it, and those of both kinds that were merged since a moment.
func (c *Client) Overview(ctx context.Context, owners []string, since time.Time) (pull.Overview, error) {
	var answer struct {
		RateLimit struct {
			Remaining int       `json:"remaining"`
			ResetAt   time.Time `json:"resetAt"`
		} `json:"rateLimit"`
		Asked       nodes[glance] `json:"asked"`
		Mine        nodes[glance] `json:"mine"`
		Reviewed    nodes[glance] `json:"reviewed"`
		MyMerged    nodes[glance] `json:"myMerged"`
		TheirMerged nodes[glance] `json:"theirMerged"`
	}
	where := ""
	if len(owners) > 0 {
		where = " user:" + strings.Join(owners, " user:")
	}
	open, merged := "is:pr is:open archived:false"+where, "is:pr is:merged merged:>="+since.Format(time.RFC3339)+where
	variables := map[string]any{
		"mine": open + " author:@me", "asked": open + " review-requested:@me", "reviewed": open + " reviewed-by:@me -author:@me",
		"myMerged": merged + " author:@me", "theirMerged": merged + " reviewed-by:@me -author:@me",
	}
	if err := c.query(ctx, overviewQuery, variables, &answer); err != nil {
		return pull.Overview{}, fmt.Errorf("look for your pull requests: %w", err)
	}

	out := pull.Overview{Budget: pull.Budget{Left: answer.RateLimit.Remaining, Until: answer.RateLimit.ResetAt}}
	known := make(map[string]bool)
	add := func(found []glance, asked bool) {
		for _, g := range found {
			repository, err := pull.NewRepository(g.Repository.Owner.Login, g.Repository.Name)
			if err != nil {
				continue
			}
			ref := pull.Ref{Owner: repository.Owner, Repo: repository.Name, Number: g.Number}
			if !known[ref.Key()] {
				known[ref.Key()] = true
				out.Glances = append(out.Glances, pull.Glance{Ref: ref, Mark: g.mark(asked), Requested: asked})
			}
		}
	}
	// A pull request can be in two lists, when you're asked to look again. The request counts.
	add(answer.Asked.Nodes, true)
	for _, found := range [][]glance{answer.Mine.Nodes, answer.Reviewed.Nodes, answer.MyMerged.Nodes, answer.TheirMerged.Nodes} {
		add(found, false)
	}
	return out, nil
}
