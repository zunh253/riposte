package session_test

import (
	"context"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/skills"
)

var (
	noon  = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	aiko  = pull.Person{Login: "aiko"}
	jonas = pull.Person{Login: "jonas"}
	ref   = pull.Ref{Owner: "acme", Repo: "web-app", Number: 95}
)

const id = "5f0c1b1e-1c57-4a6b-9d0b-0d3f6f0b8a11"

// memory keeps links like the store does, without a file.
type memory struct {
	links []session.Link
	holds []hold.Hold
	err   error
}

func (m *memory) Sessions(context.Context) ([]session.Link, error) {
	return slices.Clone(m.links), m.err
}

func (m *memory) OpenHolds(context.Context, time.Time) ([]hold.Hold, error) { return m.holds, nil }

func (m *memory) ClaimSession(_ context.Context, link session.Link) (int64, bool, error) {
	if slices.ContainsFunc(m.links, func(l session.Link) bool { return l.Ref.Same(link.Ref) }) {
		return 0, false, nil
	}
	link.ID = int64(len(m.links) + 1)
	m.links = append(m.links, link)
	return link.ID, true, nil
}

func (m *memory) UpdateSession(_ context.Context, link session.Link) error {
	m.links[slices.IndexFunc(m.links, func(l session.Link) bool { return l.ID == link.ID })] = link
	return nil
}

func (m *memory) NoteSession(ctx context.Context, link session.Link) error {
	return m.UpdateSession(ctx, link)
}

func (m *memory) EndSession(_ context.Context, id int64, _ time.Time) error {
	m.links = slices.DeleteFunc(m.links, func(l session.Link) bool { return l.ID == id })
	return nil
}

// host notes what it's asked to do.
type host struct {
	opened []session.Wish
	shown  int
	closed int
	err    error
}

func (h *host) Open(_ context.Context, wish session.Wish) (session.Opened, error) {
	h.opened = append(h.opened, wish)
	return session.Opened{ID: wish.ID, Tab: "block:1"}, h.err
}

func (h *host) Show(context.Context, session.Session) (session.Step, error) {
	h.shown++
	return session.Step{}, h.err
}

func (h *host) Close(context.Context, session.Session) error {
	h.closed++
	return h.err
}

type room struct {
	memory           memory
	running          []session.Live
	tabs, background host
	desk             session.Desk
}

func newRoom() *room {
	r := &room{}
	r.desk = session.Desk{
		Memory: &r.memory, Tabs: &r.tabs, Background: &r.background, InRex: true,
		Running: func(context.Context) ([]session.Live, error) { return r.running, nil },
		Config: config.Config{Repos: []config.Repo{{
			Name: pull.Repository{Owner: "Acme", Name: "web-app"}, Folder: "/code/web-app", RexSession: "web",
		}}},
		Now: func() time.Time { return noon }, NewID: func() string { return id },
		Skill: func(name string) (string, error) {
			text, err := fs.ReadFile(skills.Content, name+"/SKILL.md")
			return string(text), err
		},
	}
	return r
}

func pr() pull.PR { return pull.PR{Ref: ref, State: pull.Open, Me: aiko, Author: jonas} }

// update is a package update by Renovate.
func update() pull.PR {
	p := pr()
	p.Author = pull.Person{Login: "renovate", Bot: true}
	return p
}

