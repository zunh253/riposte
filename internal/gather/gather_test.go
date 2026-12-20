package gather_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
)

var noon = time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)

func ref(number int) pull.Ref { return pull.Ref{Owner: "acme", Repo: "web-app", Number: number} }

func open(number int) pull.PR {
	return pull.PR{
		Ref: ref(number), State: pull.Open, Head: "3f9c2ab", Mergeable: pull.MergeableYes, Status: pull.StatusClean,
		Comments: []pull.Comment{{Body: "Something private"}}, Reviews: []pull.Review{{Body: " \n"}, {Body: "Fine"}},
		Threads: []pull.Thread{{ID: "t", Comments: []pull.Comment{{Body: "Also private"}}}},
	}
}

// site plays GitHub and the memory.
type site struct {
	sync.Mutex
	now    time.Time
	marks  map[int]string
	prs    map[int]pull.PR
	wrong  map[int]error
	err    error
	since  time.Time
	asked  []int
	saved  gather.State
	saving error
}

func newSite(numbers ...int) *site {
	s := &site{now: noon, marks: map[int]string{}, prs: map[int]pull.PR{}, wrong: map[int]error{}}
	for _, n := range numbers {
		s.marks[n], s.prs[n] = "1", open(n)
	}
	return s
}

func (s *site) Overview(_ context.Context, _ []string, since time.Time) (pull.Overview, error) {
	s.since = since
	out := pull.Overview{Budget: pull.Budget{Left: 4000, Until: noon.Add(time.Hour)}}
	for _, n := range slices.Sorted(maps.Keys(s.marks)) {
		out.Glances = append(out.Glances, pull.Glance{Ref: ref(n), Mark: s.marks[n], Requested: n%2 == 0})
	}
	return out, s.err
}

func (s *site) PullRequestNow(_ context.Context, r pull.Ref) (pull.PR, error) {
	s.Lock()
	defer s.Unlock()
	s.asked = append(s.asked, r.Number)
	return s.prs[r.Number], s.wrong[r.Number]
}

func (s *site) KnownList(context.Context) (gather.State, error) { return s.saved, nil }

func (s *site) SaveList(_ context.Context, state gather.State) error {
	s.saved = state
	return s.saving
}

// refresh also returns which details were read.
func (s *site) refresh(t *testing.T, before gather.State) (state gather.State, read []int, err error) {
	t.Helper()
	s.asked = nil
	g := gather.Gatherer{Source: s, Memory: s, Owners: []string{"acme"}, Zone: time.FixedZone("EET", 2*60*60), Now: func() time.Time { return s.now }}
	state, err = g.Refresh(t.Context(), before)
	slices.Sort(s.asked)
	return state, s.asked, err
}

func numbers(state gather.State) []int {
	var out []int
	for _, item := range state.Items() {
		out = append(out, item.PR.Ref.Number)
	}
	return out
}

func TestRefreshReadsOnlyWhatChanged(t *testing.T) {
	t.Parallel()
	s := newSite(1, 2, 3)
	state, read, err := s.refresh(t, gather.State{})
	if err != nil || !slices.Equal(read, []int{1, 2, 3}) || !slices.Equal(numbers(state), []int{1, 2, 3}) {
		t.Fatalf("first: read %v, got %v, %v", read, numbers(state), err)
	}
	if !state.At.Equal(noon) || state.Budget.Left != 4000 {
		t.Errorf("got %s and %+v", state.At, state.Budget)
	}
	if want := time.Date(2026, 12, 15, 22, 0, 0, 0, time.UTC); !s.since.Equal(want) {
		t.Errorf("today begins at midnight here, not at %s", s.since)
	}
	if !state.Snapshots[1].Requested || state.Snapshots[0].Requested {
		t.Error("only the second asks for a review")
	}

	s.now = noon.Add(time.Minute)
	s.marks[2] = "2"
	delete(s.marks, 3)
	s.marks[4], s.prs[4] = "1", open(4)
	state, read, err = s.refresh(t, state)
	if err != nil || !slices.Equal(read, []int{2, 4}) || !slices.Equal(numbers(state), []int{1, 2, 4}) {
		t.Errorf("second: read %v, got %v, %v", read, numbers(state), err)
	}
	if !slices.Equal(numbers(s.saved), []int{1, 2, 4}) {
		t.Errorf("saved %v", numbers(s.saved))
	}
}

