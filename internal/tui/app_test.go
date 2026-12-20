package tui_test

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/zunh253/riposte/internal/alert"
	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/demo"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
	"github.com/zunh253/riposte/internal/tui"
	"github.com/zunh253/riposte/internal/weekly"
)

var update = flag.Bool("update", false, "write the pictures instead of comparing them")

// app runs the dashboard the way Bubble Tea does, in the fake time of a synctest bubble.
type app struct {
	*tui.Dashboard
	t        *testing.T
	world    *world
	messages chan tea.Msg
	quit     bool
	tapped   [2]int // the last place
	raw      string // what went straight to the terminal
}

// world is the made-up one, which can also fail and takes notes.
type world struct {
	*demo.World
	mu      sync.Mutex
	notes   []string
	offline error
	known   gather.State
	slow    time.Duration
	trouble error
	deaf    error
	// mute says that the terminal doesn't tell whether you look at it.
	mute     bool
	change   func(*gather.State)
	asks     func(*tui.Claude)
	announce chan tui.Change
	step     session.Step

	stale    bool // the numbers of the week are known, apart from the newest
	reported func(*weekly.Report)
	editor   []string
}

func (w *world) note(format string, args ...any) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.notes = append(w.notes, fmt.Sprintf(format, args...))
}

func (w *world) Known(context.Context) (gather.State, error) { return w.known, nil }

func (w *world) Refresh(ctx context.Context, before gather.State) (gather.State, error) {
	w.note("refresh")
	time.Sleep(w.slow)
	if w.offline != nil {
		return before, w.offline
	}
	state, err := w.World.Refresh(ctx, before)
	if w.change != nil {
		w.change(&state)
	}
	return state, err
}

func (w *world) Claude(ctx context.Context, before tui.Claude) (tui.Claude, error) {
	claude, _ := w.World.Claude(ctx, before)
	if w.asks != nil {
		w.asks(&claude)
	}
	return claude, w.trouble
}

func (w *world) Next(ctx context.Context) (tui.Change, error) {
	quiet, cancel := context.WithCancel(ctx)
	defer cancel()
	by := make(chan tui.Change, 1)
	go func() {
		if change, err := w.World.Next(quiet); err == nil {
			by <- change
		}
	}()
	select {
	case change := <-by:
		return change, nil
	case change := <-w.announce:
		return change, nil
	case <-ctx.Done():
		return tui.Change{}, ctx.Err()
	}
}

func (w *world) Start(ctx context.Context, pr pull.PR, role pull.Role, finish board.Finish) error {
	w.note("start %s %s %s", session.Skill(role), pr.Ref.Short(), finish)
	return w.World.Start(ctx, pr, role, finish)
}

func (w *world) Show(_ context.Context, s session.Session) (session.Step, error) {
	w.note("show %s", s.Ref.Short())
	return w.step, nil
}

func (w *world) Stop(ctx context.Context, s session.Session) error {
	w.note("stop %s", s.Ref.Short())
	return w.World.Stop(ctx, s)
}

func (w *world) Decide(ctx context.Context, h hold.Hold, decision hold.Decision, note string) error {
	w.note("decide %s %s %q", h.Ref.Short(), decision, note)
	return w.World.Decide(ctx, h, decision, note)
}

func (w *world) Answer(ctx context.Context, q question.Question, outcome question.Outcome, answer string) error {
	w.note("answer %s %s %q", q.Ref.Short(), outcome, answer)
	return w.World.Answer(ctx, q, outcome, answer)
}

func (w *world) Alert(_ context.Context, it alert.Alert, notify, sound bool) error {
	how := ""
	if notify {
		how += " shown"
	}
	if sound {
		how += " played"
	}
	w.note("%s%s: %s | %s", it.Kind, how, it.Title, it.Text)
	return w.deaf
}

func (w *world) Browse(_ context.Context, url string) error {
	w.note("browse %s", url)
	return nil
}

// did returns what was asked of the world since the last call, without the regular refreshing.
func (w *world) did() []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := slices.DeleteFunc(slices.Clone(w.notes), func(note string) bool { return note == "refresh" })
	w.notes = nil
	return out
}

func (w *world) refreshes() int {
	w.mu.Lock()
	defer w.mu.Unlock()
	n := 0
	for _, note := range w.notes {
		if note == "refresh" {
			n++
		}
	}
	w.notes = nil
	return n
}

// afternoon is when every test starts: Wednesday, 16 December 2026.
func afternoon() time.Time { return time.Date(2026, 12, 16, 15, 2, 0, 0, time.UTC) }

// open starts the dashboard in a window of this size, and runs a test with it.
func open(t *testing.T, width, height int, prepare func(*world, *tui.Options), test func(*app)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer func() {
			cancel()
			time.Sleep(3 * time.Second) // until everything that's still waiting has noticed
		}()
		time.Sleep(time.Until(afternoon()))
		w := &world{World: demo.New(time.Now), announce: make(chan tui.Change)}
		options := tui.Options{Settings: demo.Settings(time.UTC), Now: time.Now, Zone: time.UTC}
		if prepare != nil {
			prepare(w, &options)
		}
		a := &app{Dashboard: tui.New(ctx, w, options), t: t, world: w, messages: make(chan tea.Msg, 1000)}
		a.run(a.Init())
		if !w.mute {
			a.send(tea.ModeReportMsg{Mode: ansi.ModeFocusEvent, Value: ansi.ModeSet})
		}
		a.send(tea.WindowSizeMsg{Width: width, Height: height})
		a.pass(time.Second)
		test(a)
	})
}