func TestWhatASessionIsDoing(t *testing.T) {
	t.Parallel()
	ago := func(d time.Duration) time.Time { return noon.Add(-d) }
	live := func(status session.Status) []session.Live { return []session.Live{{ID: id, Status: status}} }
	waiting := func(what string) []session.Live {
		return []session.Live{{ID: id, Status: session.Waiting, WaitingFor: what}}
	}
	ready := []hold.Hold{{Ref: ref, Kind: hold.Approve}}

	for name, test := range map[string]struct {
		claude           string
		started, touched time.Time
		running          []session.Live
		holds            []hold.Hold
		want             board.Doing
		asks             string
	}{
		"just opened":             {id, ago(5 * time.Second), time.Time{}, nil, nil, board.Starting, ""},
		"up, nothing done yet":    {id, ago(5 * time.Second), time.Time{}, live(session.Idle), nil, board.Starting, ""},
		"never came up":           {id, ago(2 * time.Minute), time.Time{}, nil, nil, board.Ended, ""},
		"did nothing":             {id, ago(2 * time.Minute), time.Time{}, live(session.Idle), nil, board.Halted, ""},
		"known by its start only": {id[:8], ago(time.Minute), time.Time{}, live(session.Busy), nil, board.Working, ""},
		"working":                 {id, ago(time.Hour), ago(time.Minute), live(session.Busy), nil, board.Working, ""},
		"watching":                {id, ago(time.Hour), ago(30 * time.Second), live(session.Idle), nil, board.Watching, ""},
		"stopped halfway":         {id, ago(time.Hour), ago(2 * time.Minute), live(session.Idle), nil, board.Halted, ""},
		"permission":              {id, ago(time.Hour), ago(time.Minute), waiting("permission prompt"), nil, board.Asking, "Claude asks for permission"},
		"question":                {id, ago(time.Hour), ago(time.Minute), waiting("input needed"), nil, board.Asking, "Claude has a question"},
		"something new":           {id, ago(time.Hour), ago(time.Minute), waiting("a nap"), nil, board.Asking, "Claude is waiting for you"},
		"ready":                   {id, ago(time.Hour), ago(time.Second), live(session.Idle), ready, board.Holding, ""},
		"somebody else's hold":    {id, ago(time.Hour), ago(time.Second), live(session.Idle), []hold.Hold{{Ref: ref, Kind: hold.Merge}}, board.Watching, ""},
		"closed":                  {id, ago(time.Hour), ago(time.Second), nil, nil, board.Ended, ""},
		"closed while ready":      {id, ago(time.Hour), ago(time.Second), nil, ready, board.Ended, ""},
		"ended in the background": {id, ago(time.Hour), ago(time.Second), live(session.Over), nil, board.Ended, ""},
		"another conversation":    {id, ago(time.Hour), ago(time.Second), []session.Live{{ID: "another", Status: session.Busy}}, nil, board.Ended, ""},
	} {
		r := newRoom()
		r.running, r.memory.holds = test.running, test.holds
		r.memory.links = []session.Link{{ID: 1, Ref: ref, Role: pull.Reviewer, Claude: test.claude, Started: test.started, Touched: test.touched}}
		all, err := r.desk.All(t.Context())
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		got, asks := board.Ended, ""
		if len(all) == 1 {
			got, asks = all[0].Doing, all[0].Asks()
		}
		if got != test.want || asks != test.asks {
			t.Errorf("%s: got %s %q, want %s %q", name, got, asks, test.want, test.asks)
		}
		if tidy := len(r.memory.links) == 0; tidy != (test.want == board.Ended) {
			t.Errorf("%s: only ended sessions should be forgotten", name)
		}
	}
}

func TestRemembersSinceWhen(t *testing.T) {
	t.Parallel()
	r := newRoom()
	r.memory.links = []session.Link{{ID: 1, Ref: ref, Role: pull.Reviewer, Claude: id, Started: noon.Add(-time.Hour), Touched: noon}}
	since := func(at time.Duration, status session.Status) time.Time {
		t.Helper()
		r.desk.Now = func() time.Time { return noon.Add(at) }
		r.memory.links[0].Touched = noon.Add(at)
		r.running = []session.Live{{ID: id, Status: status}}
		all, err := r.desk.All(t.Context())
		if err != nil || len(all) != 1 {
			t.Fatalf("got %v, %v", all, err)
		}
		return all[0].Since
	}
	for _, step := range []struct {
		at     time.Duration
		status session.Status
		want   time.Duration
	}{{0, session.Busy, 0}, {time.Minute, session.Busy, 0}, {2 * time.Minute, session.Idle, 2 * time.Minute}, {3 * time.Minute, session.Idle, 2 * time.Minute}} {
		if got := since(step.at, step.status); !got.Equal(noon.Add(step.want)) {
			t.Errorf("after %s: since %s", step.at, got)
		}
	}
}

func TestStart(t *testing.T) {
	t.Parallel()
	mine := pr()
	mine.Author = aiko
	for name, test := range map[string]struct {
		pr     pull.PR
		role   pull.Role
		finish board.Finish
		prompt string
	}{
		"a teammate's, by default": {pr(), pull.Reviewer, "", "/attack https://github.com/acme/web-app/pull/95 hold"},
		"a teammate's, auto":       {pr(), pull.Reviewer, board.Auto, "/attack https://github.com/acme/web-app/pull/95"},
		"mine, hold":               {mine, pull.Author, board.Hold, "/defend https://github.com/acme/web-app/pull/95 hold"},
		"an update, by default":    {update(), pull.Lander, "", "/fleche https://github.com/acme/web-app/pull/95 hold"},
		"an update, attacked":      {update(), pull.Reviewer, board.Auto, "/attack https://github.com/acme/web-app/pull/95"},
	} {
		r := newRoom()
		got, err := r.desk.Start(t.Context(), test.pr, test.role, test.finish)
		if err != nil || got.Doing != board.Starting || got.Tab != "block:1" {
			t.Errorf("%s: got %+v, %v", name, got, err)
		}
		want := []session.Wish{{Place: "web", Title: "#95 web-app", Folder: "/code/web-app", ID: id, Prompt: test.prompt}}
		if diff := cmp.Diff(want, r.tabs.opened); diff != "" {
			t.Errorf("%s: %s", name, diff)
		}

		// A second press doesn't open a second tab.
		if _, err := r.desk.Start(t.Context(), test.pr, test.role, test.finish); !errors.Is(err, session.ErrRunning) || len(r.tabs.opened) != 1 {
			t.Errorf("%s: pressed twice, got %v and %d tabs", name, err, len(r.tabs.opened))
		}
		// Nor does another skill on the same pull request.
		if _, err := r.desk.Start(t.Context(), test.pr, test.pr.MyRole(), board.Auto); !errors.Is(err, session.ErrRunning) {
			t.Errorf("%s: another skill, got %v", name, err)
		}
	}
}

