package tui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/zunh253/riposte/internal/board"
	"github.com/zunh253/riposte/internal/config"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/hold"
	"github.com/zunh253/riposte/internal/pull"
	"github.com/zunh253/riposte/internal/question"
	"github.com/zunh253/riposte/internal/session"
)

const (
	beat = time.Second
	// askClaude is how often Claude Code is asked about its sessions.
	askClaude, askClaudeUnseen = 3 * time.Second, 5 * time.Second
	// noticeTime is how long a message stays.
	noticeTime = 6 * time.Second
	// highlight is how long a pull request stands out after it moved to another group.
	highlight = 1500 * time.Millisecond
	// unfresh is from when on a list that's being refreshed counts as an old one.
	unfresh = 5 * time.Minute
	// stillMoving is how long after a change of the order a click is for what was there before.
	stillMoving = 500 * time.Millisecond
)

// Options are what the dashboard needs besides the backend.
type Options struct {
	Settings config.Config
	Now      func() time.Time
	Zone     *time.Location
	// In and Out are the terminal.
	In  io.Reader
	Out io.Writer
	// Resume is the command that brings the dashboard back after a restart of the terminal.
	Resume []string
}

// Dashboard is the screen with everything on it.
type Dashboard struct {
	ctx      context.Context //nolint:containedctx // Bubble Tea calls the methods, and it knows nothing of contexts
	backend  Backend
	options  Options
	settings config.Config
	bindings []binding
	look     look
	dark     bool
	focused  bool

	width, height int

	state       gather.State
	claude      Claude
	list        board.List // all teams
	started     bool       // the last known list is there
	refreshing  bool
	asking      bool
	nextRefresh time.Time
	nextClaude  time.Time
	offline     error
	offlineAt   time.Time
	saving      bool
	trouble     string // why Claude Code can't be asked
	past        map[string][]pull.Line

	team     string
	query    field
	finding  bool
	selected string
	// touched says that you selected something yourself. Until then, it's the most important one.
	touched bool
	// open shows the details on a screen of their own, where there's no room for both.
	open    bool
	rows    scroll
	details scroll
	dialog  *dialog
	notice  string
	until   time.Time
	// quitting says that you closed it, so it shouldn't come back by itself.
	quitting bool
	moved    map[string]time.Time

	frame, previous *sheet
	reordered       time.Time
}

// Run shows the dashboard until you quit.
func Run(ctx context.Context, backend Backend, options Options) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // ends the background work
	if _, err := tea.NewProgram(
		New(ctx, backend, options), tea.WithContext(ctx), tea.WithInput(options.In), tea.WithOutput(options.Out), tea.WithoutSignalHandler(),
	).Run(); err != nil {
		return fmt.Errorf("show the dashboard: %w", err)
	}
	return nil
}

// New makes a dashboard. It ends with the context.
func New(ctx context.Context, backend Backend, options Options) *Dashboard {
	d := &Dashboard{
		ctx: ctx, backend: backend, options: options, focused: true, dark: true,
		past: make(map[string][]pull.Line), moved: make(map[string]time.Time), frame: newSheet(0), previous: newSheet(0),
	}
	d.apply(options.Settings)
	return d
}

func (d *Dashboard) now() time.Time { return d.options.Now() }

func (d *Dashboard) apply(settings config.Config) {
	d.settings = settings
	d.bindings = bindings(settings.Keys)
	d.look = newLook(d.dark, settings.Look.Emoji)
	if d.team != "" && !settings.Teams.Has(d.team) {
		d.team = ""
	}
}

// What the background work reports.
type (
	beatMsg  struct{}
	knownMsg struct{ state gather.State }
	freshMsg struct {
		state gather.State
		err   error
	}
	claudeMsg struct {
		claude Claude
		err    error
	}
	changeMsg struct {
		change Change
		err    error
	}
	pastMsg struct {
		pr    string
		lines []pull.Line
	}
	doneMsg struct {
		text string
		err  error
	}
	stepMsg struct {
		step session.Step
		err  error
	}
)

// Init starts all the background work.
func (d *Dashboard) Init() tea.Cmd {
	known := func() tea.Msg {
		state, _ := d.backend.Known(d.ctx) // if that fails, fresh data follows anyway
		return knownMsg{state}
	}
	return tea.Batch(known, d.askAboutClaude(), d.waitForChange(), nextBeat(), tea.RequestBackgroundColor)
}

