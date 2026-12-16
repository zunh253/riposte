package tui

import (
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/zunh253/riposte/internal/clean"
)

// longest is how many characters fit into a field.
const longest = 1000

// field is one line of text that you write. A letter is what you see as one, so an emoji counts as one too.
type field struct {
	letters []string
	cursor  int
}

func (f *field) value() string { return strings.Join(f.letters, "") }

func (f *field) clear() { *f = field{} }

func (f *field) insert(text string) {
	var letters []string
	for text = clean.Line(text); text != ""; {
		letter, _ := ansi.FirstGraphemeCluster(text, ansi.GraphemeWidth)
		letters, text = append(letters, letter), text[len(letter):]
	}
	letters = letters[:min(len(letters), longest-len(f.letters))]
	f.letters = slices.Insert(f.letters, f.cursor, letters...)
	f.cursor += len(letters)
}

// take handles what was typed or pasted.
func (f *field) take(msg tea.Msg) {
	if pasted, ok := msg.(tea.PasteMsg); ok {
		f.insert(pasted.Content)
		return
	}
	key, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return
	}
	switch key.String() {
	case "left":
		f.cursor = max(0, f.cursor-1)
	case "right":
		f.cursor = min(len(f.letters), f.cursor+1)
	case "home", "ctrl+a":
		f.cursor = 0
	case "end", "ctrl+e":
		f.cursor = len(f.letters)
	case "backspace":
		f.remove(f.cursor-1, f.cursor)
	case "delete":
		f.remove(f.cursor, f.cursor+1)
	case "ctrl+u":
		f.remove(0, f.cursor)
	case "ctrl+w", "alt+backspace":
		f.remove(f.wordStart(), f.cursor)
	default:
		if key.Text == " " {
			f.letters = slices.Insert(f.letters, f.cursor, " ")
			f.cursor++
			return
		}
		f.insert(key.Text)
	}
}

func (f *field) wordStart() int {
	blank := func(i int) bool { return strings.TrimFunc(f.letters[i], unicode.IsSpace) == "" }
	i := f.cursor
	for i > 0 && blank(i-1) {
		i--
	}
	for i > 0 && !blank(i-1) {
		i--
	}
	return i
}

func (f *field) remove(from, to int) {
	from, to = max(0, from), min(to, len(f.letters))
	if from < to {
		f.letters = slices.Delete(f.letters, from, to)
		f.cursor = from
	}
}

// draw shows the part around the cursor.
func (f *field) draw(l look, width int) string {
	before := strings.Join(f.letters[:f.cursor], "")
	under, after := " ", ""
	if f.cursor < len(f.letters) {
		under, after = f.letters[f.cursor], strings.Join(f.letters[f.cursor+1:], "")
	}
	if over := ansi.StringWidth(before) + ansi.StringWidth(under) - width; over > 0 {
		before = ansi.TruncateLeft(before, over+1, "…")
	}
	return ansi.Truncate(l.as(plain, before)+l.chosen(plain, under)+l.as(plain, after), width, "…")
}
