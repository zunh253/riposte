package github

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/pull"
)

// reserve is how many requests stay for everything else. The past can wait for an hour, your list can't.
const reserve = 1000

var errScarce = errors.New("your tools have used up most of what GitHub allows per hour. Try again in a while")

// In the past, commits only matter for when they came. Whose they are takes GitHub much longer.
const pastQuery = `query Past($search: String!, $after: String) {
  rateLimit { remaining }
  viewer { login name }
  search(query: $search, type: ISSUE_ADVANCED, first: 25, after: $after) {
    pageInfo { hasNextPage endCursor }
    nodes { ... on PullRequest {
      number title createdAt author ` + actorFields + ` repository { name owner { login } }
      commits(last: 100) { nodes { commit { committedDate parents { totalCount } } } }
      timelineItems(last: 100, itemTypes: [PULL_REQUEST_REVIEW, REVIEW_DISMISSED_EVENT, REVIEW_REQUESTED_EVENT,
        READY_FOR_REVIEW_EVENT, CONVERT_TO_DRAFT_EVENT, MERGED_EVENT, CLOSED_EVENT, REOPENED_EVENT]) {
        pageInfo { hasPreviousPage }
        nodes {
          __typename
          ... on PullRequestReview { databaseId state body submittedAt author ` + actorFields + ` comments(first: 50) { nodes { replyTo { databaseId } } } }
          ... on ReviewDismissedEvent { createdAt previousReviewState review { databaseId author ` + actorFields + ` } }
          ... on ReviewRequestedEvent { createdAt requestedReviewer { __typename ... on User { login name } ... on Team { slug } ... on Bot { login } } }
          ... on ReadyForReviewEvent { createdAt }
          ... on ConvertToDraftEvent { createdAt }
          ... on MergedEvent { createdAt mergeRefName }
          ... on ClosedEvent { createdAt }
          ... on ReopenedEvent { createdAt }
        } } } } } }`

type pastAnswer struct {
	RateLimit struct {
		Remaining int `json:"remaining"`
	} `json:"rateLimit"`
	Viewer actor `json:"viewer"`
	Search struct {
		Page struct {
			More bool   `json:"hasNextPage"`
			End  string `json:"endCursor"`
		} `json:"pageInfo"`
		Nodes []struct {
			Number     int       `json:"number"`
			Title      string    `json:"title"`
			CreatedAt  time.Time `json:"createdAt"`
			Author     *actor    `json:"author"`
			Repository struct {
				Name  string `json:"name"`
				Owner struct {
					Login string `json:"login"`
				} `json:"owner"`
			} `json:"repository"`
			Commits nodes[struct {
				Commit struct {
					At      time.Time `json:"committedDate"`
					Parents struct {
						Total int `json:"totalCount"`
					} `json:"parents"`
				} `json:"commit"`
			}] `json:"commits"`
			Items struct {
				nodes[timelineItem]
				Page struct {
					Before bool `json:"hasPreviousPage"`
				} `json:"pageInfo"`
			} `json:"timelineItems"`
		} `json:"nodes"`
	} `json:"search"`
}

// Past returns what happened on your pull requests and on those that you reviewed, if something changed on them in this
// time.
func (c *Client) Past(ctx context.Context, owners []string, from, to time.Time) ([]pull.Timeline, error) {
	search := "is:pr (author:@me OR reviewed-by:@me) updated:" + from.Format(time.RFC3339) + ".." + to.Format(time.RFC3339)
	if len(owners) > 0 {
		search += " (user:" + strings.Join(owners, " OR user:") + ")"
	}
	var out []pull.Timeline
	var after *string
	for {
		var answer pastAnswer
		if err := c.query(ctx, pastQuery, map[string]any{"search": search, "after": after}, &answer); err != nil {
			return nil, fmt.Errorf("look at past weeks: %w", err)
		}
		for _, raw := range answer.Search.Nodes {
			repository, err := pull.NewRepository(raw.Repository.Owner.Login, raw.Repository.Name)
			if err != nil {
				continue
			}
			ref := pull.Ref{Owner: repository.Owner, Repo: repository.Name, Number: raw.Number}
			if raw.Items.Page.Before { // unusually much happened there, so it needs questions of its own
				whole, err := c.Timeline(ctx, ref)
				if err != nil {
					return nil, err
				}
				out = append(out, whole)
				continue
			}
			author := raw.Author.person()
			story := pull.Timeline{Ref: ref, Title: clean.Line(raw.Title), Me: answer.Viewer.person(), Events: events(raw.Items.Nodes)}
			story.Events = append(story.Events, pull.Event{At: raw.CreatedAt, Who: author, Kind: pull.Opened})
			for _, commit := range raw.Commits.Nodes {
				if commit.Commit.Parents.Total <= 1 {
					story.Events = append(story.Events, pull.Event{At: commit.Commit.At, Who: author, Kind: pull.Committed})
				}
			}
			out = append(out, story)
		}
		if !answer.Search.Page.More {
			return out, nil
		}
		if answer.RateLimit.Remaining < reserve {
			return nil, fmt.Errorf("look at past weeks: %w", errScarce)
		}
		after = &answer.Search.Page.End
	}
}
