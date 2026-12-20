package github

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/pull"
)

const (
	// GitHub works out late whether a branch can be merged, and says UNKNOWN until then.
	mergeableTries = 7
	mergeablePause = 3 * time.Second
)

const actorFields = `{ __typename login ... on User { name } }`

func pullRequestQuery() string {
	return strings.ReplaceAll(`query PullRequest($owner: String!, $repo: String!, $number: Int!) {
  viewer { login name }
  repository(owner: $owner, name: $repo) {
    defaultBranchRef { name }
    squashMergeAllowed mergeCommitAllowed rebaseMergeAllowed
    pullRequest(number: $number) {
      number title state isDraft createdAt author ACTOR
      baseRefName headRefName headRefOid mergeable mergeStateStatus reviewDecision
      mergedAt mergedBy ACTOR autoMergeRequest { enabledAt }
      reviewRequests(first: 30) { nodes { requestedReviewer {
        __typename ... on User { login name } ... on Team { slug } ... on Bot { login } } } }
      latestOpinionatedReviews(first: 50) { nodes { databaseId state submittedAt author ACTOR commit { oid } } }
      reviews(last: 100) { nodes { databaseId state body submittedAt url author ACTOR } }
      comments(last: 100) { nodes { databaseId body createdAt url author ACTOR } }
      reviewThreads(last: 100) { totalCount nodes {
        id isResolved isOutdated path line originalLine resolvedBy { login name }
        comments(first: 50) { nodes { databaseId body createdAt url author ACTOR } } } }
      requests: timelineItems(last: 30, itemTypes: [REVIEW_REQUESTED_EVENT]) { nodes { ... on ReviewRequestedEvent {
        createdAt requestedReviewer { __typename ... on User { login name } ... on Team { slug } ... on Bot { login } } } } }
      history: commits(last: 100) { nodes { commit { committedDate parents { totalCount } } } }
      commits(last: 1) { nodes { commit { committedDate author { name user { __typename login name } }
        statusCheckRollup { contexts(first: 100) { nodes {
          __typename
          ... on CheckRun { name status conclusion detailsUrl isRequired(pullRequestNumber: $number) }
          ... on StatusContext { context state targetUrl isRequired(pullRequestNumber: $number) } } } } } } }
    }
  }
}`, "ACTOR", actorFields)
}

type nodes[T any] struct {
	Nodes []T `json:"nodes"`
}

// actor is a person, a bot or a team. GitHub sends null for a deleted account.
type actor struct {
	Type  string `json:"__typename"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
}

func (a *actor) person() pull.Person {
	if a == nil {
		return pull.Ghost()
	}
	login := clean.Line(a.Login)
	if login == "" {
		login = clean.Line(a.Slug)
	}
	if login == "" {
		return pull.Ghost()
	}
	return pull.Person{Login: login, Name: clean.Line(a.Name), Bot: a.Type == "Bot"}
}

type commitAuthor struct {
	Name string `json:"name"`
	User *actor `json:"user"`
}

func (a commitAuthor) person() pull.Person {
	if a.User != nil {
		return a.User.person()
	}
	// The commit's e-mail address belongs to no account, so the name is all there is.
	return (&actor{Login: a.Name}).person()
}

type comment struct {
	ID     int64     `json:"databaseId"`
	Body   string    `json:"body"`
	At     time.Time `json:"createdAt"`
	URL    string    `json:"url"`
	Author *actor    `json:"author"`
}

func (c comment) clean() pull.Comment {
	return pull.Comment{ID: c.ID, Author: c.Author.person(), Body: clean.Text(c.Body), At: c.At, URL: clean.URL(c.URL)}
}

type review struct {
	ID     int64      `json:"databaseId"`
	State  string     `json:"state"`
	Body   string     `json:"body"`
	At     *time.Time `json:"submittedAt"`
	URL    string     `json:"url"`
	Author *actor     `json:"author"`
	Commit *struct {
		OID string `json:"oid"`
	} `json:"commit"`
}

func (r review) clean() pull.Review {
	out := pull.Review{
		ID: r.ID, Author: r.Author.person(), Verdict: verdict(r.State), Body: clean.Text(r.Body), At: value(r.At), URL: clean.URL(r.URL),
	}
	if r.Commit != nil {
		out.Commit = clean.Line(r.Commit.OID)
	}
	return out
}

type thread struct {
	ID           string         `json:"id"`
	Resolved     bool           `json:"isResolved"`
	Outdated     bool           `json:"isOutdated"`
	Path         string         `json:"path"`
	Line         int            `json:"line"`
	OriginalLine int            `json:"originalLine"`
	ResolvedBy   *actor         `json:"resolvedBy"`
	Comments     nodes[comment] `json:"comments"`
}

func (t thread) clean() pull.Thread {
	out := pull.Thread{
		ID: clean.Line(t.ID), Path: clean.Line(t.Path), Line: t.Line, Resolved: t.Resolved, Outdated: t.Outdated, ResolvedBy: t.ResolvedBy.person(),
		Comments: convert(t.Comments.Nodes, comment.clean),
	}
	if out.Line == 0 {
		out.Line = t.OriginalLine
	}
	return out
}

// check is a check run, or a status in GitHub's older form.
type check struct {
	Type       string `json:"__typename"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	DetailsURL string `json:"detailsUrl"`
	Context    string `json:"context"`
	State      string `json:"state"`
	TargetURL  string `json:"targetUrl"`
	Required   bool   `json:"isRequired"`
}