func nextBeat() tea.Cmd { return tea.Tick(beat, func(time.Time) tea.Msg { return beatMsg{} }) }

func (d *Dashboard) askAboutClaude() tea.Cmd {
	if d.asking {
		return nil
	}
	d.asking = true
	return func() tea.Msg {
		claude, err := d.backend.Claude(d.ctx)
		return claudeMsg{claude, err}
	}
}

func (d *Dashboard) waitForChange() tea.Cmd {
	return func() tea.Msg {
		change, err := d.backend.Next(d.ctx)
		return changeMsg{change, err}
	}
}

func (d *Dashboard) refresh() tea.Cmd {
	if d.refreshing {
		return nil
	}
	d.refreshing = true
	before := d.state
	return func() tea.Msg {
		state, err := d.backend.Refresh(d.ctx, before)
		return freshMsg{state, err}
	}
}

// Update takes in what happened, and draws the next frame.
func (d *Dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		d.reordered = time.Time{} // you've seen the new order
		cmd = d.key(msg)
	case tea.PasteMsg:
		d.typed(msg)
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			cmd = d.click(msg.X, msg.Y)
		}
	case tea.MouseWheelMsg:
		d.wheel(msg)
	case tea.WindowSizeMsg:
		d.width, d.height, d.reordered = msg.Width, msg.Height, time.Time{}
		d.rows.free = false
	case tea.BackgroundColorMsg:
		d.dark = msg.IsDark()
		d.look = newLook(d.dark, d.settings.Look.Emoji)
	case tea.FocusMsg:
		d.focused = true
		// Coming back means that you want to know how things are now.
		d.nextRefresh, d.nextClaude = time.Time{}, time.Time{}
		cmd = d.keepFresh()
	case tea.BlurMsg:
		d.focused = false
	default:
		cmd = d.news(msg)
	}
	d.draw()
	return d, cmd
}

// news is what the background work brings.
func (d *Dashboard) news(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case beatMsg:
		d.arrange()
		return tea.Batch(nextBeat(), d.keepFresh())
	case knownMsg:
		d.started = true
		if d.state.At.IsZero() {
			d.state = msg.state
		}
		d.arrange()
		return tea.Batch(d.refresh(), d.remember())
	case freshMsg:
		return d.refreshed(msg)
	case claudeMsg:
		d.asking = false
		pause := askClaude
		if !d.focused {
			pause = askClaudeUnseen
		}
		d.nextClaude = d.now().Add(pause)
		trouble := ""
		if msg.err != nil {
			trouble = sentence(msg.err)
		}
		if trouble != d.trouble { // once is enough
			d.say(trouble)
		}
		d.trouble = trouble
		if d.finished(msg.claude) {
			d.nextRefresh = time.Time{}
		}
		d.claude = msg.claude
		d.arrange()
		d.checkDialog()
		return tea.Batch(d.keepFresh(), d.remember())
	case changeMsg:
		return d.changed(msg)
	case pastMsg:
		d.past[msg.pr] = msg.lines
	case doneMsg:
		d.say(msg.text)
		if msg.err != nil {
			d.say(sentence(msg.err))
		}
		return d.askAboutClaude()
	case stepMsg:
		return d.step(msg)
	}
	return nil
}

// keepFresh starts whatever is due.
func (d *Dashboard) keepFresh() tea.Cmd {
	var due []tea.Cmd
	if d.started && !d.now().Before(d.nextRefresh) {
		due = append(due, d.refresh())
	}
	if !d.now().Before(d.nextClaude) {
		due = append(due, d.askAboutClaude())
	}
	return tea.Batch(due...)
}

func (d *Dashboard) refreshed(msg freshMsg) tea.Cmd {
	d.refreshing = false
	d.state = msg.state
	pause, saving := gather.Pace(d.state.Budget, d.focused, d.now())
	d.nextRefresh, d.saving = d.now().Add(pause), saving
	if msg.err == nil {
		d.offline = nil
	} else {
		if d.offline == nil {
			d.offlineAt = d.now()
		}
		d.offline = msg.err
	}
	d.arrange()
	return d.remember()
}

// finished reports whether a session that was working isn't any more. Then something probably changed on GitHub.
func (d *Dashboard) finished(now Claude) bool {
	return slices.ContainsFunc(d.claude.Sessions, func(before session.Session) bool {
		after, running := now.session(before.Ref)
		return before.Doing == board.Working && (!running || after.Doing != board.Working)
	})
}

