package follow_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/zunh253/riposte/internal/follow"
	"github.com/zunh253/riposte/internal/pull"
)

var (
	ref     = pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}
	aiko    = pull.Person{Login: "aiko"}
	mina    = pull.Person{Login: "mina"}
	errDown = errors.New("502")
)

// world plays GitHub. What happens is planned by the time since the start.
type world struct {
	start  time.Time
	author pull.Person
	// comments, resolved and failed are when each of these happens.
	comments []time.Duration
	resolved time.Duration
	failed   time.Duration
	conflict time.Duration
	green    time.Duration
	merged   time.Duration
	down     [2]time.Duration
	refused  func(since time.Duration) error

	// events says that listening works, and announced are the moments of events.
	events    bool
	announced []time.Duration

	looks   int
	listens int
}

func (w *world) since() time.Duration { return time.Since(w.start) }

func (w *world) PullRequest(context.Context, pull.Ref) (pull.PR, error) {
	w.looks++
	now := w.since()
	if w.refused != nil {
		if err := w.refused(now); err != nil {
			return pull.PR{}, err
		}
	}
	if now >= w.down[0] && now < w.down[1] {
		return pull.PR{}, errDown
	}
	happened := func(at time.Duration) bool { return at > 0 && now >= at }
	pr := pull.PR{
		Ref: ref, State: pull.Open, Me: aiko, Author: w.author, Pusher: w.author, Head: "3f9c2ab0", Base: "main", PushedAt: w.start,
		Mergeable: pull.MergeableYes, Status: pull.StatusBlocked,
		Checks: []pull.Check{{Name: "Build", Required: true, Result: pull.Running}},
	}
	for i, at := range w.comments {
		if happened(at) {
			pr.Comments = append(pr.Comments, pull.Comment{ID: int64(i + 1), Author: mina})
		}
	}
	mine := pull.Thread{ID: "T1", Path: "a.ts", Comments: []pull.Comment{{ID: 100, Author: aiko}}, Resolved: happened(w.resolved), ResolvedBy: w.author}
	if w.author == mina {
		pr.Threads = []pull.Thread{mine}
	}
	if happened(w.failed) {
		pr.Checks[0].Result = pull.Failed
	}
	if happened(w.conflict) {
		pr.Mergeable = pull.Conflicting
	}
	if happened(w.green) {
		pr.Checks[0].Result = pull.Passed
	}
	if happened(w.merged) {
		pr.State, pr.MergedBy = pull.Merged, mina
	}
	return pr, nil
}

func (w *world) Listen(ctx context.Context, _ pull.Ref, limit time.Duration) error {
	w.listens++
	if !w.events {
		return errors.New("events aren't available")
	}
	for _, at := range w.announced {
		if wait := at - w.since(); wait > 0 && wait < limit {
			limit = wait
		}
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(limit):
		return nil
	}
}

func watch(ctx context.Context, w *world, role pull.Role, change ...func(*follow.Wish)) (follow.Result, time.Duration, error) {
	w.start = time.Now()
	if w.author == (pull.Person{}) {
		w.author = aiko
	}
	// What's there at the start was seen before.
	first, _ := w.PullRequest(ctx, ref)
	w.looks = 0
	wish := follow.Wish{Ref: ref, Role: role, Seen: pull.SeenFrom(first.Signals(role, time.Now(), true)), Limit: 12 * time.Hour}
	for _, c := range change {
		c(&wish)
	}
	result, err := follow.Watcher{Source: w, Events: w, Now: time.Now}.Watch(ctx, wish)
	return result, w.since(), err
}

func between(t *testing.T, got, low, high time.Duration) {
	t.Helper()
	if got < low || got > high {
		t.Errorf("woke up after %v, want between %v and %v", got, low, high)
	}
}

func TestABurstOfCommentsWakesOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{events: true, announced: []time.Duration{time.Hour}}
		for i := range 8 {
			w.comments = append(w.comments, time.Hour+time.Duration(i)*17*time.Second)
		}
		result, took, err := watch(t.Context(), w, pull.Author)
		if err != nil || len(result.PR.Comments) != 8 {
			t.Errorf("got %d comments, %v", len(result.PR.Comments), err)
		}
		between(t, took, time.Hour+179*time.Second, time.Hour+5*time.Minute)
	})
}

func TestAReviewerWaitsLongerForABurst(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{author: mina, events: true, comments: []time.Duration{time.Hour}, announced: []time.Duration{time.Hour}}
		_, took, err := watch(t.Context(), w, pull.Reviewer)
		if err != nil {
			t.Error(err)
		}
		between(t, took, time.Hour+150*time.Second, time.Hour+160*time.Second)
	})
}

func TestWhoeverLandsAnUpdateWaitsLikeAReviewer(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{author: mina, events: true, comments: []time.Duration{time.Hour}, announced: []time.Duration{time.Hour}}
		_, took, err := watch(t.Context(), w, pull.Lander)
		if err != nil {
			t.Error(err)
		}
		between(t, took, time.Hour+150*time.Second, time.Hour+160*time.Second)
	})
}

func TestAConflictInAnUpdateWakesAtOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{author: mina, events: true, conflict: 10 * time.Minute, announced: []time.Duration{10 * time.Minute}}
		_, took, err := watch(t.Context(), w, pull.Lander)
		if err != nil {
			t.Error(err)
		}
		between(t, took, 10*time.Minute, 10*time.Minute+5*time.Second)
	})
}

func TestAFailedCheckWakesAtOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{events: true, failed: 10 * time.Minute, announced: []time.Duration{10 * time.Minute}}
		_, took, err := watch(t.Context(), w, pull.Author)
		if err != nil {
			t.Error(err)
		}
		between(t, took, 10*time.Minute, 10*time.Minute+5*time.Second)
	})
}

func TestAChangeWithoutAnEventIsNoticed(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{author: mina, events: true, resolved: 61 * time.Minute}
		_, took, err := watch(t.Context(), w, pull.Reviewer)
		if err != nil {
			t.Error(err)
		}
		between(t, took, 61*time.Minute, 61*time.Minute+5*time.Minute+155*time.Second)
	})
}

func TestWithoutEventsItLooksEvery90Seconds(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{failed: time.Hour}
		_, took, err := watch(t.Context(), w, pull.Author)
		if err != nil {
			t.Error(err)
		}
		between(t, took, time.Hour, time.Hour+90*time.Second)
		if w.listens != 3 {
			t.Errorf("tried to listen %d times, want 3", w.listens)
		}
	})
}

func TestFinishedChecksWakeAReviewerOnlyWhenAsked(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{author: mina, events: true, green: 10 * time.Minute, announced: []time.Duration{10 * time.Minute}}
		_, took, err := watch(t.Context(), w, pull.Reviewer, func(wish *follow.Wish) { wish.Checks = true })
		if err != nil {
			t.Error(err)
		}
		between(t, took, 10*time.Minute, 10*time.Minute+5*time.Second)
	})
	synctest.Test(t, func(t *testing.T) {
		w := &world{author: mina, events: true, green: 10 * time.Minute, announced: []time.Duration{10 * time.Minute}}
		result, _, err := watch(t.Context(), w, pull.Reviewer)
		if err != nil || !result.Quiet {
			t.Errorf("got %v, %v", result.Quiet, err)
		}
	})
}

func TestAMergeEndsTheWait(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{merged: time.Nanosecond}
		_, _ = w.PullRequest(t.Context(), ref)
		w.start = time.Now().Add(-time.Hour)
		result, err := follow.Watcher{Source: w, Events: w, Now: time.Now}.Watch(t.Context(), follow.Wish{Ref: ref, Role: pull.Author, Limit: time.Hour})
		if err != nil || result.PR.State != pull.Merged || w.listens != 0 {
			t.Errorf("got %v after listening %d times, %v", result.PR.State, w.listens, err)
		}
	})
}

func TestAQuietNightEnds(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		// Checks that never finish are news after 90 minutes, so here they're done.
		w := &world{events: true, green: time.Nanosecond}
		w.start = time.Now()
		time.Sleep(time.Second)
		result, took, err := watch(t.Context(), w, pull.Author, func(wish *follow.Wish) {
			wish.Seen["blocked:3f9c2ab"] = true
			wish.Seen["ci-stuck:3f9c2ab"] = true
		})
		if err != nil || !result.Quiet {
			t.Errorf("got %v, %v", result.Quiet, err)
		}
		between(t, took, 12*time.Hour, 12*time.Hour+6*time.Minute)
		if w.looks > 160 {
			t.Errorf("looked %d times in 12 hours", w.looks)
		}
	})
}

func TestAShortOutageDoesNotMatter(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{events: true, failed: time.Hour, down: [2]time.Duration{20 * time.Minute, 30 * time.Minute}}
		_, took, err := watch(t.Context(), w, pull.Author)
		if err != nil {
			t.Error(err)
		}
		between(t, took, time.Hour, time.Hour+6*time.Minute)
	})
}

func TestALongOutageEndsTheWait(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		w := &world{events: true, down: [2]time.Duration{time.Hour, 100 * time.Hour}}
		_, took, err := watch(t.Context(), w, pull.Author)
		if err == nil || !strings.HasPrefix(err.Error(), "WATCH FAILED: GitHub has not answered for 30 minutes") || !errors.Is(err, errDown) {
			t.Errorf("got %v", err)
		}
		between(t, took, 90*time.Minute, 97*time.Minute)
	})
}

func TestARefusedLoginCountsTheSecondTime(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		once := false
		w := &world{events: true, failed: time.Hour, refused: func(since time.Duration) error {
			if since > 10*time.Minute && !once {
				once = true
				return pull.ErrSignedOut
			}
			return nil
		}}
		if _, _, err := watch(t.Context(), w, pull.Author); err != nil {
			t.Errorf("one refusal is a hiccup: %v", err)
		}
	})
	synctest.Test(t, func(t *testing.T) {
		w := &world{events: true, refused: func(since time.Duration) error {
			if since > 10*time.Minute {
				return pull.ErrSignedOut
			}
			return nil
		}}
		_, took, err := watch(t.Context(), w, pull.Author)
		if !errors.Is(err, pull.ErrSignedOut) {
			t.Errorf("got %v", err)
		}
		between(t, took, 10*time.Minute, 17*time.Minute)
	})
}

func TestStoppingEndsEveryWait(t *testing.T) {
	t.Parallel()
	for name, w := range map[string]*world{
		"while listening": {events: true},
		"in the fallback": {},
		"while settling":  {events: true, comments: []time.Duration{time.Minute}, announced: []time.Duration{time.Minute}},
		"in an outage":    {events: true, down: [2]time.Duration{time.Second, time.Hour}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				time.AfterFunc(80*time.Second, cancel)
				_, took, err := watch(ctx, w, pull.Author)
				if !errors.Is(err, context.Canceled) {
					t.Errorf("got %v", err)
				}
				between(t, took, 80*time.Second, 80*time.Second)
			})
		})
	}
}
