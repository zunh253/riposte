package tui_test

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/zunh253/riposte/internal/demo"
	"github.com/zunh253/riposte/internal/gather"
	"github.com/zunh253/riposte/internal/tui"
)

// BenchmarkFrame is the time from a key to the next frame, on a large screen with a long list.
func BenchmarkFrame(b *testing.B) {
	w := &world{World: demo.New(time.Now)}
	w.change = func(s *gather.State) {
		for n := range 10 {
			for _, each := range s.Snapshots[:7] {
				each.PR.Ref.Number += 1000 * (n + 1)
				s.Snapshots = append(s.Snapshots, each)
			}
		}
	}
	w.known, _ = w.Refresh(b.Context(), gather.State{})
	d := tui.New(b.Context(), w, tui.Options{Settings: demo.Settings(time.UTC), Now: time.Now, Zone: time.UTC})
	for _, cmd := range d.Init()().(tea.BatchMsg)[:2] { // the last known list, and what Claude does
		d.Update(cmd())
	}
	d.Update(tea.WindowSizeMsg{Width: 200, Height: 60})
	for b.Loop() {
		d.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
		_ = d.View()
	}
}