func (d *Dashboard) changed(msg changeMsg) tea.Cmd {
	if msg.err != nil {
		if errors.Is(msg.err, context.Canceled) {
			return nil
		}
		d.say(sentence(msg.err))
	}
	if msg.change.Mistake != nil {
		d.say("The new configuration can't be used, so the old one stays. " + sentence(msg.change.Mistake))
	}
	if msg.change.Settings != nil {
		d.apply(*msg.change.Settings)
		d.say("The configuration changed.")
		d.nextRefresh = time.Time{}
	}
	d.arrange()
	// What was asked a moment ago may be outdated already.
	d.nextClaude = time.Time{}
	return tea.Batch(d.waitForChange(), d.askAboutClaude())
}

// say shows a message for a while.
func (d *Dashboard) say(text string) {
	if text != "" {
		d.notice, d.until = text, d.now().Add(noticeTime)
	}
}

// arrange works out the list again, and keeps the selection on the same pull request.
func (d *Dashboard) arrange() {
	now := d.now()
	before := d.visible()
	groups := make(map[string]board.Group)
	for _, row := range d.list.Rows {
		groups[row.PR.Ref.Key()] = row.Group
	}
	d.list = d.settings.Rules().Arrange(d.state.Items(), d.claude.Work(), now)
	for _, row := range d.list.Rows {
		key := row.PR.Ref.Key()
		if group, known := groups[key]; known && group != row.Group && d.settings.Look.Motion {
			d.moved[key] = now.Add(highlight)
		}
	}
	for key, until := range d.moved {
		if now.After(until) {
			delete(d.moved, key)
		}
	}

	after := d.visible()
	if !slices.EqualFunc(before, after, func(a, b board.Row) bool { return a.PR.Ref.Same(b.PR.Ref) }) {
		d.reordered, d.previous = now, d.frame
	}
	d.keepSelection(before, after)
}

// keepSelection moves to the neighbour when the selected pull request is gone.
func (d *Dashboard) keepSelection(before, after []board.Row) {
	has := func(rows []board.Row) int {
		return slices.IndexFunc(rows, func(r board.Row) bool { return r.PR.Ref.Key() == d.selected })
	}
	if len(after) > 0 && !d.touched {
		d.selected = after[0].PR.Ref.Key()
		return
	}
	if len(after) == 0 || has(after) >= 0 {
		return
	}
	d.selected = after[min(max(0, has(before)), len(after)-1)].PR.Ref.Key()
	d.open = false
	d.details = scroll{}
}

// visible are the rows of the chosen team that fit what you're looking for.
func (d *Dashboard) visible() []board.Row {
	list := d.list
	if d.team != "" {
		list = list.Of(d.team)
	}
	query := strings.ToLower(strings.TrimSpace(d.query.value()))
	if query == "" {
		return list.Rows
	}
	var out []board.Row
	for _, row := range list.Rows {
		text := strings.ToLower(strings.Join([]string{row.PR.Ref.String(), row.PR.Title, row.PR.Author.String(), row.Sentence}, " "))
		if strings.Contains(text, query) {
			out = append(out, row)
		}
	}
	return out
}

// current is the selected row.
func (d *Dashboard) current() (board.Row, bool) { return d.row(d.selected) }

// ref is the selected pull request. If there's none, it's none that exists.
func (d *Dashboard) ref() pull.Ref {
	row, _ := d.current()
	return row.PR.Ref
}

func (d *Dashboard) row(key string) (board.Row, bool) {
	i := slices.IndexFunc(d.list.Rows, func(r board.Row) bool { return r.PR.Ref.Key() == key })
	if i < 0 {
		return board.Row{}, false
	}
	return d.list.Rows[i], true
}

// remember loads what Claude did on the selected pull request.
func (d *Dashboard) remember() tea.Cmd {
	row, ok := d.current()
	if !ok {
		return nil
	}
	return func() tea.Msg {
		lines, _ := d.backend.Past(d.ctx, row.PR) // the history is still useful without it
		return pastMsg{row.PR.Ref.Key(), lines}
	}
}

