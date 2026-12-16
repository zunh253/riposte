package tui

import (
	"image/color"
	"math"
	"testing"

	"charm.land/lipgloss/v2"
)

// Grey text on a grey background is the most common mistake in terminal programs.
func TestColoursAreReadable(t *testing.T) {
	t.Parallel()
	for i, backgrounds := range [][]string{
		{"#FFFFFF", "#FAFAFA", "#EFF1F5", "#FDF6E3"}, // light: plain, One, Catppuccin, Solarized
		{"#000000", "#1E1E1E", "#282A36", "#1E1E2E"}, // dark: plain, VS Code, Dracula, Catppuccin
	} {
		for role, pair := range shades() {
			if role == faint {
				continue
			}
			for _, background := range backgrounds {
				if got := contrast(pair[i], lipgloss.Color(background)); got < 5 {
					t.Errorf("role %d has a contrast of %.1f on %s", role, got, background)
				}
				// The selected row has less of it, but still enough to read.
				if got := contrast(pair[i], raised(lipgloss.Color(background))); got < 4.5 {
					t.Errorf("role %d has a contrast of %.1f on the selected row on %s", role, got, background)
				}
			}
		}
	}
}

// contrast follows the Web Content Accessibility Guidelines.
func contrast(a, b color.Color) float64 {
	light, dark := luminance(a), luminance(b)
	if light < dark {
		light, dark = dark, light
	}
	return (light + 0.05) / (dark + 0.05)
}

func luminance(c color.Color) float64 {
	channel := func(value uint32) float64 {
		v := float64(value) / math.MaxUint16
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b, _ := c.RGBA()
	return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b)
}
