package question_test

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/follow"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
)

func TestParse(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]question.Question{
		"Keep the old name?\n- Yes\n- No": {Text: "Keep the old name?", Options: []string{"Yes", "No"}},
		"\n# Include archived items?\n\nMina expects them.\n\nThe issue doesn't say.\n\n- Leave them out: as today\n\n  - Include them: what Mina asked for\n\n": {
			Text: "Include archived items?", Context: "Mina expects them.\n\nThe issue doesn't say.",
			Options: []string{"Leave them out: as today", "Include them: what Mina asked for"},
		},
		"A \x1b[31mred\x1b[0m one?\r\n- a\r\n- b\r\n- c\r\n- d": {Text: "A red one?", Options: []string{"a", "b", "c", "d"}},
	} {
		got, err := question.Parse(text)
		if diff := cmp.Diff(want, got); diff != "" || err != nil {
			t.Errorf("%q: %v\n%s", text, err, diff)
		}
	}
}

func TestParseNothing(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"":                                  "first line has to be the question",
		"- Yes\n- No":                       "first line has to be the question",
		"Keep it?":                          "has 0",
		"Keep it?\n- Yes":                   "has 1",
		"Keep it?\n- 1\n- 2\n- 3\n- 4\n- 5": "has 5",
		"Keep it?\n- Yes\n-  \n- No":        `nothing can follow the options, but there's "-"`,
		"Keep it?\n- Yes\n- No\nThanks":     `there's "Thanks"`,
		strings.Repeat("x", 201) + "?\n- Yes\n- No":             "200 characters",
		"Keep it?\n- Yes\n- " + strings.Repeat("é", 201):        "200 characters",
		"Keep it?\n" + strings.Repeat("x", 1501) + "\n- a\n- b": "too much to read",
	} {
		if _, err := question.Parse(text); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: got %v, want %s", text, err, want)
		}
	}
	if _, err := question.Parse("Keep it?\n- " + strings.Repeat("é", 200) + "\n- No"); err != nil {
		t.Errorf("200 characters are fine in any language, got %v", err)
	}
}

func TestLines(t *testing.T) {
	t.Parallel()
	at := func(hour int) time.Time { return time.Date(2026, 12, 14, hour, 0, 0, 0, time.UTC) }
	options := []string{"Keep it", "Change it"}
	got := question.Lines([]question.Question{
		{Text: "One?", Options: options, Asked: at(9), Outcome: question.Answered, Answer: "Change it,\nplease", Ended: at(10)},
		{Text: "Two?", Options: options, Asked: at(11), Outcome: question.Left, Ended: at(12)},
		{Text: "Three?", Options: options, Asked: at(13), Outcome: question.Settled, Answer: "They agreed.", Ended: at(14)},
		{Text: "Four?", Options: options, Asked: at(15), Outcome: question.Over, Ended: at(16)},
		{Text: "Five?", Options: options, Asked: at(17)},
	}, pull.Person{Login: "aiko", Name: "Aiko"})
	want := []pull.Line{
		{At: at(9), Who: "Claude", Text: "asked: One?"},
		{At: at(10), Who: "Aiko (aiko)", Text: "answered: Change it, please"},
		{At: at(11), Who: "Claude", Text: "asked: Two?"},
		{At: at(12), Who: "Aiko (aiko)", Text: "left it to Claude: Keep it"},
		{At: at(13), Who: "Claude", Text: "asked: Three?"},
		{At: at(14), Who: "Claude", Text: "closed the question: They agreed."},
		{At: at(15), Who: "Claude", Text: "asked: Four?"},
		{At: at(17), Who: "Claude", Text: "asked: Five?"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Error(diff)
	}
}

var ref = pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}

// office plays GitHub, where nothing happens, and the database, where an answer arrives after a while.
type office struct {
	answered, broken atomic.Bool
	offline          error
}

func (o *office) PullRequest(ctx context.Context, _ pull.Ref) (pull.PR, error) {
	if o.offline != nil {
		return pull.PR{}, o.offline
	}
	return pull.PR{Ref: ref, State: pull.Open}, ctx.Err()
}

func (o *office) Listen(ctx context.Context, _ pull.Ref, limit time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(limit):
		return nil
	}
}

func (o *office) NewAnswers(context.Context, pull.Ref, pull.Role) ([]question.Question, error) {
	if o.broken.Load() {
		return nil, errors.New("the database is busy")
	}
	if o.answered.Load() {
		return []question.Question{{ID: 1}}, nil
	}
	return nil, nil
}

func TestWatch(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		before func(*office)
		after  func(*office)
		quiet  bool
		took   time.Duration
		err    error
	}{
		"an answer":                {nil, func(o *office) { o.answered.Store(true) }, false, time.Hour, nil},
		"an answer from before":    {func(o *office) { o.answered.Store(true) }, nil, false, 0, nil},
		"no answer":                {nil, nil, true, 12 * time.Hour, nil},
		"the database has trouble": {func(o *office) { o.broken.Store(true) }, func(o *office) { o.broken.Store(false); o.answered.Store(true) }, false, time.Hour, nil},
		"GitHub says no":           {func(o *office) { o.offline = pull.ErrSignedOut }, nil, false, time.Minute, pull.ErrSignedOut},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				o := &office{}
				if test.before != nil {
					test.before(o)
				}
				start := time.Now()
				go func() {
					time.Sleep(time.Hour)
					if test.after != nil {
						test.after(o)
					}
				}()
				result, err := question.Watch(t.Context(), o, follow.Watcher{Source: o, Events: o, Now: time.Now}, follow.Wish{Ref: ref, Role: pull.Author, Limit: 12 * time.Hour})
				took := time.Since(start)
				if !errors.Is(err, test.err) || result.Quiet != test.quiet || took < test.took || took > test.took+6*time.Minute || (!test.quiet && took > test.took+5*time.Second) {
					t.Errorf("got %+v, %v after %v", result, err, took)
				}
				if err == nil && result.PR.Ref != ref {
					t.Error("the latest state is missing")
				}
				time.Sleep(time.Hour)
			})
		})
	}
}

func TestWatchIsStopped(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
		defer cancel()
		o := &office{}
		_, err := question.Watch(ctx, o, follow.Watcher{Source: o, Events: o, Now: time.Now}, follow.Wish{Ref: ref, Limit: time.Hour})
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v", err)
		}
	})
}
