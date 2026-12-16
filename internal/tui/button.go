package tui

import (
	"slices"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// button is something to press.
type button struct {
	key   string
	label string
	tone  role
	does  action
	// long says that the label may take several lines. Such a button needs a row for itself.
	long bool
	// first is the one that you most likely want. Only that has a border in its colour.
	first bool
}

// shape is how buttons are drawn.
type shape int

const (
	// boxes are three lines tall, with the key on them.
	boxes shape = iota
	// pads are for fingers: they fill the width, and there's no keyboard whose keys could be named.
	pads
	// slim is for when there's little height.
	slim
)

func (b button) text(s shape) string {
	if b.key == "" || s == pads {
		return b.label
	}
	return b.key + "  " + b.label
}

// draw shows the label in its colour, and the key next to it calmer.
func (b button) draw(l look, text string) string {
	if label, ok := strings.CutPrefix(text, b.key+"  "); ok && b.key != "" {
		return l.as(quiet, b.key) + "  " + l.strong(b.tone, label)
	}
	return l.strong(b.tone, text)
}

// buttons lays them out in rows. The first is the most important.
func (l look) buttons(width int, s shape, all []button) *sheet {
	out := newSheet(width)
	if len(all) > 0 {
		all = slices.Clone(all)
		all[0].first = true
	}
	for _, row := range rows(width, s, all) {
		line := &sheet{}
		x := 0
		for _, p := range row {
			drawn := l.drawn(p.button, p.width, s)
			height := len(drawn)
			if line.lines == nil {
				line.lines = make([]string, height)
			}
			if x > 0 {
				for i := range line.lines {
					line.lines[i] += " "
				}
				x++
			}
			for i, part := range drawn {
				line.lines[i] += part
			}
			line.zones = append(line.zones, zone{x: x, width: p.width, height: height, does: p.does})
			x += p.width
		}
		out.below(line)
	}
	return out
}

type placed struct {
	button
	width int
}

func rows(width int, s shape, all []button) [][]placed {
	var out [][]placed
	switch s {
	case pads:
		// The first one has a row for itself, and the rest share theirs in pairs.
		for i := 0; i < len(all); {
			if i == 0 || i == len(all)-1 || all[i].long || all[i+1].long {
				out = append(out, []placed{{all[i], width}})
				i++
				continue
			}
			half := (width - 1) / 2
			out = append(out, []placed{{all[i], half}, {all[i+1], width - 1 - half}})
			i += 2
		}
	case boxes, slim:
		used := 0
		for _, b := range all {
			need := min(ansi.StringWidth(b.text(s))+6, width)
			if s == slim {
				need = min(ansi.StringWidth(b.text(s))+4, width)
			}
			if len(out) == 0 || used+1+need > width {
				out = append(out, nil)
				used = -1
			}
			out[len(out)-1] = append(out[len(out)-1], placed{b, need})
			used += 1 + need
		}
	}
	return out
}

func (l look) drawn(b button, width int, s shape) []string {
	inner := max(0, width-2)
	middle := func(label string) string {
		before := (inner - ansi.StringWidth(label)) / 2
		return strings.Repeat(" ", before) + b.draw(l, label) + strings.Repeat(" ", inner-before-ansi.StringWidth(label))
	}
	if s == slim {
		return []string{l.as(b.tone, "[") + middle(ansi.Truncate(b.text(s), inner, "…")) + l.as(b.tone, "]")}
	}
	line, border := strings.Repeat("─", inner), faint
	if b.first && b.tone != plain {
		border = b.tone
	}
	out := []string{l.as(border, "╭"+line+"╮")}
	labels := []string{ansi.Truncate(b.text(s), inner, "…")}
	if b.long {
		labels = wrap(b.text(s), inner-2)
	}
	for _, label := range labels {
		out = append(out, l.as(border, "│")+middle(label)+l.as(border, "│"))
	}
	return append(out, l.as(border, "╰"+line+"╯"))
}