func (c check) clean() pull.Check {
	if c.Type == "StatusContext" {
		return pull.Check{Name: clean.Line(c.Context), URL: clean.URL(c.TargetURL), Result: statusResult(c.State), Required: c.Required}
	}
	return pull.Check{Name: clean.Line(c.Name), URL: clean.URL(c.DetailsURL), Result: runResult(c.Status, c.Conclusion), Required: c.Required}
}

type pullRequest struct {
	Title       string     `json:"title"`
	State       string     `json:"state"`
	Draft       bool       `json:"isDraft"`
	CreatedAt   time.Time  `json:"createdAt"`
	Author      *actor     `json:"author"`
	Base        string     `json:"baseRefName"`
	HeadBranch  string     `json:"headRefName"`
	Head        string     `json:"headRefOid"`
	Mergeable   string     `json:"mergeable"`
	MergeStatus string     `json:"mergeStateStatus"`
	Decision    string     `json:"reviewDecision"`
	MergedAt    *time.Time `json:"mergedAt"`
	MergedBy    *actor     `json:"mergedBy"`
	// AutoMerge is there while GitHub is set to merge by itself.
	AutoMerge *struct{} `json:"autoMergeRequest"`
	Requested nodes[struct {
		Reviewer *actor `json:"requestedReviewer"`
	}] `json:"reviewRequests"`
	Requests nodes[struct {
		At time.Time `json:"createdAt"`
		Of *actor    `json:"requestedReviewer"`
	}] `json:"requests"`
	Opinions nodes[review]  `json:"latestOpinionatedReviews"`
	Reviews  nodes[review]  `json:"reviews"`
	Comments nodes[comment] `json:"comments"`
	Threads  struct {
		nodes[thread]
		Total int `json:"totalCount"`
	} `json:"reviewThreads"`
	History nodes[struct {
		Commit struct {
			At      time.Time `json:"committedDate"`
			Parents struct {
				Total int `json:"totalCount"`
			} `json:"parents"`
		} `json:"commit"`
	}] `json:"history"`
	Commits nodes[struct {
		Commit struct {
			At     time.Time    `json:"committedDate"`
			Author commitAuthor `json:"author"`
			Rollup *struct {
				Contexts nodes[check] `json:"contexts"`
			} `json:"statusCheckRollup"`
		} `json:"commit"`
	}] `json:"commits"`
}

type pullRequestAnswer struct {
	Viewer     actor `json:"viewer"`
	Repository *struct {
		DefaultBranch *struct {
			Name string `json:"name"`
		} `json:"defaultBranchRef"`
		Squash      bool         `json:"squashMergeAllowed"`
		Merge       bool         `json:"mergeCommitAllowed"`
		Rebase      bool         `json:"rebaseMergeAllowed"`
		PullRequest *pullRequest `json:"pullRequest"`
	} `json:"repository"`
}

