package tui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// sheet is a piece of the screen: lines that are all equally wide, and the places in it that can be clicked or tapped.
type sheet struct {
	width int
	lines []string
	zones []zone
}

// zone is a place that does something.
type zone struct {
	x, y, width, height int
	does                action
}

func newSheet(width int) *sheet { return &sheet{width: width} }

func (s *sheet) height() int { return len(s.lines) }

func (s *sheet) add(lines ...string) {
	for _, line := range lines {
		s.lines = append(s.lines, fit(line, s.width))
	}
}

// addFor adds lines that do something when they're clicked anywhere.
func (s *sheet) addFor(does action, lines ...string) {
	s.zones = append(s.zones, zone{y: s.height(), width: s.width, height: len(lines), does: does})
	s.add(lines...)
}

// below adds another sheet under this one.
func (s *sheet) below(other *sheet) {
	for _, z := range other.zones {
		z.y += s.height()
		s.zones = append(s.zones, z)
	}
	if other.width == s.width { // measuring text is what takes the time, so do it once
		s.lines = append(s.lines, other.lines...)
		return
	}
	s.add(other.lines...)
}

// beside puts two sheets next to each other, with a line between them.
func beside(left, right *sheet, line string) *sheet {
	gap := ansi.StringWidth(line)
	out := newSheet(left.width + gap + right.width)
	for i := range max(left.height(), right.height()) {
		out.add(left.line(i) + line + right.line(i))
	}
	out.zones = append(out.zones, left.zones...)
	for _, z := range right.zones {
		z.x += left.width + gap
		out.zones = append(out.zones, z)
	}
	return out
}

func (s *sheet) line(i int) string {
	if i < s.height() {
		return s.lines[i]
	}
	return strings.Repeat(" ", s.width)
}

// part cuts out some lines. What's missing at the end is filled up.
func (s *sheet) part(from, height int) *sheet {
	out := newSheet(s.width)
	for i := range height {
		out.lines = append(out.lines, s.line(from+i))
	}
	for _, z := range s.zones {
		top, bottom := max(z.y, from), min(z.y+z.height, from+height)
		if top < bottom {
			z.y, z.height = top-from, bottom-top
			out.zones = append(out.zones, z)
		}
	}
	return out
}

// cover puts another sheet on top. What's under it can't be clicked any more, and neither can the rest.
func (s *sheet) cover(top *sheet, x, y int) {
	s.zones = nil
	for i, line := range top.lines {
		if at := y + i; at >= 0 && at < s.height() {
			under := s.lines[at]
			s.lines[at] = fit(ansi.Cut(under, 0, x), x) + line + ansi.Cut(under, x+top.width, s.width)
		}
	}
	for _, z := range top.zones {
		z.x += x
		z.y += y
		s.zones = append(s.zones, z)
	}
}

// at returns what a click does. The last zone wins, because it's on top.
func (s *sheet) at(x, y int) (action, bool) {
	for _, z := range slices.Backward(s.zones) {
		if x >= z.x && x < z.x+z.width && y >= z.y && y < z.y+z.height {
			return z.does, true
		}
	}
	return action{}, false
}

func (s *sheet) String() string { return strings.Join(s.lines, "\n") }

// strip is one line that grows from left to right.
type strip struct {
	text  strings.Builder
	width int
	zones []zone
}

func (s *strip) put(text string) {
	s.text.WriteString(text)
	s.width += ansi.StringWidth(text)
}

// putFor adds text that does something when it's clicked.
func (s *strip) putFor(does action, text string) {
	s.zones = append(s.zones, zone{x: s.width, width: ansi.StringWidth(text), height: 1, does: does})
	s.put(text)
}

// onto adds the line to a sheet, with something at its right edge.
func (s *strip) onto(out *sheet, atTheEnd string) {
	line := &sheet{width: out.width, zones: s.zones}
	line.add(spread(s.text.String(), atTheEnd, out.width))
	out.below(line)
}

// fit makes text exactly this wide.
func fit(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if ansi.StringWidth(text) > width {
		text = ansi.Truncate(text, width, "…")
	}
	return text + strings.Repeat(" ", max(0, width-ansi.StringWidth(text)))
}

// right puts text at the right edge.
func right(text string, width int) string {
	return strings.Repeat(" ", max(0, width-ansi.StringWidth(text))) + text
}

// spread puts one text on the left and one on the right of a line. The left one gives way.
func spread(left, right string, width int) string {
	room := width - ansi.StringWidth(right)
	if right != "" {
		room--
	}
	if right == "" {
		return fit(left, width)
	}
	return fit(left, room) + " " + right
}

// wrap breaks text into lines at spaces, and inside of words that are too long.
func wrap(text string, width int) []string {
	if width <= 0 {
		return nil
	}
	text = strings.ReplaceAll(text, "\t", "    ") // a tab has no width of its own
	lines := strings.Split(ansi.Wrap(text, width, " "), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return lines
}