func TestStartElsewhereThanRex(t *testing.T) {
	t.Parallel()
	r := newRoom()
	r.desk.InRex = false
	if _, err := r.desk.Start(t.Context(), pr(), pull.Reviewer, board.Hold); err != nil || len(r.background.opened) != 1 || len(r.tabs.opened) != 0 {
		t.Errorf("got %v, %d in the background and %d tabs", err, len(r.background.opened), len(r.tabs.opened))
	}
}

func TestStartNothing(t *testing.T) {
	t.Parallel()
	closed, unknown := pr(), pr()
	closed.State = pull.Merged
	unknown.Ref.Repo = "api"
	for name, pr := range map[string]pull.PR{"merged": closed, "no folder": unknown} {
		r := newRoom()
		if _, err := r.desk.Start(t.Context(), pr, pull.Reviewer, board.Hold); err == nil || len(r.tabs.opened) != 0 || len(r.memory.links) != 0 {
			t.Errorf("%s: got %v, %d tabs, %d links", name, err, len(r.tabs.opened), len(r.memory.links))
		}
	}

	mine := pr()
	mine.Author = aiko
	for name, test := range map[string]struct {
		pr   pull.PR
		role pull.Role
		want string
	}{
		"flèche on a teammate's":  {pr(), pull.Lander, "/fleche is only for package updates by bots, and acme/web-app#95 is by jonas"},
		"defence of a teammate's": {pr(), pull.Author, "/defend is only for your own pull requests"},
		"defence of an update":    {update(), pull.Author, "/defend is only for your own pull requests"},
		"attack on your own":      {mine, pull.Reviewer, "/attack is only for someone else's pull request, and acme/web-app#95 is your own pull request"},
	} {
		r := newRoom()
		if _, err := r.desk.Start(t.Context(), test.pr, test.role, board.Hold); err == nil || !strings.Contains(err.Error(), test.want) ||
			len(r.tabs.opened) != 0 || len(r.memory.links) != 0 {
			t.Errorf("%s: got %v, %d tabs, %d links", name, err, len(r.tabs.opened), len(r.memory.links))
		}
	}

	r := newRoom()
	r.tabs.err = errors.New("Rex says no")
	if _, err := r.desk.Start(t.Context(), pr(), pull.Reviewer, board.Hold); !errors.Is(err, r.tabs.err) || len(r.memory.links) != 0 {
		t.Errorf("a failed start should leave nothing behind, got %v and %v", err, r.memory.links)
	}
}

func TestStartOnlyWithAFittingSkill(t *testing.T) {
	t.Parallel()
	const foreign = "Wait for reviews, then merge."
	mine := pr()
	mine.Author = aiko
	for name, test := range map[string]struct {
		pr     pull.PR
		finish board.Finish
		text   string
		err    error
		want   string // nothing means that it starts
	}{
		"missing":                      {mine, board.Hold, "", nil, "/defend isn't installed"},
		"flèche missing":               {update(), board.Hold, "", nil, "/fleche isn't installed"},
		"flèche can't hold":            {update(), board.Hold, foreign, nil, "the installed /fleche can't wait for your go-ahead"},
		"missing, with auto":           {pr(), board.Auto, "", nil, "/attack isn't installed"},
		"can't hold":                   {mine, board.Hold, foreign, nil, "the installed /defend can't wait for your go-ahead: run `riposte skills install`"},
		"can't hold, and nobody chose": {pr(), "", foreign, nil, "the installed /attack can't wait"},
		"doesn't have to hold":         {mine, board.Auto, foreign, nil, ""},
		"edited, but it holds":         {mine, board.Hold, foreign + " Run `riposte hold`.", nil, ""},
		"unreadable":                   {mine, board.Hold, "", errors.New("no access"), "no access"},
	} {
		r := newRoom()
		r.desk.Skill = func(string) (string, error) { return test.text, test.err }
		_, err := r.desk.Start(t.Context(), test.pr, pull.UpdateBots(nil).Roles(test.pr)[0], test.finish)
		if test.want == "" {
			if err != nil || len(r.tabs.opened) != 1 {
				t.Errorf("%s: got %v and %d tabs", name, err, len(r.tabs.opened))
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), test.want) || len(r.tabs.opened) != 0 || len(r.memory.links) != 0 {
			t.Errorf("%s: got %v, %d tabs, %d links", name, err, len(r.tabs.opened), len(r.memory.links))
		}
	}
}

