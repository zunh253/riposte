package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/pull"
)

func timelineQuery() string {
	return strings.ReplaceAll(`query Timeline($owner: String!, $repo: String!, $number: Int!, $after: String) {
  viewer { login name }
  repository(owner: $owner, name: $repo) { pullRequest(number: $number) {
    title createdAt author ACTOR
    reviewThreads(first: 100) { nodes { comments(first: 50) { nodes { createdAt author ACTOR } } } }
    timelineItems(first: 100, after: $after, itemTypes: [PULL_REQUEST_COMMIT, HEAD_REF_FORCE_PUSHED_EVENT, PULL_REQUEST_REVIEW,
      REVIEW_DISMISSED_EVENT, REVIEW_REQUESTED_EVENT, ISSUE_COMMENT, READY_FOR_REVIEW_EVENT, CONVERT_TO_DRAFT_EVENT,
      MERGED_EVENT, CLOSED_EVENT, REOPENED_EVENT]) {
      pageInfo { hasNextPage endCursor }
      nodes {
        __typename
        ... on PullRequestCommit { commit { abbreviatedOid committedDate messageHeadline parents { totalCount } author { name user { __typename login name } } } }
        ... on HeadRefForcePushedEvent { createdAt actor ACTOR }
        ... on PullRequestReview { databaseId state body submittedAt author ACTOR comments(first: 50) { nodes { replyTo { databaseId } } } }
        ... on ReviewDismissedEvent { createdAt actor ACTOR previousReviewState review { databaseId author ACTOR } }
        ... on ReviewRequestedEvent { createdAt actor ACTOR requestedReviewer { __typename ... on User { login name } ... on Team { slug } ... on Bot { login } } }
        ... on IssueComment { createdAt author ACTOR }
        ... on ReadyForReviewEvent { createdAt actor ACTOR }
        ... on ConvertToDraftEvent { createdAt actor ACTOR }
        ... on MergedEvent { createdAt actor ACTOR mergeRefName }
        ... on ClosedEvent { createdAt actor ACTOR }
        ... on ReopenedEvent { createdAt actor ACTOR }
      } } } } }`, "ACTOR", actorFields)
}

type timelineItem struct {
	Type   string    `json:"__typename"`
	At     time.Time `json:"createdAt"`
	Actor  *actor    `json:"actor"`
	Commit *struct {
		ID       string    `json:"abbreviatedOid"`
		At       time.Time `json:"committedDate"`
		Headline string    `json:"messageHeadline"`
		Parents  struct {
			Total int `json:"totalCount"`
		} `json:"parents"`
		Author commitAuthor `json:"author"`
	} `json:"commit"`

	ID          int64      `json:"databaseId"`
	State       string     `json:"state"`
	Body        string     `json:"body"`
	SubmittedAt *time.Time `json:"submittedAt"`
	By          *actor     `json:"author"`
	Comments    nodes[struct {
		ReplyTo *struct {
			ID int64 `json:"databaseId"`
		} `json:"replyTo"`
	}] `json:"comments"`

	Previous string `json:"previousReviewState"`
	Review   *struct {
		ID     int64  `json:"databaseId"`
		Author *actor `json:"author"`
	} `json:"review"`
	Reviewer *actor `json:"requestedReviewer"`
	Into     string `json:"mergeRefName"`
}

type timelineAnswer struct {
	Viewer     actor `json:"viewer"`
	Repository *struct {
		PullRequest *struct {
			Title     string    `json:"title"`
			CreatedAt time.Time `json:"createdAt"`
			Author    *actor    `json:"author"`
			Threads   nodes[struct {
				Comments nodes[comment] `json:"comments"`
			}] `json:"reviewThreads"`
			Items struct {
				nodes[timelineItem]
				Page struct {
					More bool   `json:"hasNextPage"`
					End  string `json:"endCursor"`
				} `json:"pageInfo"`
			} `json:"timelineItems"`
		} `json:"pullRequest"`
	} `json:"repository"`
}