func TestRefreshForgetsTexts(t *testing.T) {
	t.Parallel()
	s := newSite(1)
	state, _, err := s.refresh(t, gather.State{})
	if err != nil {
		t.Fatal(err)
	}
	pr := state.Items()[0].PR
	texts := []string{pr.Comments[0].Body, pr.Threads[0].Comments[0].Body, pr.Reviews[0].Body, pr.Reviews[1].Body}
	if !slices.Equal(texts, []string{"…", "…", "", "…"}) {
		t.Errorf("got %q", texts)
	}
	if s.prs[1].Comments[0].Body != "Something private" {
		t.Error("the original changed")
	}
}

func TestRefreshRereadsAFewOldOnes(t *testing.T) {
	t.Parallel()
	s := newSite(1, 2, 3, 4, 5, 6, 7)
	merged := open(7)
	merged.State = pull.Merged
	s.prs[7] = merged
	state, _, err := s.refresh(t, gather.State{})
	if err != nil {
		t.Fatal(err)
	}
	s.now = noon.Add(4 * time.Minute)
	if _, read, _ := s.refresh(t, state); len(read) != 0 {
		t.Errorf("too early for %v", read)
	}
	s.now = noon.Add(5 * time.Minute)
	state, first, _ := s.refresh(t, state)
	s.now = noon.Add(6 * time.Minute)
	_, second, _ := s.refresh(t, state)
	if len(first) != 4 || len(second) != 2 || slices.Contains(append(first, second...), 7) {
		t.Errorf("got %v and then %v", first, second)
	}
}

func TestRefreshWhenSomethingIsWrong(t *testing.T) {
	t.Parallel()
	s := newSite(1, 2, 3)
	before, _, err := s.refresh(t, gather.State{})
	if err != nil {
		t.Fatal(err)
	}
	s.now = noon.Add(time.Minute)

	s.err = errors.New("offline")
	if state, _, err := s.refresh(t, before); err == nil || len(state.Snapshots) != 3 || !state.At.Equal(noon) {
		t.Errorf("offline: got %d at %s, %v", len(state.Snapshots), state.At, err)
	}

	// One is gone, one can't be read right now and one is new.
	s.err, s.marks = nil, map[int]string{1: "2", 2: "2", 3: "2"}
	s.wrong[1], s.wrong[2] = fmt.Errorf("read: %w", pull.ErrNotFound), errors.New("bad gateway")
	state, _, err := s.refresh(t, before)
	if err == nil || !slices.Equal(numbers(state), []int{2, 3}) || !state.At.Equal(noon) {
		t.Errorf("got %v at %s, %v", numbers(state), state.At, err)
	}
	s.wrong = map[int]error{}
	state, read, err := s.refresh(t, state)
	if err != nil || !slices.Equal(read, []int{1, 2}) || !state.At.Equal(s.now) {
		t.Errorf("afterwards: read %v at %s, %v", read, state.At, err)
	}

	s.saving = errors.New("disk full")
	if state, _, err := s.refresh(t, state); !errors.Is(err, s.saving) || len(state.Snapshots) != 3 {
		t.Errorf("not saved: got %d, %v", len(state.Snapshots), err)
	}
}

func TestRefreshWhileGitHubWorksOutMergeability(t *testing.T) {
	t.Parallel()
	s := newSite(1)
	before, _, err := s.refresh(t, gather.State{})
	if err != nil {
		t.Fatal(err)
	}
	unknown := open(1)
	unknown.Mergeable, unknown.Status = pull.MergeableUnknown, pull.StatusUnknown
	s.prs[1], s.marks[1] = unknown, "2"
	state, _, err := s.refresh(t, before)
	if pr := state.Items()[0].PR; err != nil || pr.Mergeable != pull.MergeableYes || pr.Status != pull.StatusClean {
		t.Errorf("same commit: got %s %s, %v", pr.Mergeable, pr.Status, err)
	}
	if _, read, _ := s.refresh(t, state); len(read) != 1 {
		t.Error("it should look again right away")
	}
	unknown.Head = "77777"
	s.prs[1] = unknown
	if state, _, _ := s.refresh(t, before); state.Items()[0].PR.Mergeable != pull.MergeableUnknown {
		t.Error("the old answer says nothing about a new commit")
	}
}

