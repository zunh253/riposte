package alert_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/pull"
)

var (
	noon = time.Date(2026, time.December, 14, 12, 0, 0, 0, time.UTC)
	me   = pull.Person{Login: "robin"}
	mina = pull.Person{Login: "mina", Name: "Mina Sato"}
)

func row(number int, author pull.Person, reason board.Reason, sentence string) board.Row {
	return board.Row{
		PR:   pull.PR{Ref: pull.Ref{Owner: "acme", Repo: "api", Number: number}, Title: "API-7 Cache the rates", Me: me, Author: author},
		Team: "API", Reason: reason, Group: reason.Group(), Sentence: sentence, Since: noon,
	}
}

func TestReasons(t *testing.T) {
	t.Parallel()
	asked := row(5, me, board.ForAnswer, "Claude asks: Round up?")
	asked.Work.Questions = []board.Question{{Text: "Round up?", Asked: noon}, {Text: "And down?", Asked: noon.Add(time.Minute)}}
	merged := row(6, mina, board.ForOthers, "")
	type said struct{ Kind, Title, Text string }
	for name, test := range map[string]struct {
		list board.List
		want []said
	}{
		"nothing": {board.List{}, nil},
		// The list shows these. None of them is worth an interruption.
		"silent": {board.List{Rows: []board.Row{
			row(1, me, board.ForChecks, "CI failed: test"), row(2, me, board.ForPoints, "2 points to answer"), row(3, me, board.ForConflict, "Conflicts with main"),
			row(4, me, board.ForMerge, "Ready to merge"), row(5, me, board.ForClaude, "Working"), row(6, me, board.ForOthers, "Waiting for CI"),
			row(7, me, board.ForLook, "Ask Mina for another look"), row(8, me, board.ForDraft, "Draft"),
		}}, nil},
		"new":        {board.List{Rows: []board.Row{row(1, mina, board.ForReview, "Mina asks for a review")}}, []said{{"new", "New from Mina", "api#1 Cache the rates"}}},
		"go-ahead":   {board.List{Rows: []board.Row{row(2, me, board.ForGoAhead, "Ready to merge")}}, []said{{"needed", "Ready to merge: api#2", "Cache the rates"}}},
		"permission": {board.List{Rows: []board.Row{row(3, me, board.ForHelp, "Claude asks for permission")}}, []said{{"needed", "Claude asks for permission: api#3", "Cache the rates"}}},
		"stopped":    {board.List{Rows: []board.Row{row(4, me, board.ForHalt, "Claude stopped")}}, []said{{"needed", "Claude stopped: api#4", "Cache the rates"}}},
		"questions":  {board.List{Rows: []board.Row{asked}}, []said{{"needed", "Claude asks about api#5", "Round up?"}, {"needed", "Claude asks about api#5", "And down?"}}},
		"merged":     {board.List{Done: []board.Done{{PR: merged.PR, Team: "API"}}}, []said{{"merged", "Merged: api#6", "Cache the rates"}}},
	} {
		var got []said
		ids := map[string]bool{}
		for _, r := range alert.Reasons(test.list) {
			got = append(got, said{string(r.Kind), r.Title, r.Text})
			if ids[r.ID()] {
				t.Errorf("%s: %s is there twice", name, r.ID())
			}
			ids[r.ID()] = true
		}
		if diff := cmp.Diff(test.want, got); diff != "" {
			t.Errorf("%s: %s", name, diff)
		}
	}
}

func reason(kind alert.Kind, number int) alert.Reason {
	return alert.Reason{Kind: kind, PR: pull.Ref{Owner: "acme", Repo: "api", Number: number}, Key: string(kind), Title: "title", Text: "text"}
}