// Timeline reads everything that happened on a pull request.
func (c *Client) Timeline(ctx context.Context, ref pull.Ref) (pull.Timeline, error) {
	var items []timelineItem
	var after *string
	for {
		var answer timelineAnswer
		if err := c.queryPR(ctx, ref, timelineQuery(), map[string]any{"after": after}, &answer); err != nil {
			return pull.Timeline{}, err
		}
		if answer.Repository == nil || answer.Repository.PullRequest == nil {
			return pull.Timeline{}, fmt.Errorf("read %s: %w", ref, pull.ErrNotFound)
		}
		raw := answer.Repository.PullRequest
		items = append(items, raw.Items.Nodes...)
		if raw.Items.Page.More {
			after = &raw.Items.Page.End
			continue
		}

		out := pull.Timeline{Ref: ref, Title: clean.Line(raw.Title), Me: answer.Viewer.person(), Events: events(items)}
		out.Events = append(out.Events, pull.Event{At: raw.CreatedAt, Who: raw.Author.person(), Kind: pull.Opened})
		for _, thread := range raw.Threads.Nodes {
			// GitHub's timeline leaves out replies in threads.
			for i, reply := range thread.Comments.Nodes {
				if i > 0 {
					out.Events = append(out.Events, pull.Event{At: reply.At, Who: reply.Author.person(), Kind: pull.Replied})
				}
			}
		}
		return out, nil
	}
}

func events(items []timelineItem) []pull.Event {
	// A dismissed review no longer says what it was. The event that dismissed it does.
	was := map[int64]pull.Verdict{}
	for _, item := range items {
		if item.Type == "ReviewDismissedEvent" && item.Review != nil {
			was[item.Review.ID] = verdict(item.Previous)
		}
	}
	var out []pull.Event
	for _, item := range items {
		if event, ok := item.event(was); ok {
			out = append(out, event)
		}
	}
	return out
}

func (i timelineItem) event(was map[int64]pull.Verdict) (pull.Event, bool) {
	out := pull.Event{At: i.At, Who: i.Actor.person()}
	switch i.Type {
	case "PullRequestCommit":
		if i.Commit == nil {
			return pull.Event{}, false
		}
		out.At, out.Who, out.Kind = i.Commit.At, i.Commit.Author.person(), pull.Committed
		out.Text = clean.Line(i.Commit.ID + " " + i.Commit.Headline)
		if i.Commit.Parents.Total > 1 {
			out.Kind = pull.BaseMergedIn
		}
	case "PullRequestReview":
		if i.SubmittedAt == nil {
			return pull.Event{}, false
		}
		out.At, out.Who, out.Kind = *i.SubmittedAt, i.By.person(), pull.Reviewed
		out.Verdict, out.HasText = verdict(i.State), strings.TrimSpace(i.Body) != ""
		if before, ok := was[i.ID]; ok {
			out.Verdict, out.Dismissed = before, true
		}
		for _, c := range i.Comments.Nodes {
			if c.ReplyTo == nil {
				out.Points++
			}
		}
	case "IssueComment":
		out.Who, out.Kind = i.By.person(), pull.Remarked
	case "ReviewRequestedEvent":
		out.Kind, out.Subject = pull.Requested, i.Reviewer.person()
	case "ReviewDismissedEvent":
		out.Kind, out.Subject = pull.Retracted, pull.Ghost()
		if i.Review != nil {
			out.Subject = i.Review.Author.person()
		}
	case "MergedEvent":
		out.Kind, out.Text = pull.MergedInto, clean.Line(i.Into)
	case "HeadRefForcePushedEvent":
		out.Kind = pull.ForcePushed
	case "ReadyForReviewEvent":
		out.Kind = pull.MadeReady
	case "ConvertToDraftEvent":
		out.Kind = pull.MadeDraft
	case "ClosedEvent":
		out.Kind = pull.ClosedIt
	case "ReopenedEvent":
		out.Kind = pull.ReopenedIt
	default:
		return pull.Event{}, false
	}
	return out, true
}
