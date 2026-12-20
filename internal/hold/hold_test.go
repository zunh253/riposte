package hold_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/follow"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
)

const head = "3f9c2ab000000000000000000000000000000000"

var ref = pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}

// table plays GitHub and the database, between the process that waits and you.
type table struct {
	mu       sync.Mutex
	pr       pull.PR
	err      error
	hold     hold.Hold
	renewals int
	storeErr error
	answers  []question.Question
}

func (w *table) change(how func(*table)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	how(w)
}

func (w *table) PullRequest(context.Context, pull.Ref) (pull.PR, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.pr, w.err
}

func (w *table) Listen(ctx context.Context, _ pull.Ref, limit time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(limit):
		return nil
	}
}

func (w *table) StartHold(_ context.Context, h hold.Hold) (int64, error) {
	w.change(func(w *table) { w.hold = h })
	return 7, w.storeErr
}

func (w *table) Hold(context.Context, int64) (hold.Hold, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.hold, nil
}

func (w *table) RenewHold(context.Context, int64, time.Time) error {
	w.change(func(w *table) { w.renewals++ })
	return nil
}

func (w *table) EndHold(ctx context.Context, _ int64, outcome hold.Outcome, _ time.Time) error {
	w.change(func(w *table) { w.hold.Outcome = outcome })
	return ctx.Err()
}

func (w *table) NewAnswers(context.Context, pull.Ref, pull.Role) ([]question.Question, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.answers, nil
}

func ready() pull.PR {
	mina := pull.Person{Login: "mina", Name: "Mina"}
	return pull.PR{
		Ref: ref, State: pull.Open, Me: pull.Person{Login: "aiko"}, Author: pull.Person{Login: "aiko"}, Head: head, Base: "main", DefaultBranch: "main",
		Mergeable: pull.MergeableYes, Status: pull.StatusClean, Opinions: []pull.Review{{ID: 1, Author: mina, Verdict: pull.Approved}},
		Checks: []pull.Check{{Name: "Tests", Result: pull.Passed, Required: true}},
	}
}

// keep holds a ready pull request while something happens to it after an hour.
func keep(t *testing.T, role pull.Role, before, after func(*table)) (w *table, result hold.Result, took time.Duration, err error) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		w = &table{pr: ready()}
		if before != nil {
			before(w)
		}
		seen := pull.SeenFrom(w.pr.Signals(role, time.Now(), true))
		start := time.Now()
		go func() {
			time.Sleep(time.Hour)
			if after != nil {
				w.change(after)
			}
		}()
		keeper := hold.Keeper{Memory: w, Answers: w, Watcher: follow.Watcher{Source: w, Events: w, Now: time.Now}}
		result, err = keeper.Keep(t.Context(), hold.Hold{Ref: ref, Kind: hold.KindFor(role), Head: head, Text: "Squash."}, follow.Wish{Ref: ref, Role: role, Seen: seen})
		took = time.Since(start)
		synctest.Wait()
		time.Sleep(time.Hour)
	})
	return w, result, took, err
}

func TestYouDecide(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		role    pull.Role
		happens func(*table)
		outcome hold.Outcome
		why     string
	}{
		"go":                 {pull.Author, func(w *table) { w.hold.Decision = hold.Go }, hold.WentAhead, ""},
		"go for an approval": {pull.Reviewer, func(w *table) { w.hold.Decision = hold.Go }, hold.WentAhead, ""},
		"not yet":            {pull.Author, func(w *table) { w.hold.Decision, w.hold.Note = hold.NotYet, "after the release" }, hold.SentBack, ""},
		"go, but a push":     {pull.Author, func(w *table) { w.hold.Decision, w.pr.Head = hold.Go, "9ab41c0" }, hold.Stale, "the head moved from 3f9c2ab to 9ab41c0"},
		"go, but CI is red": {pull.Author, func(w *table) {
			w.hold.Decision, w.pr.Checks = hold.Go, []pull.Check{{Name: "Tests", Result: pull.Failed, Required: true}}
		}, hold.Stale, "it's not ready any more: required CI failed: Tests"},
		"go, but it's merged":  {pull.Author, func(w *table) { w.hold.Decision, w.pr.State = hold.Go, pull.Merged }, hold.Stale, "the pull request is merged"},
		"approve, but a draft": {pull.Reviewer, func(w *table) { w.hold.Decision, w.pr.Draft = hold.Go, true }, hold.Stale, "it's a draft again"},
		"approve, but CI red": {pull.Reviewer, func(w *table) {
			w.hold.Decision, w.pr.Checks = hold.Go, []pull.Check{{Name: "Tests", Result: pull.Failed, Required: true}}
		}, hold.Stale, "required CI failed: Tests"},
		"somebody else holds": {pull.Author, func(w *table) { w.hold.Outcome = hold.Gone }, hold.Gone, "another session took over"},
		"go for an update without an approval": {pull.Lander, func(w *table) {
			w.hold.Decision, w.pr.Opinions, w.pr.Decision, w.pr.Status = hold.Go, nil, pull.DecisionReviewRequired, pull.StatusBlocked
		}, hold.WentAhead, ""},
		"go for an update, but a conflict": {pull.Lander, func(w *table) {
			w.hold.Decision, w.pr.Mergeable = hold.Go, pull.Conflicting
		}, hold.Stale, "it's not ready any more: conflicts with main"},
		"go for an update, but a push": {
			pull.Lander, func(w *table) { w.hold.Decision, w.pr.Head = hold.Go, "9ab41c0" }, hold.Stale,
			"the head moved from 3f9c2ab to 9ab41c0",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			w, result, took, err := keep(t, test.role, nil, test.happens)
			if err != nil || result.Outcome != test.outcome || result.Why != test.why || w.hold.Outcome != test.outcome {
				t.Errorf("got %+v, %v", result, err)
			}
			if result.Outcome == hold.SentBack && result.Note != "after the release" {
				t.Errorf("got the note %q", result.Note)
			}
			if took < time.Hour || took > time.Hour+5*time.Second {
				t.Errorf("it took %v to notice", took-time.Hour)
			}
			if w.renewals < 110 || w.renewals > 120 {
				t.Errorf("renewed %d times in an hour", w.renewals)
			}
		})
	}
}