func (d *Dashboard) key(msg tea.KeyPressMsg) tea.Cmd {
	name := msg.String()
	if name == "ctrl+c" {
		return d.do(action{verb: quit})
	}
	if d.dialog != nil {
		return d.dialogKey(msg)
	}
	if d.finding {
		switch name {
		case "enter":
			d.finding = false
		case "esc":
			d.stopFinding()
		case "up", "down":
			does, _ := d.press(name)
			return d.do(does)
		default:
			d.typed(msg)
		}
		return nil
	}
	if questions := d.claude.questions(d.ref()); d.answersHere() && len(questions) > 0 {
		for _, b := range answers(questions[0]) {
			if b.key == name {
				return d.do(b.does)
			}
		}
	}
	if does, known := d.press(name); known {
		return d.do(does)
	}
	return nil
}

// typed passes text to whatever is being written.
func (d *Dashboard) typed(msg tea.Msg) {
	switch {
	case d.dialog != nil && d.dialog.writing:
		d.dialog.input.take(msg)
	case d.finding:
		before := d.visible()
		d.query.take(msg)
		d.keepSelection(before, d.visible())
		d.rows = scroll{}
	}
}

func (d *Dashboard) stopFinding() {
	d.finding = false
	d.query.clear()
	d.rows.free = false
}

// click does what's under the finger. Right after the order changed, that's what was there before.
func (d *Dashboard) click(x, y int) tea.Cmd {
	frame := d.frame
	if d.dialog == nil && d.now().Sub(d.reordered) < stillMoving {
		frame = d.previous
	}
	does, ok := frame.at(x, y)
	d.reordered = time.Time{}
	if !ok {
		return nil
	}
	return d.do(does)
}

func (d *Dashboard) wheel(msg tea.MouseWheelMsg) {
	lines := 3
	switch msg.Button { //nolint:exhaustive // the others aren't wheels
	case tea.MouseWheelUp:
		lines = -3
	case tea.MouseWheelDown:
	default:
		return
	}
	switch {
	case d.dialog != nil:
		d.dialog.scroll.by(lines)
	case d.overDetails(msg.X, msg.Y):
		d.details.by(lines)
	default:
		d.rows.by(lines)
	}
}

// do is where keys, clicks and taps meet.
func (d *Dashboard) do(a action) tea.Cmd {
	switch a.verb {
	case move:
		return d.move(a.n)
	case pick:
		return d.pick(a.pr)
	case openIt:
		d.open = true
		d.details = scroll{}
	case back:
		d.back()
	case showTeam:
		d.chooseTeam(a.n)
		return d.remember()
	case find:
		d.finding, d.dialog, d.open = true, nil, false
	case refresh:
		d.dialog, d.nextRefresh = nil, time.Time{}
		return tea.Batch(d.refresh(), d.askAboutClaude())
	case help:
		d.dialog = &dialog{kind: helping}
	case quit:
		d.quitting = true
		return tea.Quit
	case scrollList:
		d.rows.by(a.n)
	case scrollDetails:
		d.details.by(a.n)
	case scrollDialog:
		if d.dialog != nil {
			d.dialog.scroll.by(a.n)
		}
	case choose, write, leave, confirm:
		return d.decide(a)
	case mainStep, start, startAuto, goAhead, notYet, goThere, browse, stop:
		return d.act(a)
	case nothing:
	}
	return nil
}

// act does something with a pull request, if that still makes sense.
func (d *Dashboard) act(a action) tea.Cmd {
	row, ok := d.row(cmp.Or(a.pr, d.selected))
	if !ok {
		return nil
	}
	if a.verb == mainStep {
		if d.roomForOne() && !d.open && a.pr == "" {
			return d.do(action{verb: openIt})
		}
		if a.verb = d.main(row); a.verb == mainStep {
			d.ask(row, d.claude.questions(row.PR.Ref)[0])
			return nil
		}
	}
	if !d.possible(row, a.verb) {
		return nil
	}
	s, _ := d.claude.session(row.PR.Ref)
	switch a.verb { //nolint:exhaustive // do has sorted out the others
	case start, startAuto:
		finish := board.Hold
		if a.verb == startAuto {
			finish = board.Auto
		}
		return d.run("🚀", session.Skill(row.PR.MyRole())+" is starting on "+row.PR.Ref.Short(), func() error { return d.backend.Start(d.ctx, row.PR, finish) })
	case goThere:
		return func() tea.Msg {
			step, err := d.backend.Show(d.ctx, s)
			return stepMsg{step, err}
		}
	case browse:
		return d.run("", "", func() error { return d.backend.Browse(d.ctx, row.PR.Ref.URL()) })
	case goAhead, notYet:
		h, _ := d.claude.hold(row.PR.Ref)
		d.dialog = &dialog{kind: confirming, pr: row.PR.Ref.Key(), hold: h}
		if a.verb == notYet {
			d.dialog.kind = refusing
		}
	case stop:
		d.dialog = &dialog{kind: stopping, pr: row.PR.Ref.Key(), session: s}
	}
	return nil
}

