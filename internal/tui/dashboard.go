package tui

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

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
	// stillMoving is how long after a change on the screen a click is for what was there before.
	stillMoving = 500 * time.Millisecond
	// errandTime is how long something that you asked for may take.
	errandTime = time.Minute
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
	// Resumed says that it came back that way, so nobody is looking yet.
	Resumed bool
}

// Dashboard is the screen with everything on it.
type Dashboard struct {
	ctx      context.Context //nolint:containedctx // Bubble Tea calls the methods, and it knows nothing of contexts
	backend  Backend
	options  Options
	settings config.Config
	bindings []binding
	look     look
	// background is the terminal's own, if it told.
	background color.Color
	focused    bool

	width, height int

	state   gather.State
	claude  Claude
	list    board.List // all teams
	started bool       // the last known list is there
	// While one of these is under way, it may have read too early to know the latest. Then it has to happen again.
	refreshing, refreshAgain bool
	asking, askAgain         bool
	// fresh and heard say that GitHub and Claude Code have answered for the first time.
	fresh, heard bool
	nextRefresh  time.Time
	nextClaude   time.Time
	offline      error
	offlineAt    time.Time
	saving       bool
	trouble      string // why Claude Code can't be asked
	past         map[string][]pull.Line

	team string
	// allDone shows everything that was merged today, and not only the newest.
	allDone  bool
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
	// week is the screen with the numbers, if it's open.
	week     *weekView
	writing  bool // a report
	reminder reminder
	notice   string
	until    time.Time
	// unasked is for what Claude now finishes without asking, until you've confirmed that you saw it. The key for going back
	// only confirms that while the screen says so.
	unasked     []string
	escConfirms bool
	// quitting says that you closed it, so it shouldn't come back by itself.
	quitting bool
	moved    map[string]time.Time
	// errands are what you asked for on a pull request, until it's done and the screen knows.
	errands map[string]errand
	work    sync.WaitGroup
	alerts  alerts

	frame, previous *sheet
	changed         time.Time // when the frame changed by itself
	clicked         click
}

type errand struct {
	text string
	done bool
}

// click is the last one, to recognise when somebody clicks twice.
type click struct {
	x, y int
	at   time.Time
	does action
}

// Run shows the dashboard until you quit.
func Run(ctx context.Context, backend Backend, options Options) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel() // ends the background work
	d := New(ctx, backend, options)
	_, err := tea.NewProgram(
		d, tea.WithContext(ctx), tea.WithInput(options.In), tea.WithOutput(options.Out), tea.WithoutSignalHandler(),
	).Run()

	late := time.AfterFunc(beat, func() { _, _ = fmt.Fprintln(options.Out, "Finishing what you asked for…") })
	d.work.Wait()
	late.Stop()
	if err != nil {
		return fmt.Errorf("show the dashboard: %w", err)
	}
	return nil
}

// New makes a dashboard. It ends with the context.
func New(ctx context.Context, backend Backend, options Options) *Dashboard {
	d := &Dashboard{
		ctx: ctx, backend: backend, options: options, focused: !options.Resumed,
		past: make(map[string][]pull.Line), moved: make(map[string]time.Time), errands: make(map[string]errand), frame: newSheet(0), previous: newSheet(0),
	}
	if !options.Resumed {
		d.alerts.lastInput = options.Now()
	}
	d.apply(options.Settings)
	return d
}

func (d *Dashboard) now() time.Time { return d.options.Now() }

func (d *Dashboard) apply(settings config.Config) {
	d.settings = settings
	d.bindings = bindings(settings.Keys)
	d.look = newLook(d.background, settings.Look.Emoji)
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
		pr   string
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
	return tea.Batch(known, d.askAboutClaude(), d.waitForChange(), nextBeat(), tea.RequestBackgroundColor, askTerminal())
}

func nextBeat() tea.Cmd { return tea.Tick(beat, func(time.Time) tea.Msg { return beatMsg{} }) }

