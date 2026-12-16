package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/zunh253/riposte/internal/alert"
)

// alerts is what the dashboard does to get your attention.
type alerts struct {
	// waiting is how many pull requests wait for you, for the mark on the tab.
	waiting int
	// answered says that Claude Code has told about its sessions. Before that, nobody knows what it needs.
	answered bool
	// capable says that the terminal announces status reports by itself.
	capable bool
	// tells says that the terminal tells when you look at something else. lastInput is for those that don't.
	tells     bool
	lastInput time.Time
	deciding  bool
	// last is what was decided about the last time.
	last    string
	reports []report
	count   int
}

// report is a status report that the terminal shows.
type report struct {
	id string
	alert.Alert
}

type announceMsg struct {
	reasons  []alert.Reason
	announce []alert.Reason
	known    alert.Known
	err      error
}

// bell asks for attention where nothing else does.
type bellMsg struct{}

// presence is how long after a key or a tap you're still there, where the terminal doesn't tell.
const presence = time.Minute

// askTerminal asks what the terminal can do. Those that don't know the questions don't answer.
func askTerminal() tea.Cmd {
	return tea.Raw(ansi.RequestProgramStatusSupport + ansi.RequestModeFocusEvent)
}

func (d *Dashboard) looking() bool {
	if d.alerts.tells {
		return d.focused
	}
	return d.now().Sub(d.alerts.lastInput) < presence
}

// attention finds out whether something is worth an alert. It only has work to do when something changed.
func (d *Dashboard) attention() tea.Cmd {
	// Half of the picture would look as if reasons were gone, and they'd be announced again later.
	if d.alerts.deciding || !d.started || !d.alerts.answered || d.trouble != "" || d.state.At.IsZero() {
		return nil
	}
	reasons := alert.Reasons(d.list)
	now := alert.Moment{
		Looking: d.looking(), Shown: map[string]bool{}, Quiet: d.settings.Alerts.Quiet.Contains(d.now().In(d.options.Zone)),
	}
	this := []string{fmt.Sprint(now.Looking, now.Quiet)}
	for _, reason := range reasons {
		this = append(this, reason.ID())
	}
	rows := d.visible()
	if d.week != nil { // then the list isn't on the screen
		rows = nil
	}
	for _, row := range rows {
		now.Shown[row.PR.Ref.Key()] = true
		this = append(this, row.PR.Ref.Key())
	}
	if joined := strings.Join(this, "\n"); joined != d.alerts.last {
		d.alerts.last = joined
	} else {
		return nil
	}
	d.alerts.deciding = true
	return func() tea.Msg {
		announce, known, err := d.backend.Announce(d.ctx, reasons, now)
		return announceMsg{reasons, announce, known, err}
	}
}

// announce gets your attention, in the way that this terminal offers.
func (d *Dashboard) announce(msg announceMsg) tea.Cmd {
	d.alerts.deciding = false
	if msg.err != nil {
		d.alerts.last = "" // try again with the next change
		d.say(sentence(msg.err))
		return nil
	}
	d.alerts.waiting = alert.Waiting(msg.reasons, msg.known)
	gone := d.withdraw(func(r report) bool {
		return !slices.ContainsFunc(msg.reasons, func(reason alert.Reason) bool { return slices.Contains(r.For, reason.ID()) })
	})
	wish := d.settings.Alerts
	if d.alerts.capable {
		// Claude Code reports its own questions, and the terminal shows them at its tab.
		msg.announce = slices.DeleteFunc(msg.announce, func(r alert.Reason) bool {
			s, _ := d.claude.session(r.PR)
			return r.Prompt && s.Tab != ""
		})
	}
	it, some := alert.Bundle(msg.announce)
	switch {
	case !some:
		return gone
	case d.alerts.capable && wish.Notify:
		d.alerts.count++
		r := report{fmt.Sprintf("alert-%d", d.alerts.count), it}
		d.alerts.reports = append(d.alerts.reports, r)
		return tea.Batch(gone, tea.Raw(Report(r.id, it)))
	case !d.alerts.capable && (wish.Notify || wish.Sound):
		return tea.Batch(gone, func() tea.Msg {
			if d.backend.Alert(d.ctx, it, wish.Notify, wish.Sound) != nil {
				return bellMsg{}
			}
			return nil
		})
	}
	return gone
}

// seen takes back the reports that only tell you something. Those that wait for you stay until that's done.
func (d *Dashboard) seen() tea.Cmd {
	return d.withdraw(func(r report) bool { return r.Kind != alert.Needed || len(r.For) > 1 })
}

func (d *Dashboard) withdraw(which func(report) bool) tea.Cmd {
	var gone strings.Builder
	d.alerts.reports = slices.DeleteFunc(d.alerts.reports, func(r report) bool {
		if !which(r) {
			return false
		}
		gone.WriteString(Withdraw(r.id))
		return true
	})
	if gone.Len() == 0 {
		return nil
	}
	return tea.Raw(gone.String())
}

// sign is what you recognise Riposte by: a fencer, because that's where the word comes from.
const sign = "🤺"

// title is the name of the tab, with a number when something waits for you. The end may be cut, so the name comes last.
func (d *Dashboard) title() string {
	title := d.look.symbol(sign)
	if d.alerts.waiting > 0 {
		title += fmt.Sprintf("(%d) ", d.alerts.waiting)
	}
	return title + "Riposte"
}

// Report is what a terminal with the Program Status Protocol needs to announce something.
func Report(id string, it alert.Alert) string {
	status := ansi.ProgramStatus{ID: id, State: ansi.ProgramStateDone, App: "riposte", Title: "Riposte", Message: it.Title + ": " + it.Text}
	if it.Kind == alert.Needed {
		status.State, status.Kind = ansi.ProgramStateBlocked, ansi.ProgramStatusKindQuestion
	}
	return ansi.SetProgramStatus(status)
}

// Withdraw takes a report back.
func Withdraw(id string) string { return ansi.ClearProgramStatusID(id) }