func TestShowAndStop(t *testing.T) {
	t.Parallel()
	link := session.Link{ID: 1, Ref: ref, Role: pull.Reviewer, Claude: id}
	tab := link
	tab.Tab = "block:1"
	for name, test := range map[string]struct {
		session          session.Session
		tabs, background int
		err              error
	}{
		"tab":                           {session.Session{Link: tab, Live: &session.Live{ID: id}}, 1, 0, nil},
		"tab that's still starting":     {session.Session{Link: tab}, 1, 0, nil},
		"background":                    {session.Session{Link: link, Live: &session.Live{ID: id, Short: id[:8]}}, 0, 1, nil},
		"background, started in a tab":  {session.Session{Link: tab, Live: &session.Live{ID: id, Short: id[:8]}}, 0, 1, nil},
		"a window of another terminal":  {session.Session{Link: link, Live: &session.Live{ID: id}}, 0, 0, session.ErrElsewhere},
		"another terminal, not yet up ": {session.Session{Link: link}, 0, 0, session.ErrElsewhere},
	} {
		r := newRoom()
		r.memory.links = []session.Link{link}
		if _, err := r.desk.Show(t.Context(), test.session); !errors.Is(err, test.err) || r.tabs.shown != test.tabs || r.background.shown != test.background {
			t.Errorf("%s: show: %v, %d, %d", name, err, r.tabs.shown, r.background.shown)
		}
		if err := r.desk.Stop(t.Context(), test.session); !errors.Is(err, test.err) || r.tabs.closed != test.tabs || r.background.closed != test.background {
			t.Errorf("%s: stop: %v, %d, %d", name, err, r.tabs.closed, r.background.closed)
		}
		if gone := len(r.memory.links) == 0; gone != (test.err == nil) {
			t.Errorf("%s: the link is gone: %v", name, gone)
		}
	}
}

func TestFind(t *testing.T) {
	t.Parallel()
	r := newRoom()
	r.memory.links = []session.Link{{ID: 1, Ref: ref, Claude: id}}
	r.running = []session.Live{{ID: id, Status: session.Busy}}
	if s, found, err := r.desk.Find(t.Context(), pull.Ref{Owner: "ACME", Repo: "Web-App", Number: 95}); !found || err != nil || s.ID != 1 {
		t.Errorf("got %v, %v, %v", s, found, err)
	}
	if _, found, err := r.desk.Find(t.Context(), pull.Ref{Owner: "acme", Repo: "web-app", Number: 96}); found || err != nil {
		t.Errorf("found a session for another pull request, or %v", err)
	}
	r.memory.err = errors.New("no database")
	if _, _, err := r.desk.Find(t.Context(), ref); !errors.Is(err, r.memory.err) {
		t.Errorf("got %v", err)
	}
}

// linker counts the signs of life.
type linker struct {
	mu      sync.Mutex
	touched []time.Duration
	err     error
	start   time.Time
}

func (l *linker) fail(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.err = err
}

func (l *linker) LinkSession(_ context.Context, link session.Link) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.touched = append(l.touched, link.Touched.Sub(l.start))
	return l.err
}

func TestStay(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		now := time.Now
		memory := &linker{start: now()}
		stop, err := session.Stay(t.Context(), memory, session.Link{Ref: ref}, now)
		if err != nil {
			t.Fatal(err)
		}
		memory.fail(errors.New("busy")) // doesn't end the waiting
		time.Sleep(2*session.TouchPause + time.Second)
		stop()
		time.Sleep(time.Hour)
		if diff := cmp.Diff([]time.Duration{0, session.TouchPause, 2 * session.TouchPause}, memory.touched); diff != "" {
			t.Error(diff)
		}
		if _, err := session.Stay(t.Context(), memory, session.Link{Ref: ref}, now); err == nil {
			t.Error("the first link has to work")
		}
	})
}
