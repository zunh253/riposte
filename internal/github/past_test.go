package github

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
)

func TestPast(t *testing.T) {
	t.Parallel()
	last := strings.Replace(recorded(t, "timeline-2.json"), `"hasNextPage": true`, `"hasNextPage": false`, 1)
	github := &answers{t: t, bodies: []string{recorded(t, "past-1.json"), recorded(t, "past-2.json"), last}}
	from, to := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	got, err := github.client().Past(t.Context(), []string{"acme", "aiko"}, from, to)
	if err != nil {
		t.Fatal(err)
	}
	at := func(hour, minute int) time.Time { return time.Date(2026, 12, 14, hour, minute, 0, 0, time.UTC) }
	aiko, jonas := pull.Person{Login: "aiko", Name: "Aiko"}, pull.Person{Login: "jonas", Name: "Jonas"}
	want := pull.Timeline{Ref: ref, Title: "WEB-311 Mark months", Me: aiko, Events: []pull.Event{
		{At: at(10, 1), Who: pull.Ghost(), Kind: pull.Requested, Subject: aiko},
		{At: at(11, 0), Who: aiko, Kind: pull.Reviewed, Verdict: pull.Approved},
		{At: at(12, 0), Who: pull.Ghost(), Kind: pull.MergedInto, Text: "main"},
		{At: at(10, 0), Who: jonas, Kind: pull.Opened},
		{At: at(9, 0), Who: jonas, Kind: pull.Committed},
	}}
	if len(got) != 2 {
		t.Fatalf("got %d pull requests", len(got))
	}
	if diff := cmp.Diff(want, got[0]); diff != "" {
		t.Error(diff)
	}
	if got[1].Ref.Number != 96 || len(github.requests) != 3 || github.requests[2]["number"] != float64(96) {
		t.Errorf("the long one wasn't read by itself: %+v, %v", got[1].Ref, github.requests)
	}
	asked := map[string]any{
		"search": "is:pr (author:@me OR reviewed-by:@me) updated:2026-12-14T00:00:00Z..2026-12-17T00:00:00Z (user:acme OR user:aiko)", "after": "page2",
	}
	if diff := cmp.Diff(asked, github.requests[1]); diff != "" {
		t.Error(diff)
	}
}

func TestPastLeavesRequestsForOthers(t *testing.T) {
	t.Parallel()
	scarce := strings.Replace(recorded(t, "past-1.json"), "4321", "999", 1)
	github := &answers{t: t, bodies: []string{scarce}}
	if _, err := github.client().Past(t.Context(), nil, time.Time{}, time.Time{}); !errors.Is(err, errScarce) || len(github.requests) != 1 {
		t.Errorf("%v after %d requests", err, len(github.requests))
	}
}
