package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/pull"
)

// nothingHappened is how `gh event listen` ends when its time is up.
const nothingHappened = 8

func eventTypes() []string {
	return []string{
		"com.github.pull_request.check_suite.status.changed.v1",
		"com.github.pull_request.head.changed.v1",
		"com.github.pull_request.merge_conflict.v1",
		"com.github.pull_request.review.submitted.v1",
		"com.github.pull_request.state.changed.v1",
	}
}

// Events listens to what happens on pull requests, through the gh program.
type Events struct {
	Run program.Runner
}

// Listen returns when something happened or the time is up. An error means that listening isn't possible.
func (e Events) Listen(ctx context.Context, ref pull.Ref, limit time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, limit+time.Minute)
	defer cancel()
	_, err := e.Run(ctx, "gh", "event", "listen", "--resource", ref.URL(), "--event", strings.Join(eventTypes(), ","),
		"--timeout", fmt.Sprintf("%ds", int(limit.Seconds())))
	var failed *program.Error
	if errors.As(err, &failed) && failed.Code == nothingHappened {
		return nil
	}
	if err != nil {
		return fmt.Errorf("listen to %s: %w", ref, err)
	}
	return nil
}

// Stop removes the subscription that Listen created. Another tool listens to its own choice of events, so a
// subscription with a different choice isn't ours.
func (e Events) Stop(ctx context.Context, ref pull.Ref) error {
	out, err := e.Run(ctx, "gh", "event", "subscription", "list", "--limit", "200", "--json", "id,eventTypes,resourceUrl")
	if err != nil {
		return fmt.Errorf("list event subscriptions: %w", err)
	}
	var subscriptions []struct {
		ID       string   `json:"id"`
		Types    []string `json:"eventTypes"`
		Resource string   `json:"resourceUrl"`
	}
	if err := json.Unmarshal(out, &subscriptions); err != nil {
		return fmt.Errorf("read the event subscriptions: %w", err)
	}
	valid := regexp.MustCompile(`^[A-Za-z0-9_]+$`)
	for _, subscription := range subscriptions {
		slices.Sort(subscription.Types)
		ours := strings.EqualFold(subscription.Resource, ref.URL()) && slices.Equal(subscription.Types, eventTypes())
		if !ours || !valid.MatchString(subscription.ID) {
			continue
		}
		if _, err := e.Run(ctx, "gh", "event", "subscription", "delete", subscription.ID); err != nil {
			return fmt.Errorf("remove the event subscription: %w", err)
		}
	}
	return nil
}
