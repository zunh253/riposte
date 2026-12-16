package github_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/github"
	"github.com/zunh253/riposte/internal/program"
	"github.com/zunh253/riposte/internal/pull"
)

var months = pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}

const types = "com.github.pull_request.check_suite.status.changed.v1,com.github.pull_request.head.changed.v1," +
	"com.github.pull_request.merge_conflict.v1,com.github.pull_request.review.submitted.v1,com.github.pull_request.state.changed.v1"

func TestListen(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		answer error
		works  bool
	}{
		"something happened": {nil, true},
		"time is up":         {&program.Error{Name: "gh", Code: 8}, true},
		"not available":      {&program.Error{Name: "gh", Code: 1, Message: "unknown command"}, false},
		"no gh":              {errors.New("gh isn't installed"), false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var command string
			events := github.Events{Run: func(_ context.Context, name string, args ...string) ([]byte, error) {
				command = name + " " + strings.Join(args, " ")
				return nil, test.answer
			}}
			if err := events.Listen(t.Context(), months, 5*time.Minute); (err == nil) != test.works {
				t.Errorf("got %v", err)
			}
			want := "gh event listen --resource https://github.com/acme/web-app/pull/95 --event " + types + " --timeout 300s"
			if command != want {
				t.Errorf("ran %s", command)
			}
		})
	}
}

func TestStopRemovesOnlyItsOwnSubscription(t *testing.T) {
	t.Parallel()
	quoted := `"` + strings.ReplaceAll(types, ",", `","`) + `"`
	list := `[
		{"id":"sub_ours","resourceUrl":"https://github.com/Acme/web-app/pull/95","eventTypes":[` + quoted + `]},
		{"id":"sub_other_choice","resourceUrl":"https://github.com/acme/web-app/pull/95","eventTypes":["com.github.pull_request.state.changed.v1"]},
		{"id":"sub_other_pull","resourceUrl":"https://github.com/acme/web-app/pull/950","eventTypes":[` + quoted + `]},
		{"id":"--odd","resourceUrl":"https://github.com/acme/web-app/pull/95","eventTypes":[` + quoted + `]}]`
	var deleted []string
	events := github.Events{Run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
		if args[2] == "delete" {
			deleted = append(deleted, args[3:]...)
		}
		return []byte(list), nil
	}}
	if err := events.Stop(t.Context(), months); err != nil {
		t.Error(err)
	}
	if diff := cmp.Diff([]string{"sub_ours"}, deleted); diff != "" {
		t.Error(diff)
	}
}

func TestStopReportsProblems(t *testing.T) {
	t.Parallel()
	for name, run := range map[string]program.Runner{
		"no list":  func(context.Context, string, ...string) ([]byte, error) { return nil, errors.New("offline") },
		"odd list": func(context.Context, string, ...string) ([]byte, error) { return []byte("nothing"), nil },
	} {
		if err := (github.Events{Run: run}).Stop(t.Context(), months); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}