func (d *Dashboard) askAboutClaude() tea.Cmd {
	if d.asking {
		d.askAgain = true
		return nil
	}
	d.asking = true
	before := d.claude
	return func() tea.Msg {
		claude, err := d.backend.Claude(d.ctx, before)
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
		d.refreshAgain = true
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
	byItself := false
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		d.changed = time.Time{} // you've seen what's there now
		d.touch()
		d.alerts.lastInput = d.now()
		cmd = d.key(msg)
	case tea.PasteMsg:
		d.typed(msg)
	case tea.MouseClickMsg:
		if msg.Button == tea.MouseLeft {
			d.touch()
			d.alerts.lastInput = d.now()
			cmd = d.click(msg.X, msg.Y)
		}
	case tea.MouseWheelMsg:
		d.wheel(msg)
	case tea.WindowSizeMsg:
		d.width, d.height, d.changed = msg.Width, msg.Height, time.Time{}
		d.rows.free = false
	case tea.BackgroundColorMsg:
		d.background = msg.Color
		d.look = newLook(d.background, d.settings.Look.Emoji)
	case tea.FocusMsg:
		d.focused, d.alerts.tells = true, true
		// Coming back means that you want to know how things are now.
		if d.started {
			cmd = tea.Batch(d.refresh(), d.askAboutClaude(), d.seen())
		}
	case tea.BlurMsg:
		d.focused, d.alerts.tells = false, true
	case tea.ModeReportMsg:
		d.alerts.tells = d.alerts.tells || msg.Mode == ansi.ModeFocusEvent && !msg.Value.IsNotRecognized()
	case tea.ProgramStatusSupportMsg:
		d.alerts.capable = true
	case bellMsg:
		cmd = tea.Raw("\a")
	case announceMsg:
		cmd = d.announce(msg)
	default:
		byItself = true
		cmd = d.news(msg)
	}
	before := d.frame
	d.draw()
	if byItself && !slices.Equal(before.zones, d.frame.zones) {
		if d.now().Sub(d.changed) >= stillMoving {
			d.previous = before
		}
		d.changed = d.now()
	}
	return d, tea.Batch(cmd, d.attention())
}

// news is what the background work brings.
func (d *Dashboard) news(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case beatMsg:
		d.arrange()
		return tea.Batch(nextBeat(), d.keepFresh(), d.remind())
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
		return d.told(msg)
	case changeMsg:
		return d.react(msg)
	case pastMsg:
		d.past[msg.pr] = msg.lines
	case doneMsg:
		d.say(msg.text)
		if errand, known := d.errands[msg.pr]; known {
			errand.done = true
			d.errands[msg.pr] = errand
		}
		if msg.err != nil {
			delete(d.errands, msg.pr)
			d.say(sentence(msg.err))
		}
		return d.askAboutClaude()
	case stepMsg:
		return d.step(msg)
	case weekMsg:
		return d.counted(msg)
	case reportMsg:
		d.reported(msg)
	}
	return nil
}

// told takes in what Claude Code says about its sessions.
func (d *Dashboard) told(msg claudeMsg) tea.Cmd {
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
	d.alerts.answered = d.alerts.answered || msg.err == nil
	over := d.finished(msg.claude)
	d.claude = msg.claude

	var cmds []tea.Cmd
	if d.askAgain {
		d.askAgain = false
		cmds = append(cmds, d.askAboutClaude())
	} else {
		maps.DeleteFunc(d.errands, func(_ string, e errand) bool { return e.done })
	}
	if over {
		cmds = append(cmds, d.refresh())
	}
	d.arrange()
	d.heard = true
	d.settle()
	return tea.Batch(append(cmds, d.keepFresh(), d.remember())...)
}

// settle stops following the most important pull request once the whole picture is there. From then on, the selection only
// moves when you move it.
func (d *Dashboard) settle() { d.touched = d.touched || d.fresh && d.heard }

// touch does the same as soon as you do anything with what you see.
func (d *Dashboard) touch() { d.touched = d.touched || len(d.list.Rows) > 0 }

// keepFresh starts whatever is due.
func (d *Dashboard) keepFresh() tea.Cmd {
	var due []tea.Cmd
	if d.started && !d.refreshing && !d.now().Before(d.nextRefresh) {
		due = append(due, d.refresh())
	}
	if !d.asking && !d.now().Before(d.nextClaude) {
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
	d.fresh = d.fresh || msg.err == nil
	d.settle()
	if d.refreshAgain {
		d.refreshAgain = false
		return tea.Batch(d.refresh(), d.remember())
	}
	return d.remember()
}

// finished reports whether a session that was working isn't any more. Then something probably changed on GitHub.
func (d *Dashboard) finished(now Claude) bool {
	return slices.ContainsFunc(d.claude.Sessions, func(before session.Session) bool {
		after, running := now.session(before.Ref)
		return before.Doing == board.Working && (!running || after.Doing != board.Working)
	})
}

func (d *Dashboard) react(msg changeMsg) tea.Cmd {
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
		d.unasked = msg.change.Settings.Teams.Unasked(d.settings.Teams, d.unasked)
		d.apply(*msg.change.Settings)
		d.say("The configuration changed.")
		d.arrange()
		return tea.Batch(d.waitForChange(), d.askAboutClaude(), d.refresh())
	}
	cmds := []tea.Cmd{d.waitForChange(), d.askAboutClaude()}
	if d.reminder.show { // maybe that was the report
		cmds = append(cmds, d.lookForReport(d.reminder.week))
	}
	return tea.Batch(cmds...)
}

