package tui

// scroll is which part of something long is visible.
type scroll struct {
	offset int
	// free says that you scrolled yourself. Otherwise the selection stays visible.
	free bool
}

func (s *scroll) by(lines int) {
	s.offset += lines
	s.free = true
}

// show cuts out what fits. When there's more, the first or last line says so, and takes you there. The lines from top to
// bottom stay visible, unless you scrolled somewhere else.
func (s *scroll) show(content *sheet, height, top, bottom int, more action, l look) *sheet {
	if content.height() <= height || height < 3 {
		s.offset = 0
		return content.part(0, height)
	}
	last := content.height() - height
	if !s.free {
		// One line at each end may be covered by the hint that there's more.
		if bottom > s.offset+height-1 {
			s.offset = bottom - height + 1
		}
		if top < s.offset+1 {
			s.offset = top - 1
		}
	}
	s.offset = min(max(0, s.offset), last)
	out := content.part(s.offset, height)
	hint := func(line int, text string, by int) {
		out.lines[line] = fit(l.as(quiet, "   "+text), out.width)
		more.n = by
		out.zones = append(out.zones, zone{y: line, width: out.width, height: 1, does: more})
	}
	if s.offset > 0 {
		hint(0, "▲ more", -height/2)
	}
	if s.offset < last {
		hint(height-1, "▼ more", height/2)
	}
	return out
}