func (a *app) send(msg tea.Msg) {
	_, cmd := a.Update(msg)
	a.run(cmd)
}

func (a *app) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	go func() {
		switch msg := cmd().(type) {
		case nil:
		case tea.BatchMsg:
			for _, each := range msg {
				a.run(each)
			}
		default:
			// A sequence has no name outside of Bubble Tea. Its commands wait for each other.
			if each := reflect.ValueOf(msg); each.Kind() == reflect.Slice && each.Type().Elem() == reflect.TypeFor[tea.Cmd]() {
				for i := range each.Len() {
					if next := each.Index(i).Interface().(tea.Cmd)(); next != nil {
						a.messages <- next
					}
				}
				return
			}
			a.messages <- msg
		}
	}()
}

// pass lets time go by, and handles everything that happens meanwhile.
func (a *app) pass(d time.Duration) {
	handle := func(msg tea.Msg) {
		switch msg := msg.(type) {
		case tea.QuitMsg:
			a.quit = true
		case tea.RawMsg:
			a.raw += fmt.Sprint(msg.Msg)
		}
		a.send(msg)
	}
	for over := time.After(d); ; {
		select {
		case msg := <-a.messages:
			handle(msg)
			continue
		case <-over:
		}
		for { // what happened at the very last moment
			synctest.Wait()
			select {
			case msg := <-a.messages:
				handle(msg)
			default:
				return
			}
		}
	}
}

// press types keys, such as "j", "enter" or "ctrl+u".
func (a *app) press(keys ...string) {
	a.t.Helper()
	for _, key := range keys {
		named := map[string]rune{"enter": tea.KeyEnter, "esc": tea.KeyEscape, "up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight, "tab": tea.KeyTab, "backspace": tea.KeyBackspace}
		msg := tea.KeyPressMsg{}
		switch code, ok := named[key]; {
		case ok:
			msg.Code = code
		case strings.HasPrefix(key, "ctrl+"):
			msg.Code, msg.Mod = rune(key[5]), tea.ModCtrl
		default:
			msg.Code, msg.Text = []rune(key)[0], key
		}
		a.send(msg)
		a.pass(time.Millisecond)
	}
}

func (a *app) write(text string) {
	a.t.Helper()
	for _, letter := range text {
		a.press(string(letter))
	}
}

// tap clicks in the middle of a text on the screen.
func (a *app) tap(text string) {
	a.t.Helper()
	for y, line := range a.lines() {
		if before, _, ok := strings.Cut(line, text); ok {
			a.click(ansi.StringWidth(before)+ansi.StringWidth(text)/2, y)
			return
		}
	}
	a.t.Fatalf("there's no %q to tap on:\n%s", text, a.text())
}

func (a *app) click(x, y int) {
	a.tapped = [2]int{x, y}
	a.send(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	a.pass(time.Millisecond)
}

func (a *app) text() string { return ansi.Strip(a.View().Content) }

func (a *app) lines() []string { return strings.Split(a.text(), "\n") }

func (a *app) shows(texts ...string) {
	a.t.Helper()
	for _, text := range texts {
		if !strings.Contains(a.text(), text) {
			a.t.Errorf("%q isn't there:\n%s", text, a.text())
		}
	}
}

func (a *app) hides(texts ...string) {
	a.t.Helper()
	for _, text := range texts {
		if strings.Contains(a.text(), text) {
			a.t.Errorf("%q shouldn't be there:\n%s", text, a.text())
		}
	}
}

func (a *app) did(want ...string) {
	a.t.Helper()
	if diff := cmp.Diff(want, a.world.did(), cmpopts.EquateEmpty()); diff != "" {
		a.t.Errorf("did something else (-want +got):\n%s", diff)
	}
}

// selected returns the pull request of the selected row.
func (a *app) selected() string {
	for _, line := range a.lines() {
		if strings.HasPrefix(line, "▌") {
			line, _, _ = strings.Cut(line, "│")
			if name := reference.FindString(line); name != "" {
				return name
			}
		}
	}
	return ""
}

var reference = regexp.MustCompile(`[\w-]+#\d+`)

// picture compares the screen with a file. With -update it writes the file, and the diff is reviewed like code.
func (a *app) picture(name string) {
	a.t.Helper()
	lines := a.lines()
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	got, path := strings.Join(lines, "\n")+"\n", filepath.Join("testdata", name+".txt")
	if *update {
		if err := os.WriteFile(path, []byte(got), 0o600); err != nil {
			a.t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		a.t.Fatal(err)
	}
	if diff := cmp.Diff(string(want), got); diff != "" {
		a.t.Errorf("%s looks different (-want +got):\n%s", name, diff)
	}
}

func silent(settings config.Config) config.Config {
	settings.Look.Emoji = false
	return settings
}