// say shows a message for a while.
func (d *Dashboard) say(text string) {
	if text != "" {
		d.notice, d.until = text, d.now().Add(noticeTime)
	}
}

func (d *Dashboard) saying() bool { return d.notice != "" && d.now().Before(d.until) }

// arrange works out the list again, and keeps the selection on the same pull request.
func (d *Dashboard) arrange() {
	now := d.now()
	before := d.selectable()
	groups := make(map[string]board.Group)
	for _, row := range d.list.Rows {
		groups[row.PR.Ref.Key()] = row.Group
	}
	d.list = d.settings.Rules().Arrange(d.state.Items(), d.claude.Work(), now)
	for _, row := range d.list.Rows {
		key := row.PR.Ref.Key()
		if group, known := groups[key]; known && group != row.Group && d.settings.Look.Motion && d.fresh && d.heard {
			d.moved[key] = now.Add(highlight)
		}
	}
	for key, until := range d.moved {
		if now.After(until) {
			delete(d.moved, key)
		}
	}

	d.keepSelection(before, d.selectable())
	d.checkDialog()
}

// keepSelection moves to the neighbour when the selected pull request is gone. One that was merged meanwhile is gone as
// well: following it would scroll away from what needs you, so only you select something that's done.
func (d *Dashboard) keepSelection(before, after []board.Row) {
	open := slices.DeleteFunc(slices.Clone(after), merged)
	if len(open) > 0 && !d.touched {
		d.selected = open[0].PR.Ref.Key()
		return
	}
	was, is := d.place(before), d.place(after)
	lookedBack := was >= 0 && merged(before[was])
	if is >= 0 && (lookedBack || !merged(after[is])) {
		return
	}
	if !lookedBack {
		after = open
	}
	if len(after) == 0 {
		if is >= 0 {
			d.selected, d.open = "", false
		}
		return
	}
	d.selected = after[min(max(0, was), len(after)-1)].PR.Ref.Key()
	d.open = false
	d.details = scroll{}
}

// place is where the selected pull request is, or -1.
func (d *Dashboard) place(rows []board.Row) int {
	return slices.IndexFunc(rows, func(r board.Row) bool { return r.PR.Ref.Key() == d.selected })
}

func merged(row board.Row) bool { return row.PR.State == pull.Merged }

// selectable is everything on the screen that you can select: the open pull requests, and below them what's done.
func (d *Dashboard) selectable() []board.Row {
	rows := slices.Clone(d.visible())
	done, _ := d.done()
	for _, each := range done {
		rows = append(rows, lookBack(each))
	}
	return rows
}

// lookBack makes a row of something that's done. It doesn't wait for anything any more.
func lookBack(done board.Done) board.Row {
	return board.Row{PR: done.PR, Team: done.Team}
}

// done is what was merged today and is on the screen, and how many more there are. The selected one is never hidden.
func (d *Dashboard) done() (shown []board.Done, more int) {
	all := d.list.Done
	if d.team != "" {
		all = d.list.Of(d.team).Done
	}
	if d.query.value() != "" {
		return nil, 0
	}
	if d.allDone {
		return all, 0
	}
	chosen := slices.IndexFunc(all, func(each board.Done) bool { return each.PR.Ref.Key() == d.selected })
	n := min(max(doneAtFirst, chosen+1), len(all))
	return all[:n], len(all) - n
}