// run does something in the background and says how it went.
func (d *Dashboard) run(emoji, text string, what func() error) tea.Cmd {
	if text != "" {
		text = d.look.symbol(emoji) + strings.ToUpper(text[:1]) + text[1:] + "."
	}
	return func() tea.Msg {
		if err := what(); err != nil {
			return doneMsg{err: err}
		}
		return doneMsg{text: text}
	}
}

// step does what's left after showing a session.
func (d *Dashboard) step(msg stepMsg) tea.Cmd {
	switch {
	case msg.err != nil:
		d.say(sentence(msg.err))
	case msg.step.Advice != "":
		d.say(strings.Join(strings.Fields(msg.step.Advice), " "))
	case len(msg.step.Run) > 0:
		return tea.Exec(&handover{func() error { return d.backend.Hand(d.ctx, msg.step.Run) }}, func(err error) tea.Msg { return doneMsg{err: err} })
	}
	return nil
}

// handover runs another program in this terminal. Where that reads and writes is the backend's business.
type handover struct{ run func() error }

func (h *handover) Run() error        { return h.run() }
func (*handover) SetStdin(io.Reader)  {}
func (*handover) SetStdout(io.Writer) {}
func (*handover) SetStderr(io.Writer) {}

func (d *Dashboard) move(by int) tea.Cmd {
	if d.open && d.roomForOne() {
		d.details.by(by)
		return nil
	}
	rows := d.visible()
	if len(rows) == 0 {
		return nil
	}
	i := slices.IndexFunc(rows, func(r board.Row) bool { return r.PR.Ref.Key() == d.selected })
	d.selected = rows[min(max(0, i+by), len(rows)-1)].PR.Ref.Key()
	d.touched, d.rows.free, d.details = true, false, scroll{}
	return d.remember()
}

func (d *Dashboard) pick(key string) tea.Cmd {
	if _, ok := d.row(key); !ok {
		return nil
	}
	d.selected, d.open, d.touched = key, true, true
	d.details = scroll{}
	return d.remember()
}

func (d *Dashboard) back() {
	switch {
	case d.dialog != nil:
		d.dialog = nil
	case d.open && d.roomForOne():
		d.open = false
	case d.query.value() != "":
		d.stopFinding()
	case d.notice != "":
		d.notice = ""
	}
}

// chooseTeam shows one team, or all for 0.
func (d *Dashboard) chooseTeam(n int) {
	before := d.visible()
	switch {
	case n == 0:
		d.team = ""
	case n <= len(d.settings.Teams):
		d.team = d.settings.Teams[n-1].Key
	default:
		return
	}
	d.open, d.rows = false, scroll{}
	d.keepSelection(before, d.visible())
}

// View returns the frame that Update has drawn.
func (d *Dashboard) View() tea.View {
	view := tea.NewView(d.frame.String())
	view.AltScreen, view.ReportFocus, view.MouseMode = true, true, tea.MouseModeCellMotion
	view.WindowTitle = "Riposte"
	if len(d.options.Resume) > 0 && !d.quitting {
		view.ProgramResume = &tea.ProgramResume{Args: d.options.Resume}
	}
	return view
}

// decided passes a decision about a hold on.
func (d *Dashboard) decided(h hold.Hold, decision hold.Decision, note string) tea.Cmd {
	d.dialog = nil
	emoji, text := "🤖", "sent back. Claude goes on with "+h.Ref.Short()
	if decision == hold.Go {
		emoji, text = "🚀", "go. Claude merges "+h.Ref.Short()+" now"
		if h.Kind == hold.Approve {
			text = "go. Claude approves " + h.Ref.Short() + " now"
		}
	}
	return d.run(emoji, text, func() error { return d.backend.Decide(d.ctx, h, decision, note) })
}

// answered passes an answer on.
func (d *Dashboard) answered(q question.Question, outcome question.Outcome, answer string) tea.Cmd {
	d.dialog = nil
	text := "answered. Claude goes on with " + q.Ref.Short()
	if outcome == question.Left {
		text = "left to Claude, which recommends: " + q.Options[0]
	}
	return d.run("🤖", text, func() error { return d.backend.Answer(d.ctx, q, outcome, answer) })
}