// PullRequest reads everything about one pull request. It waits a little if GitHub is still working out mergeability.
func (c *Client) PullRequest(ctx context.Context, ref pull.Ref) (pull.PR, error) {
	for try := 1; ; try++ {
		pr, err := c.PullRequestNow(ctx, ref)
		if err != nil || pr.MergeabilityKnown() || try == mergeableTries {
			return pr, err
		}
		select {
		case <-ctx.Done():
			return pull.PR{}, fmt.Errorf("read %s: %w", ref, context.Cause(ctx))
		case <-time.After(mergeablePause):
		}
	}
}

// PullRequestNow reads everything about one pull request and doesn't wait for anything.
func (c *Client) PullRequestNow(ctx context.Context, ref pull.Ref) (pull.PR, error) {
	var answer pullRequestAnswer
	if err := c.queryPR(ctx, ref, pullRequestQuery(), nil, &answer); err != nil {
		return pull.PR{}, err
	}
	if answer.Repository == nil || answer.Repository.PullRequest == nil {
		return pull.PR{}, fmt.Errorf("read %s: %w", ref, pull.ErrNotFound)
	}
	return answer.clean(ref), nil
}

func (a pullRequestAnswer) clean(ref pull.Ref) pull.PR {
	raw := a.Repository.PullRequest
	pr := pull.PR{
		Ref: ref, Title: clean.Line(raw.Title), State: state(raw.State), Draft: raw.Draft,
		Me: a.Viewer.person(), Author: raw.Author.person(), Opened: raw.CreatedAt,
		Head: clean.Line(raw.Head), HeadBranch: clean.Line(raw.HeadBranch), Base: clean.Line(raw.Base), PushedAt: raw.CreatedAt,
		Mergeable: mergeable(raw.Mergeable), Status: mergeStatus(raw.MergeStatus), Decision: decision(raw.Decision),
		MergedAt: value(raw.MergedAt), AutoMerge: raw.AutoMerge != nil,
		Opinions: convert(raw.Opinions.Nodes, review.clean), Reviews: convert(raw.Reviews.Nodes, review.clean),
		Comments: convert(raw.Comments.Nodes, comment.clean), ThreadCount: raw.Threads.Total,
	}
	if raw.MergedBy != nil {
		pr.MergedBy = raw.MergedBy.person()
	}
	if a.Repository.DefaultBranch != nil {
		pr.DefaultBranch = clean.Line(a.Repository.DefaultBranch.Name)
	}
	for _, method := range []struct {
		name    string
		allowed bool
	}{{"squash", a.Repository.Squash}, {"merge", a.Repository.Merge}, {"rebase", a.Repository.Rebase}} {
		if method.allowed {
			pr.Methods = append(pr.Methods, method.name)
		}
	}
	for _, request := range raw.Requested.Nodes {
		if request.Reviewer != nil {
			pr.Requested = append(pr.Requested, request.Reviewer.person())
		}
	}
	for _, request := range raw.Requests.Nodes {
		if request.Of != nil {
			pr.Requests = append(pr.Requests, pull.Request{Of: request.Of.person(), At: request.At})
		}
	}
	for _, t := range raw.Threads.Nodes {
		// Rules rely on every thread having an opener. GitHub can send one whose only comment was just deleted.
		if len(t.Comments.Nodes) > 0 {
			pr.Threads = append(pr.Threads, t.clean())
		}
	}
	for _, c := range raw.History.Nodes {
		if c.Commit.Parents.Total <= 1 {
			pr.Commits = append(pr.Commits, c.Commit.At)
		}
	}
	for _, c := range raw.Commits.Nodes {
		pr.PushedAt, pr.Pusher = c.Commit.At, c.Commit.Author.person()
		if c.Commit.Rollup != nil {
			pr.Checks = convert(c.Commit.Rollup.Contexts.Nodes, check.clean)
		}
	}
	return pr
}

func convert[From, To any](all []From, one func(From) To) []To {
	out := make([]To, len(all))
	for i, item := range all {
		out[i] = one(item)
	}
	return out
}

func value(at *time.Time) time.Time {
	if at == nil {
		return time.Time{}
	}
	return *at
}