// showAllDone shows everything that's done today, or only the newest again.
func (d *Dashboard) showAllDone(all bool) tea.Cmd {
	d.allDone = all
	if shown, _ := d.done(); !all && len(shown) > doneAtFirst { // the selected one would keep the list long
		d.selected, d.open, d.details = shown[doneAtFirst-1].PR.Ref.Key(), false, scroll{}
	}
	return d.remember()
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

// current is the selected row, if you can see it.
func (d *Dashboard) current() (board.Row, bool) {
	rows := d.selectable()
	i := d.place(rows)
	if i < 0 {
		return board.Row{}, false
	}
	return rows[i], true
}

// ref is the selected pull request. If there's none, it's none that exists.
func (d *Dashboard) ref() pull.Ref {
	row, _ := d.current()
	return row.PR.Ref
}

func (d *Dashboard) row(key string) (board.Row, bool) {
	if i := slices.IndexFunc(d.list.Rows, func(r board.Row) bool { return r.PR.Ref.Key() == key }); i >= 0 {
		return d.list.Rows[i], true
	}
	if i := slices.IndexFunc(d.list.Done, func(done board.Done) bool { return done.PR.Ref.Key() == key }); i >= 0 {
		return lookBack(d.list.Done[i]), true
	}
	return board.Row{}, false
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
	if d.tooSmall() { // nothing else is on the screen, so nothing else works
		if does, _ := d.press(name); does.verb == quit && !d.finding && (d.dialog == nil || !d.dialog.writing) {
			return d.do(does)
		}
		return nil
	}
	if d.dialog != nil {
		return d.dialogKey(msg)
	}
	if d.finding {
		switch name {
		case "enter":
			return d.do(action{verb: found})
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
	case d.tooSmall():
	case d.dialog != nil && d.dialog.writing && !d.dialog.over:
		d.dialog.input.take(msg)
	case d.finding:
		before := d.selectable()
		d.query.take(msg)
		d.keepSelection(before, d.selectable())
		d.rows = scroll{}
	}
}

func (d *Dashboard) stopFinding() {
	d.finding = false
	d.query.clear()
	d.rows.free = false
}

// click does what's under the finger. Right after something changed by itself, that's what was there before. And the second
// tap of a double tap never does something else than the first.
func (d *Dashboard) click(x, y int) tea.Cmd {
	now, frame := d.now(), d.frame
	if now.Sub(d.changed) < stillMoving {
		frame = d.previous
	}
	does, ok := frame.at(x, y)
	before := d.clicked
	if before.does != does && now.Sub(before.at) < stillMoving && max(before.x-x, x-before.x) <= 3 && max(before.y-y, y-before.y) <= 1 {
		return nil
	}
	d.clicked, d.changed = click{x, y, now, does}, time.Time{}
	if !ok || d.tooSmall() {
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
	case d.week != nil:
		d.week.scroll.by(lines)
	case d.overDetails(msg.X, msg.Y):
		d.details.by(lines)
	default:
		d.rows.by(lines)
	}
}

// do is where keys, clicks and taps meet.
func (d *Dashboard) do(a action) tea.Cmd {
	if d.week != nil && d.dialog == nil {
		a = d.inWeek(a)
	}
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
	case turnTeam:
		teams := len(d.settings.Teams) + 1 // and all of them together
		if teams > 2 {
			now := slices.IndexFunc(d.settings.Teams, func(t board.Team) bool { return t.Key == d.team }) + 1
			d.chooseTeam((now + a.n + teams) % teams)
		}
		return d.remember()
	case showMore:
		return d.showAllDone(!d.allDone)
	case find:
		d.finding, d.dialog, d.open = true, nil, false
	case found:
		d.finding = false
	case refresh:
		d.dialog = nil
		return tea.Batch(d.refresh(), d.askAboutClaude())
	case help:
		d.dialog = &dialog{kind: helping}
	case quit:
		d.quitting = true
		return tea.Sequence(d.withdraw(func(report) bool { return true }), tea.Quit)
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
	case mainStep, start, startAuto, fleche, flecheAuto, goAhead, notYet, goThere, browse, stop:
		return d.act(a)
	case showWeek:
		d.dialog, d.open = nil, false
		return d.openWeek()
	case otherWeek:
		return d.turnTo(a.n)
	case writeReport:
		return d.writeReport()
	case openReport:
		return d.openReport()
	case seenUnasked:
		d.unasked = nil
	case nothing:
	}
	return nil
}

// act does something with a pull request, if that still makes sense.
func (d *Dashboard) act(a action) tea.Cmd {
	row, ok := d.current()
	if a.pr != "" {
		row, ok = d.row(a.pr)
	}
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
		d.say(d.whyNot(row, a.verb))
		return nil
	}
	s, _ := d.claude.session(row.PR.Ref)
	switch a.verb { //nolint:exhaustive // do has sorted out the others
	case start, startAuto, fleche, flecheAuto:
		finish := board.Hold
		if a.verb == startAuto || a.verb == flecheAuto {
			finish = board.Auto
		}
		role, name := row.PR.MyRole(), session.Skill(row.PR.MyRole())
		if a.verb == fleche || a.verb == flecheAuto {
			role, name = pull.Lander, "Flèche" // as on its button
		}
		return d.run(row.PR.Ref, "Starting Claude", "🚀", name+" is starting on "+row.PR.Ref.Short(),
			func(ctx context.Context) error { return d.backend.Start(ctx, row.PR, role, finish) })
	case goThere:
		return func() tea.Msg {
			step, err := d.backend.Show(d.ctx, s)
			return stepMsg{step, err}
		}
	case browse:
		return func() tea.Msg { return doneMsg{err: d.backend.Browse(d.ctx, row.PR.Ref.URL())} }
	case goAhead, notYet:
		h, _ := d.claude.hold(row.PR.Ref)
		d.dialog = &dialog{kind: confirming, pr: row.PR, hold: h}
		if a.verb == notYet {
			d.dialog.kind = refusing
		}
		if !about(row.PR, h) {
			return d.refresh()
		}
	case stop:
		d.dialog = &dialog{kind: stopping, pr: row.PR, session: s}
	}
	return nil
}

