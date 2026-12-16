package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"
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
}

func newLook(dark, emoji bool) look {
	choose := lipgloss.LightDark(dark)
	l := look{styles: make(map[role]lipgloss.Style), emoji: emoji}
	for role, pair := range shades() {
		l.styles[role] = lipgloss.NewStyle().Foreground(choose(pair[0], pair[1]))
	}
	return l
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

// symbol is an emoji with a space after it, or nothing when they're switched off. Only emojis that take two columns in
// every terminal are used.
func (l look) symbol(emoji string) string {
	if !l.emoji {
		return ""
	}
	return emoji + " "
}