func TestDecide(t *testing.T) {
	t.Parallel()
	needed, fresh, merged := reason(alert.Needed, 1), reason(alert.New, 2), reason(alert.Merged, 3)
	all := []alert.Reason{needed, fresh, merged}
	told := alert.Known{needed.ID(): {}, fresh.ID(): {}, merged.ID(): {}}
	shown := map[string]bool{"acme/api#1": true, "acme/api#2": true, "acme/api#3": true}
	looked := alert.State{Looked: true}
	for name, test := range map[string]struct {
		reasons  []alert.Reason
		known    alert.Known
		now      alert.Moment
		announce []alert.Reason
		after    alert.Known
		waiting  int
	}{
		"all of them":        {all, nil, alert.Moment{Shown: shown}, all, told, 2},
		"only once":          {all, told, alert.Moment{Shown: shown}, nil, told, 2},
		"one is gone":        {all[:1], told, alert.Moment{}, nil, alert.Known{needed.ID(): {}}, 1},
		"and back":           {all[:2], alert.Known{needed.ID(): {}}, alert.Moment{}, all[1:2], alert.Known{needed.ID(): {}, fresh.ID(): {}}, 2},
		"while you look":     {all, nil, alert.Moment{Looking: true, Shown: shown}, nil, alert.Known{needed.ID(): looked, fresh.ID(): looked, merged.ID(): looked}, 1},
		"hidden by a filter": {all[1:2], nil, alert.Moment{Looking: true}, nil, alert.Known{fresh.ID(): {}}, 1},
		"looked at later":    {all[1:2], told, alert.Moment{Looking: true, Shown: shown}, nil, alert.Known{fresh.ID(): looked}, 0},
		"stays looked at":    {all[1:2], alert.Known{fresh.ID(): looked}, alert.Moment{}, nil, alert.Known{fresh.ID(): looked}, 0},
		"quiet hours":        {all, nil, alert.Moment{Quiet: true, Shown: shown}, nil, alert.Known{merged.ID(): {}}, 2},
		"and afterwards":     {all, alert.Known{merged.ID(): {}}, alert.Moment{Shown: shown}, all[:2], told, 2},
		"nothing":            {nil, told, alert.Moment{}, nil, alert.Known{}, 0},
	} {
		announce, after := alert.Decide(test.reasons, test.known, test.now)
		if diff := cmp.Diff(test.announce, announce) + cmp.Diff(test.after, after); diff != "" {
			t.Errorf("%s: %s", name, diff)
		}
		if got := alert.Waiting(test.reasons, after); got != test.waiting {
			t.Errorf("%s: %d are waiting", name, got)
		}
	}
}

func TestBundle(t *testing.T) {
	t.Parallel()
	again := reason(alert.Needed, 1)
	again.Key = "another question"
	for name, test := range map[string]struct {
		reasons     []alert.Reason
		kind        alert.Kind
		title, text string
	}{
		"one":          {[]alert.Reason{reason(alert.New, 1)}, alert.New, "title", "text"},
		"three":        {[]alert.Reason{reason(alert.Needed, 1), reason(alert.Needed, 2), reason(alert.Needed, 3)}, alert.Needed, "3 pull requests need you", "api#1, api#2, api#3"},
		"of each":      {[]alert.Reason{reason(alert.Merged, 4), reason(alert.New, 2), reason(alert.New, 3), reason(alert.Needed, 1)}, alert.Needed, "1 pull request needs you, 2 are new, 1 was merged", "api#1, api#2, api#3, api#4"},
		"merged":       {[]alert.Reason{reason(alert.Merged, 4), reason(alert.Merged, 5)}, alert.Merged, "2 pull requests were merged", "api#4, api#5"},
		"on one of us": {[]alert.Reason{reason(alert.Needed, 1), again}, alert.Needed, "1 pull request needs you", "api#1"},
	} {
		got, some := alert.Bundle(test.reasons)
		if !some || got.Kind != test.kind || got.Title != test.title || got.Text != test.text || len(got.For) != len(test.reasons) {
			t.Errorf("%s: got %+v", name, got)
		}
	}
	if _, some := alert.Bundle(nil); some {
		t.Error("an alert about nothing")
	}
}
