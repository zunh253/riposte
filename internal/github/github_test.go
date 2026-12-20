package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
)

var ref = pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}

// answers plays GitHub and gives one answer after the other.
type answers struct {
	t        *testing.T
	status   int
	bodies   []string
	err      error
	requests []map[string]any
}

func (a *answers) RoundTrip(request *http.Request) (*http.Response, error) {
	if a.err != nil {
		return nil, a.err
	}
	var content struct{ Variables map[string]any }
	if err := json.NewDecoder(request.Body).Decode(&content); err != nil {
		a.t.Error(err)
	}
	body := a.bodies[min(len(a.requests), len(a.bodies)-1)]
	a.requests = append(a.requests, content.Variables)
	status := a.status
	if status == 0 {
		status = http.StatusOK
	}
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: request}, nil
}

func (a *answers) client() *Client { return newClient("secret-token", a) }

func recorded(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestPullRequest(t *testing.T) {
	t.Parallel()
	at := func(clock string) time.Time {
		moment, err := time.Parse(time.RFC3339, "2026-12-14T"+clock+":00Z")
		if err != nil {
			t.Fatal(err)
		}
		return moment
	}
	const head = "3f9c2ab000000000000000000000000000000000"
	aiko, jonas := pull.Person{Login: "aiko", Name: "Aiko"}, pull.Person{Login: "jonas", Name: "Jonas"}
	want := pull.PR{
		Ref: ref, Title: "WEB-311 Mark months held at the floor", State: pull.Open, Draft: true, Me: aiko, Author: jonas, Opened: at("10:00"),
		Head: head, HeadBranch: "web-311;$(id)", Base: "main", DefaultBranch: "main",
		PushedAt: at("12:00"), Pusher: pull.Person{Login: "Jonas at home"}, Commits: []time.Time{at("09:00")},
		Mergeable: pull.MergeableYes, Status: pull.StatusUnknown, Methods: []string{"squash", "rebase"}, AutoMerge: true,
		Requested: []pull.Person{aiko, {Login: "web"}}, Requests: []pull.Request{{Of: aiko, At: at("10:30")}},
		Opinions: []pull.Review{
			{ID: 11, Author: pull.Person{Login: "helper", Bot: true}, Verdict: pull.Approved, At: at("11:00")},
			{ID: 12, Author: pull.Ghost(), Verdict: pull.ChangesRequested, At: at("11:05"), Commit: head},
		},
		Reviews:  []pull.Review{{ID: 13, Author: aiko, Verdict: pull.Pending, URL: "https://github.com/acme/web-app/pull/95#r13"}},
		Comments: []pull.Comment{{ID: 14, Author: pull.Person{Login: "mina"}, Body: "First\nsecond", At: at("11:10")}},
		Threads: []pull.Thread{{
			ID: "PRRT_1", Path: "src/months.ts", Line: 12, Resolved: true, ResolvedBy: jonas, Outdated: true,
			Comments: []pull.Comment{{ID: 15, Author: aiko, Body: "Round up?", At: at("11:00"), URL: "https://github.com/acme/web-app/pull/95#r15"}},
		}},
		ThreadCount: 130,
		Checks: []pull.Check{
			{Name: "Build", URL: "https://ci.acme.example/1", Result: pull.Passed, Required: true},
			{Name: "Tests", URL: "https://ci.acme.example/2", Result: pull.Running, Required: true},
			{Name: "Lint", URL: "https://ci.acme.example/3", Result: pull.Failed},
			{Name: "deploy", Result: pull.Running},
			{Name: "coverage", URL: "https://ci.acme.example/4", Result: pull.Passed},
			{Name: "legacy", URL: "https://ci.acme.example/5", Result: pull.Failed},
		},
	}

	synctest.Test(t, func(t *testing.T) {
		github, start := &answers{t: t, bodies: []string{recorded(t, "pull-request.json")}}, time.Now()
		got, err := github.client().PullRequest(t.Context(), ref)
		if err != nil {
			t.Fatal(err)
		}
		if diff := cmp.Diff(want, got); diff != "" {
			t.Error(diff)
		}
		// A status that's unknown is asked for again, but not forever.
		if took := time.Since(start); took != 18*time.Second || len(github.requests) != 7 {
			t.Errorf("asked %d times in %v", len(github.requests), took)
		}
	})
}

func TestPullRequestWaitsForMergeability(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		unknown := recorded(t, "pull-request.json")
		github := &answers{t: t, bodies: []string{unknown, unknown, strings.Replace(unknown, "SOMETHING_NEW", "CLEAN", 1)}}
		got, err := github.client().PullRequest(t.Context(), ref)
		if err != nil || got.Status != pull.StatusClean || len(github.requests) != 3 {
			t.Errorf("got %s after %d tries, %v", got.Status, len(github.requests), err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		defer cancel()
		github := &answers{t: t, bodies: []string{recorded(t, "pull-request.json")}}
		if _, err := github.client().PullRequest(ctx, ref); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v", err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		merged := strings.Replace(recorded(t, "pull-request.json"), `"OPEN"`, `"MERGED"`, 1)
		merged = strings.Replace(merged, `"mergedAt": null, "mergedBy": null`, `"mergedAt": "2026-12-14T13:00:00Z", "mergedBy": {"login": "mina"}`, 1)
		github := &answers{t: t, bodies: []string{merged}}
		got, err := github.client().PullRequest(t.Context(), ref)
		if err != nil || len(github.requests) != 1 || got.MergedBy.Login != "mina" || got.MergedAt.IsZero() {
			t.Errorf("got %v after %d tries, %v", got.MergedBy, len(github.requests), err)
		}
	})
}

func TestTimeline(t *testing.T) {
	t.Parallel()
	github := &answers{t: t, bodies: []string{recorded(t, "timeline-1.json"), recorded(t, "timeline-2.json")}}
	timeline, err := github.client().Timeline(t.Context(), ref)
	if err != nil {
		t.Fatal(err)
	}
	if after := []any{github.requests[0]["after"], github.requests[1]["after"]}; !cmp.Equal(after, []any{nil, "page2"}) {
		t.Errorf("asked for the pages %v", after)
	}
	var got []string
	for _, e := range timeline.Events {
		line := strings.Join([]string{e.At.Format("15:04"), e.Who.Login, string(e.Kind), e.Subject.Login, e.Text, string(e.Verdict)}, " ")
		got = append(got, strings.Join(strings.Fields(line), " "))
	}
	want := []string{
		"09:00 jonas committed a748f2b Round up", "10:01 jonas requested web", "11:00 mina reviewed APPROVED",
		"11:30 Jonas at home base-merged-in 0c11d2e Merge main", "11:31 jonas retracted mina", "11:32 ghost retracted ghost",
		"11:40 coverage remarked", "11:41 jonas force-pushed", "11:42 jonas made-draft", "11:43 jonas made-ready",
		"11:44 jonas closed-it", "11:45 jonas reopened-it", "11:46 ghost merged-into main", "10:00 jonas opened", "11:20 jonas replied",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
	if review := timeline.Events[2]; review.Points != 1 || !review.Dismissed || review.HasText {
		t.Errorf("got the review %+v", review)
	}
}

func TestForBranch(t *testing.T) {
	t.Parallel()
	acme := pull.Repository{Owner: "acme", Name: "web-app"}
	for name, test := range map[string]struct {
		answer string
		want   int
		err    string
	}{
		"open one first":  {`{"data":{"repository":{"pullRequests":{"nodes":[{"number":99,"state":"CLOSED"},{"number":95,"state":"OPEN"},{"number":90,"state":"OPEN"}]}}}}`, 95, ""},
		"newest if none":  {`{"data":{"repository":{"pullRequests":{"nodes":[{"number":99,"state":"MERGED"},{"number":95,"state":"CLOSED"}]}}}}`, 99, ""},
		"no pull request": {`{"data":{"repository":{"pullRequests":{"nodes":[]}}}}`, 0, `the branch "web-311" has no pull request in acme/web-app`},
		"no repository":   {`{"data":{"repository":null}}`, 0, "not found"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := (&answers{t: t, bodies: []string{test.answer}}).client().ForBranch(t.Context(), acme, "web-311")
			if test.err == "" && (err != nil || got.Number != test.want) {
				t.Errorf("got %v, %v", got, err)
			}
			if test.err != "" && (err == nil || !strings.Contains(err.Error(), test.err)) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestErrorsAreExplained(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		github *answers
		is     error
		says   string
	}{
		"signed out":        {&answers{status: 401, bodies: []string{`{"message":"Bad credentials"}`}}, pull.ErrSignedOut, "gh auth login"},
		"server down":       {&answers{status: 502, bodies: []string{`{"message":"Bad \u001b[2Jgateway"}`}}, nil, "GitHub answered 502 Bad gateway"},
		"not found":         {&answers{bodies: []string{`{"data":{"repository":null},"errors":[{"type":"NOT_FOUND","message":"Could not resolve"}]}`}}, pull.ErrNotFound, "read acme/web-app#95: not found"},
		"odd answer":        {&answers{bodies: []string{"<html>"}}, nil, "read GitHub's answer"},
		"odd data":          {&answers{bodies: []string{`{"data": 7}`}}, nil, "read GitHub's answer"},
		"no pull request":   {&answers{bodies: []string{`{"data":{"repository":{"pullRequest":null}}}`}}, pull.ErrNotFound, "not found"},
		"limit used up":     {&answers{bodies: []string{`{"errors":[{"type":"RATE_LIMITED","message":"API rate limit exceeded"}]}`}}, nil, "used up what GitHub allows per hour"},
		"blocked":           {&answers{err: &net.OpError{Op: "dial", Net: "tcp", Err: errors.New("timed out")}}, errBlocked, "firewall"},
		"broken connection": {&answers{err: errors.New("connection reset")}, nil, "ask GitHub: connection reset"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			test.github.t = t
			for what, ask := range map[string]func(*Client) error{
				"state":   func(c *Client) error { _, err := c.PullRequest(t.Context(), ref); return err },
				"history": func(c *Client) error { _, err := c.Timeline(t.Context(), ref); return err },
			} {
				err := ask(test.github.client())
				if err == nil || !strings.Contains(err.Error(), test.says) || (test.is != nil && !errors.Is(err, test.is)) {
					t.Errorf("%s: got %v", what, err)
				}
				if err != nil && strings.Contains(err.Error(), "secret-token") {
					t.Errorf("%s: the message contains the token: %v", what, err)
				}
			}
		})
	}
}

// This is the promise that Riposte can't change anything on GitHub.
func TestOnlyQueriesLeave(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		method, address, body string
		want                  error
	}{
		"query":                   {http.MethodPost, endpoint, `{"query":"query A { viewer { login } }"}`, nil},
		"mutation":                {http.MethodPost, endpoint, `{"query":"mutation { mergePullRequest(input: {}) { clientMutationId } }"}`, errWrite},
		"mutation after a query":  {http.MethodPost, endpoint, `{"query":"query A { viewer { login } } mutation B { x }","operationName":"B"}`, errWrite},
		"subscription":            {http.MethodPost, endpoint, `{"query":"subscription { x }"}`, errWrite},
		"mutation as a comment":   {http.MethodPost, endpoint, `{"query":"# query\nmutation { x }"}`, errWrite},
		"merge through REST":      {http.MethodPut, "https://api.github.com/repos/acme/web-app/pulls/95/merge", `{}`, errWrite},
		"comment through REST":    {http.MethodPost, "https://api.github.com/repos/acme/web-app/issues/95/comments", `{"query":"query A { x }"}`, errWrite},
		"other server":            {http.MethodPost, "https://api.github.com.evil.example/graphql", `{"query":"query A { x }"}`, errWrite},
		"unencrypted":             {http.MethodPost, "http://api.github.com/graphql", `{"query":"query A { x }"}`, errWrite},
		"something unreadable":    {http.MethodPost, endpoint, `query`, errWrite},
		"nothing":                 {http.MethodPost, endpoint, "", errWrite},
		"others' text in a value": {http.MethodPost, endpoint, `{"query":"query A { x }","variables":{"branch":"mutation { x }"}}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			sent := ""
			guard := readOnly{next: transport(func(request *http.Request) (*http.Response, error) {
				body, err := io.ReadAll(request.Body)
				sent = string(body)
				return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody}, err
			})}
			request, err := http.NewRequestWithContext(t.Context(), test.method, test.address, bytes.NewReader([]byte(test.body)))
			if err != nil {
				t.Fatal(err)
			}
			response, err := guard.RoundTrip(request)
			if response != nil {
				_ = response.Body.Close()
			}
			if !errors.Is(err, test.want) {
				t.Errorf("got %v, want %v", err, test.want)
			}
			if want := map[bool]string{true: test.body, false: ""}[test.want == nil]; sent != want {
				t.Errorf("sent %q, want %q", sent, want)
			}
		})
	}
}

type transport func(*http.Request) (*http.Response, error)

func (t transport) RoundTrip(request *http.Request) (*http.Response, error) { return t(request) }

func TestRecent(t *testing.T) {
	t.Parallel()
	entry := func(owner, name, permission, archived, title string) string {
		return `{"number":7,"title":"` + title + `","repository":{"name":"` + name + `","owner":{"login":"` + owner + `"},"viewerPermission":"` + permission + `","isArchived":` + archived + `}}`
	}
	github := &answers{t: t, bodies: []string{`{"data":{"mine":{"nodes":[` +
		entry("acme", "web-app", "ADMIN", "false", `WEB-1\u001b[2J: Go`) + "," + entry("somebody", "library", "READ", "false", "A fix") + `]},"others":{"nodes":[` +
		entry("acme", "api", "WRITE", "false", "API-1") + "," + entry("acme", "old", "ADMIN", "true", "Old") + `]}}}`}}
	got, err := github.client().Recent(t.Context(), time.Date(2026, 9, 15, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	want := []pull.Summary{{Ref: pull.Ref{Owner: "acme", Repo: "web-app", Number: 7}, Title: "WEB-1: Go"}, {Ref: pull.Ref{Owner: "acme", Repo: "api", Number: 7}, Title: "API-1"}}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
	if asked := github.requests[0]["others"]; asked != "is:pr reviewed-by:@me -author:@me created:>=2026-09-15 sort:updated-desc" {
		t.Errorf("asked %s", asked)
	}
	if _, err := (&answers{t: t, status: 401, bodies: []string{"{}"}}).client().Recent(t.Context(), time.Time{}); !errors.Is(err, pull.ErrSignedOut) {
		t.Errorf("got %v", err)
	}
}

func TestViewer(t *testing.T) {
	t.Parallel()
	got, err := (&answers{t: t, bodies: []string{`{"data":{"viewer":{"login":"aiko","name":"Aiko"}}}`}}).client().Viewer(t.Context())
	if err != nil || got != (pull.Person{Login: "aiko", Name: "Aiko"}) {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := (&answers{t: t, status: 401, bodies: []string{"{}"}}).client().Viewer(t.Context()); !errors.Is(err, pull.ErrSignedOut) {
		t.Errorf("got %v", err)
	}
}
