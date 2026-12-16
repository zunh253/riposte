// Package github reads pull requests. It can't write to them: see readOnly.
package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/cli/go-gh/v2/pkg/auth"

	"github.com/zunh253/riposte/internal/clean"
	"github.com/zunh253/riposte/internal/pull"
)

const (
	endpoint = "https://api.github.com/graphql"
	timeout  = 30 * time.Second
	// connectTimeout is much shorter than timeout, so that a blocked connection can be told from a slow answer.
	connectTimeout = 10 * time.Second
	// largestAnswer is far more than a pull request with all its comments needs.
	largestAnswer = 64 << 20
)

// errBlocked is what a program that a firewall doesn't know yet runs into: the connection just hangs.
var errBlocked = errors.New("can't connect to api.github.com. Are you online? If you use a firewall such as Little Snitch, allow riposte to connect there")

// errSpent is rare, because Riposte itself uses less than a tenth of what GitHub allows.
var errSpent = errors.New("your tools have used up what GitHub allows per hour. It starts again within the hour")

// Client asks GitHub's GraphQL interface.
type Client struct {
	http  *http.Client
	token string
}

// New uses the login of the gh program.
func New() (*Client, error) {
	token, _ := auth.TokenForHost("github.com")
	if token == "" {
		return nil, pull.ErrSignedOut
	}
	return newClient(token, &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: connectTimeout}).DialContext,
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: connectTimeout,
	}), nil
}

func newClient(token string, transport http.RoundTripper) *Client {
	return &Client{token: token, http: &http.Client{Timeout: timeout, Transport: readOnly{next: transport}}}
}

// queryPR asks about one pull request.
func (c *Client) queryPR(ctx context.Context, ref pull.Ref, text string, extra map[string]any, answer any) error {
	variables := map[string]any{"owner": ref.Owner, "repo": ref.Repo, "number": ref.Number}
	maps.Copy(variables, extra)
	if err := c.query(ctx, text, variables, answer); err != nil {
		return fmt.Errorf("read %s: %w", ref, err)
	}
	return nil
}

func (c *Client) query(ctx context.Context, text string, variables map[string]any, answer any) error {
	body, err := json.Marshal(map[string]any{"query": text, "variables": variables})
	if err != nil {
		return fmt.Errorf("write the query: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("write the query: %w", err)
	}
	request.Header.Set("Authorization", "bearer "+c.token)
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("User-Agent", "riposte")

	response, err := c.http.Do(request)
	if err != nil {
		return explain(err)
	}
	defer func() { _ = response.Body.Close() }()
	content, err := io.ReadAll(io.LimitReader(response.Body, largestAnswer))
	if err != nil {
		return explain(err)
	}
	return read(response.StatusCode, content, answer)
}

// read takes GitHub's answer apart. It reports a failed query with the status 200 and a list of errors.
func read(status int, content []byte, answer any) error {
	var envelope struct {
		Data    json.RawMessage `json:"data"`
		Message string          `json:"message"`
		Errors  []struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"errors"`
	}
	unreadable := json.Unmarshal(content, &envelope)
	switch {
	case status == http.StatusUnauthorized:
		return pull.ErrSignedOut
	case status != http.StatusOK:
		return fmt.Errorf("GitHub answered %d %s", status, clean.Line(envelope.Message))
	case unreadable != nil:
		return fmt.Errorf("read GitHub's answer: %w", unreadable)
	}
	if len(envelope.Errors) > 0 {
		switch first := envelope.Errors[0]; first.Type {
		case "NOT_FOUND":
			return pull.ErrNotFound
		case "RATE_LIMITED":
			return errSpent
		default:
			return fmt.Errorf("GitHub answered: %s", clean.Line(first.Message))
		}
	}
	if err := json.Unmarshal(envelope.Data, answer); err != nil {
		return fmt.Errorf("read GitHub's answer: %w", err)
	}
	return nil
}

// explain says why there was no answer.
func explain(err error) error {
	if dial, ok := errors.AsType[*net.OpError](err); ok && dial.Op == "dial" {
		return errBlocked
	}
	// The address is always the same, so only the reason is worth showing.
	if request, ok := errors.AsType[*url.Error](err); ok {
		err = request.Err
	}
	return fmt.Errorf("ask GitHub: %w", err)
}