func TestRefreshNotesSinceWhenThereIsAConflict(t *testing.T) {
	t.Parallel()
	conflict := open(1)
	conflict.Mergeable = pull.Conflicting
	s := newSite(1)
	before, _, err := s.refresh(t, gather.State{})
	if err != nil {
		t.Fatal(err)
	}
	s.prs[1], s.marks[1], s.now = conflict, "2", noon.Add(time.Minute)
	state, _, _ := s.refresh(t, before)
	s.marks[1], s.now = "3", noon.Add(2*time.Minute)
	state, _, _ = s.refresh(t, state)
	if got := state.Items()[0].Conflict; !got.Equal(noon.Add(time.Minute)) {
		t.Errorf("got %s", got)
	}
	if state, _, _ := s.refresh(t, gather.State{}); !state.Items()[0].Conflict.IsZero() {
		t.Error("nobody knows how long this one is there")
	}
	s.prs[1], s.marks[1] = open(1), "4"
	if state, _, _ := s.refresh(t, state); !state.Items()[0].Conflict.IsZero() {
		t.Error("the conflict is resolved")
	}
}

func TestPace(t *testing.T) {
	t.Parallel()
	until := noon.Add(20 * time.Minute)
	for name, test := range map[string]struct {
		budget  pull.Budget
		focused bool
		pause   time.Duration
		saving  bool
	}{
		"while you look":       {pull.Budget{Left: 4000, Until: until}, true, time.Minute, false},
		"in the background":    {pull.Budget{Left: 4000, Until: until}, false, 5 * time.Minute, false},
		"not known yet":        {pull.Budget{}, true, time.Minute, false},
		"not much left":        {pull.Budget{Left: 499, Until: until}, true, 10 * time.Minute, true},
		"nothing left":         {pull.Budget{Left: 3, Until: until}, true, 20 * time.Minute, true},
		"a new hour has begun": {pull.Budget{Left: 3, Until: noon}, true, time.Minute, false},
	} {
		if pause, saving := gather.Pace(test.budget, test.focused, noon); pause != test.pause || saving != test.saving {
			t.Errorf("%s: got %s, %v", name, pause, saving)
		}
	}
}

func TestWork(t *testing.T) {
	t.Parallel()
	link := func(number int, doing board.Doing) session.Session {
		return session.Session{Ref: ref(number), Doing: doing, Since: noon, Live: &session.Live{WaitingFor: "permission prompt"}}
	}
	work := gather.Work(
		[]session.Session{link(1, board.Working), link(2, board.Asking), link(3, board.Holding)},
		[]hold.Hold{{Ref: ref(3), Kind: hold.ApproveToMerge, Started: noon.Add(time.Minute)}, {Ref: ref(4), Kind: hold.Approve, Started: noon}},
		[]question.Question{{Ref: ref(1), Text: "First?", Asked: noon}, {Ref: ref(1), Text: "Second?", Asked: noon}, {Ref: ref(5), Text: "Alone?", Asked: noon}},
	)
	for number, want := range map[int]board.Work{
		1: {Doing: board.Working, Since: noon, Questions: []board.Question{{Text: "First?", Asked: noon}, {Text: "Second?", Asked: noon}}},
		2: {Doing: board.Asking, Since: noon, Needs: "Claude asks for permission"},
		3: {Doing: board.Holding, Since: noon.Add(time.Minute), Prepared: "approve and merge"},
		4: {Doing: board.Holding, Since: noon, Prepared: "approve"},
		5: {Questions: []board.Question{{Text: "Alone?", Asked: noon}}},
		6: {},
	} {
		got := work[ref(number).Key()]
		if got.Doing != want.Doing || !got.Since.Equal(want.Since) || got.Needs != want.Needs || got.Prepared != want.Prepared ||
			!slices.Equal(got.Questions, want.Questions) {
			t.Errorf("%d: got %+v", number, got)
		}
	}
}
