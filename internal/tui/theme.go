package tui

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// role is what a colour means. docs/design.md says how each one is used.
type role int

const (
	plain role = iota
	needs
	claude
	yours
	others
	good
	bad
	quiet
	faint // lines only, because it's too weak for text
)

// shades has the light and the dark colour of every role. Each is readable on common backgrounds, and a test makes sure
// of that.
func shades() map[role][2]color.Color {
	pair := func(light, dark string) [2]color.Color {
		return [2]color.Color{lipgloss.Color(light), lipgloss.Color(dark)}
	}
	return map[role][2]color.Color{
		needs:  pair("#855300", "#F5C04E"),
		claude: pair("#2456B8", "#8AB4FF"),
		yours:  pair("#0A6670", "#56D4DD"),
		others: pair("#A8207F", "#FF8AD8"),
		good:   pair("#17703D", "#5FD68B"),
		bad:    pair("#B42318", "#FF7B72"),
		quiet:  pair("#5B6470", "#9BA3AF"),
		faint:  pair("#B4BAC4", "#4A515C"),
		plain:  pair("#1B1F24", "#E6E8EB"),
	}
}

// look is how text and symbols appear. Without colours, words and bold letters are enough.
type look struct {
	styles map[role]lipgloss.Style
	emoji  bool
	// raised starts the background of the selected row. It's empty where the terminal's own background isn't known.
	raised string
}

// newLook fits the background of the terminal, if that's known.
func newLook(background color.Color, emoji bool) look {
	dark := background == nil || isDark(background)
	choose := lipgloss.LightDark(dark)
	l := look{styles: make(map[role]lipgloss.Style), emoji: emoji}
	for role, pair := range shades() {
		l.styles[role] = lipgloss.NewStyle().Foreground(choose(pair[0], pair[1]))
	}
	if background != nil {
		l.raised = ansi.NewStyle().BackgroundColor(raised(background)).String()
	}
	return l
}

func isDark(background color.Color) bool { return tea.BackgroundColorMsg{Color: background}.IsDark() }

// raised is a background that stands out a little from another one.
func raised(background color.Color) color.Color {
	const share = 0.08
	text := shades()[plain][0]
	if isDark(background) {
		text = shades()[plain][1]
	}
	mix := func(a, b uint32) uint8 {
		return uint8((float64(a)*(1-share) + float64(b)*share) / math.MaxUint16 * math.MaxUint8)
	}
	r, g, b, _ := background.RGBA()
	toR, toG, toB, _ := text.RGBA()
	return color.RGBA{R: mix(r, toR), G: mix(g, toG), B: mix(b, toB), A: math.MaxUint8}
}

// onRaised puts a line that's already drawn on the background of the selected row.
func (l look) onRaised(line string) string {
	if l.raised == "" {
		return line
	}
	return l.raised + strings.ReplaceAll(line, ansi.ResetStyle, ansi.ResetStyle+l.raised) + ansi.ResetStyle
}

func (l look) as(r role, text string) string {
	if text == "" {
		return ""
	}
	return l.styles[r].Render(text)
}

func (l look) strong(r role, text string) string {
	if text == "" {
		return ""
	}
	return l.styles[r].Bold(true).Render(text)
}

// chosen marks the selected tab. Reversing works in every terminal, with and without colours.
func (l look) chosen(r role, text string) string {
	return l.styles[r].Bold(true).Reverse(true).Render(text)
}

func (l look) link(r role, text, url string) string {
	return l.styles[r].Hyperlink(url).Render(text)
}

// section is the title of a part of the screen, with a line up to the right edge. A negative number isn't shown.
func (l look) section(width int, emoji string, tone role, title string, count int) string {
	text := " " + l.symbol(emoji) + l.strong(tone, title)
	if count >= 0 {
		text += "  " + l.as(tone, strconv.Itoa(count))
	}
	return text + " " + l.as(faint, strings.Repeat("─", max(0, width-ansi.StringWidth(text)-2)))
}

// symbol is an emoji with a space after it, or nothing when they're switched off. Only emojis that take two columns in
// every terminal are used.
func (l look) symbol(emoji string) string {
	if !l.emoji || emoji == "" {
		return ""
	}
	return emoji + " "
}