// run does what you asked for in the background, and says how it went. It's finished even if you quit meanwhile.
func (d *Dashboard) run(ref pull.Ref, doing, emoji, text string, what func(context.Context) error) tea.Cmd {
	pr := ref.Key()
	d.errands[pr] = errand{text: doing + " on " + ref.Short() + "…"}
	d.say(d.errands[pr].text)
	done := doneMsg{pr: pr, text: d.look.symbol(emoji) + strings.ToUpper(text[:1]) + text[1:] + "."}
	result := make(chan doneMsg, 1)
	d.work.Go(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(d.ctx), errandTime)
		defer cancel()
		if err := what(ctx); err != nil {
			done = doneMsg{pr: pr, err: err}
		}
		result <- done
	})
	return func() tea.Msg { return <-result }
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
	rows := d.selectable()
	if len(rows) == 0 {
		return nil
	}
	d.selected = rows[min(max(0, d.place(rows)+by), len(rows)-1)].PR.Ref.Key()
	d.touched, d.rows.free, d.details = true, false, scroll{}
	return d.remember()
}

func (d *Dashboard) pick(key string) tea.Cmd {
	if _, ok := d.row(key); !ok {
		return nil
	}
	d.selected, d.open, d.touched, d.week = key, true, true, nil
	d.details = scroll{}
	return d.remember()
}

func (d *Dashboard) back() {
	switch {
	case d.dialog != nil && d.dialog.writing && !d.dialog.over:
		d.dialog.writing = false
	case d.dialog != nil:
		d.dialog = nil
	case d.week != nil:
		d.week = nil
	case d.open && d.roomForOne():
		d.open = false
	case d.query.value() != "":
		d.stopFinding()
	case d.notice != "":
		d.notice = ""
	}
}

// nothingToClose says that there's nothing to go back from.
func (d *Dashboard) nothingToClose() bool {
	return d.dialog == nil && d.week == nil && !d.answersHere() && !d.finding && d.query.value() == "" && !d.saying()
}

// chooseTeam shows one team, or all for 0.
func (d *Dashboard) chooseTeam(n int) {
	before := d.selectable()
	switch {
	case n == 0:
		d.team = ""
	case n <= len(d.settings.Teams):
		d.team = d.settings.Teams[n-1].Key
	default:
		return
	}
	d.open, d.rows = false, scroll{}
	d.keepSelection(before, d.selectable())
}

// View returns the frame that Update has drawn.
func (d *Dashboard) View() tea.View {
	view := tea.NewView(d.frame.String())
	view.AltScreen, view.ReportFocus, view.MouseMode = true, true, tea.MouseModeCellMotion
	view.WindowTitle = d.title()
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
		switch h.Kind {
		case hold.Approve:
			text = "go. Claude approves " + h.Ref.Short() + " now"
		case hold.ApproveToMerge:
			text = "go. Claude approves and merges " + h.Ref.Short() + " now"
		case hold.Merge:
		}
	}
	return d.run(h.Ref, "Passing that on to Claude", emoji, text, func(ctx context.Context) error { return d.backend.Decide(ctx, h, decision, note) })
}

// answered passes an answer on.
func (d *Dashboard) answered(q question.Question, outcome question.Outcome, answer string) tea.Cmd {
	d.dialog = nil
	text := "answered. Claude goes on with " + q.Ref.Short()
	if outcome == question.Left {
		text = "left to Claude, which recommends: " + q.Options[0]
	}
	return d.run(q.Ref, "Passing that on to Claude", "🤖", text, func(ctx context.Context) error { return d.backend.Answer(ctx, q, outcome, answer) })
}