func TestNewsComesFirst(t *testing.T) {
	t.Parallel()
	_, result, took, err := keep(t, pull.Author, nil, func(w *table) {
		w.pr.Comments = []pull.Comment{{ID: 5, Author: pull.Person{Login: "mina"}, Body: "One more thing."}}
	})
	if err != nil || result.Outcome != hold.Stale || result.Why != "" || len(result.PR.Comments) != 1 || took > 70*time.Minute {
		t.Errorf("got %+v after %v, %v", result, took, err)
	}
}

func TestAnAnswerComesFirstToo(t *testing.T) {
	t.Parallel()
	_, result, took, err := keep(t, pull.Author, nil, func(w *table) { w.answers = []question.Question{{ID: 3}} })
	if err != nil || result.Outcome != hold.Stale || result.Why != "" || result.PR.Head != head || took > time.Hour+5*time.Second {
		t.Errorf("got %+v after %v, %v", result, took, err)
	}
}

func TestNotReadyInTheFirstPlace(t *testing.T) {
	t.Parallel()
	w, result, took, err := keep(t, pull.Author, func(w *table) { w.pr.Opinions = nil }, nil)
	if err != nil || result.Outcome != hold.Stale || !strings.Contains(result.Why, "no approval yet") || took > 0 || w.hold.Text != "" {
		t.Errorf("got %+v after %v, %v", result, took, err)
	}
}

func TestProblems(t *testing.T) {
	t.Parallel()
	offline := errors.New("offline")
	if _, _, _, err := keep(t, pull.Author, func(w *table) { w.err = offline }, nil); !errors.Is(err, offline) {
		t.Errorf("got %v", err)
	}
	if _, _, _, err := keep(t, pull.Author, func(w *table) { w.storeErr = offline }, nil); !errors.Is(err, offline) {
		t.Errorf("got %v", err)
	}
	// It can't be checked, so nothing goes ahead.
	w, _, _, err := keep(t, pull.Author, nil, func(w *table) { w.hold.Decision, w.err = hold.Go, offline })
	if !errors.Is(err, offline) || w.hold.Outcome != hold.Gone {
		t.Errorf("got %v, %v", err, w.hold.Outcome)
	}
	// GitHub stays out of reach.
	w, _, took, err := keep(t, pull.Author, nil, func(w *table) { w.err = offline })
	if _, unreachable := errors.AsType[*follow.UnreachableError](err); !unreachable || w.hold.Outcome != hold.Gone || took > 2*time.Hour {
		t.Errorf("got %v after %v, %v", err, took, w.hold.Outcome)
	}
}

func TestClosingTheTabEndsTheHold(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &table{pr: ready()}
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		keeper := hold.Keeper{Memory: w, Answers: w, Watcher: follow.Watcher{Source: w, Events: w, Now: time.Now}}
		seen := pull.SeenFrom(w.pr.Signals(pull.Author, time.Now(), true))
		_, err := keeper.Keep(ctx, hold.Hold{Ref: ref, Kind: hold.Merge, Head: head}, follow.Wish{Ref: ref, Role: pull.Author, Seen: seen})
		if !errors.Is(err, context.DeadlineExceeded) || w.hold.Outcome != hold.Gone {
			t.Errorf("got %v, %v", err, w.hold.Outcome)
		}
	})
}

func TestLines(t *testing.T) {
	t.Parallel()
	at := func(minute int) time.Time { return time.Date(2026, 12, 14, 12, minute, 0, 0, time.UTC) }
	got := hold.Lines([]hold.Hold{
		{Kind: hold.Merge, Head: head, Started: at(0), Decision: hold.NotYet, Note: "after the release", Decided: at(5)},
		{Kind: hold.Merge, Head: head, Started: at(10), Outcome: hold.Gone},
		{Kind: hold.Approve, Head: head, Started: at(20), Decision: hold.Go, Decided: at(21)},
	}, pull.Person{Login: "aiko", Name: "Aiko"})
	want := []pull.Line{
		{At: at(0), Who: "Claude", Text: "asked for the go-ahead to merge 3f9c2ab"},
		{At: at(5), Who: "Aiko (aiko)", Text: "said not yet: after the release"},
		{At: at(10), Who: "Claude", Text: "asked for the go-ahead to merge 3f9c2ab"},
		{At: at(20), Who: "Claude", Text: "asked for the go-ahead to approve 3f9c2ab"},
		{At: at(21), Who: "Aiko (aiko)", Text: "gave the go-ahead"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}
