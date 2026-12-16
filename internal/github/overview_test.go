package github

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/pull"
)

func TestOverview(t *testing.T) {
	t.Parallel()
	github := &answers{t: t, bodies: []string{recorded(t, "overview.json")}}
	since := time.Date(2026, 12, 14, 0, 0, 0, 0, time.FixedZone("EET", 2*60*60))
	got, err := github.client().Overview(t.Context(), []string{"acme", "aiko"}, since)
	if err != nil {
		t.Fatal(err)
	}
	want := pull.Overview{
		Budget: pull.Budget{Left: 4321, Until: time.Date(2026, 12, 14, 13, 0, 0, 0, time.UTC)},
		Glances: []pull.Glance{
			{Ref: ref, Mark: "2026-12-14T11:00:00Z OPEN false 7777777 true", Requested: true},
			{Ref: pull.Ref{Owner: "acme", Repo: "design-kit", Number: 166}, Mark: "2026-12-14T11:58:00Z OPEN false 3f9c2ab APPROVED SUCCESS false"},
			{Ref: pull.Ref{Owner: "acme", Repo: "api", Number: 109}, Mark: "2026-12-14T09:20:00Z MERGED false 2 APPROVED false"},
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
	asked := map[string]any{
		"mine":        "is:pr is:open archived:false user:acme user:aiko author:@me",
		"asked":       "is:pr is:open archived:false user:acme user:aiko review-requested:@me",
		"reviewed":    "is:pr is:open archived:false user:acme user:aiko reviewed-by:@me -author:@me",
		"myMerged":    "is:pr is:merged merged:>=2026-12-14T00:00:00+02:00 user:acme user:aiko author:@me",
		"theirMerged": "is:pr is:merged merged:>=2026-12-14T00:00:00+02:00 user:acme user:aiko reviewed-by:@me -author:@me",
	}
	if diff := cmp.Diff(asked, github.requests[0]); diff != "" {
		t.Error(diff)
	}
}
