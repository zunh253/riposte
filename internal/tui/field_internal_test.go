package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestField(t *testing.T) {
	t.Parallel()
	key := func(code rune, mod tea.KeyMod) tea.Msg { return tea.KeyPressMsg{Code: code, Mod: mod} }
	write := func(text string) []tea.Msg {
		var out []tea.Msg
		for _, letter := range text {
			out = append(out, tea.KeyPressMsg{Code: letter, Text: string(letter)})
		}
		return out
	}
	for name, test := range map[string]struct {
		then []tea.Msg
		want string
	}{
		"as it is":            {nil, "one two"},
		"space at the end":    {write(" "), "one two "},
		"at the start":        {append([]tea.Msg{key(tea.KeyHome, 0)}, write("0 ")...), "0 one two"},
		"back to the end":     {append([]tea.Msg{key('a', tea.ModCtrl), key('e', tea.ModCtrl)}, write("!")...), "one two!"},
		"delete":              {[]tea.Msg{key(tea.KeyHome, 0), key(tea.KeyDelete, 0)}, "ne two"},
		"nothing to delete":   {[]tea.Msg{key(tea.KeyDelete, 0), key(tea.KeyHome, 0), key(tea.KeyBackspace, 0)}, "one two"},
		"a word":              {[]tea.Msg{key('w', tea.ModCtrl)}, "one "},
		"two words":           {[]tea.Msg{key('w', tea.ModCtrl), key(tea.KeyBackspace, tea.ModAlt)}, ""},
		"everything before":   {[]tea.Msg{key(tea.KeyLeft, 0), key('u', tea.ModCtrl)}, "o"},
		"right again":         {append([]tea.Msg{key(tea.KeyLeft, 0), key(tea.KeyLeft, 0), key(tea.KeyRight, 0), key(tea.KeyRight, 0), key(tea.KeyRight, 0)}, write("s")...), "one twos"},
		"other keys":          {[]tea.Msg{key(tea.KeyF5, 0), key('x', tea.ModCtrl), tea.FocusMsg{}}, "one two"},
		"pasted with a trick": {[]tea.Msg{tea.PasteMsg{Content: "\x1b]52;c;aGk=\x07,\nthree"}}, "one two, three"},
		"an emoji is one": {
			[]tea.Msg{tea.PasteMsg{Content: "👩‍💻🇫🇮"}, key(tea.KeyBackspace, 0)}, "one two👩💻", // without the invisible letter between them
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := field{}
			for _, msg := range append(write("one two"), test.then...) {
				f.take(msg)
			}
			if f.value() != test.want {
				t.Errorf("got %q, want %q", f.value(), test.want)
			}
		})
	}
}

func TestLongText(t *testing.T) {
	t.Parallel()
	f := field{}
	f.take(tea.PasteMsg{Content: strings.Repeat("long ", 400)})
	if len(f.letters) != longest {
		t.Errorf("it took %d letters", len(f.letters))
	}
	l := newLook(true, true)
	for f.cursor > 0 {
		if width := ansi.StringWidth(f.draw(l, 30)); width > 30 {
			t.Fatalf("with the cursor at %d, it's %d wide", f.cursor, width)
		}
		f.cursor -= min(f.cursor, 7)
	}
	if !strings.HasPrefix(ansi.Strip(f.draw(l, 30)), "long") {
		t.Errorf("the start shows %q", ansi.Strip(f.draw(l, 30)))
	}
}
