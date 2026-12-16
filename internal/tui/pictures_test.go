package tui_test

import (
	"bytes"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// The pictures in the docs are drawn from the program itself, so they can't show something that doesn't exist. When the
// dashboard looks different, `mise run pictures` draws them again.
func TestPicturesInTheDocs(t *testing.T) {
	t.Parallel()
	for name, picture := range map[string]struct {
		width, height int
		title         string
		keys          [][]string // one window for each
	}{
		"dashboard": {118, 38, "The dashboard, with three groups of pull requests and the details of the selected one", [][]string{nil}},
		"phone":     {42, 40, "The dashboard on a phone: the list, and one pull request with large buttons", [][]string{nil, {"enter"}}},
		"question":  {42, 36, "A question by Claude on a phone, with its possible answers as buttons", [][]string{{"down", "down", "enter"}}},
		"go-ahead":  {80, 24, "The last question before a merge", [][]string{{"g"}}},
		"week":      {100, 27, "The numbers of a week, each with eight weeks of trend", [][]string{{"w"}}},
	} {
		for mode, background := range map[string]ansi.RGBColor{"dark": {R: 0x14, G: 0x16, B: 0x1B}, "light": {R: 0xFC, G: 0xFC, B: 0xFD}} {
			t.Run(name+" "+mode, func(t *testing.T) {
				t.Parallel()
				var windows [][]string
				for _, keys := range picture.keys {
					open(t, picture.width, picture.height, nil, func(a *app) {
						a.send(tea.BackgroundColorMsg{Color: background})
						a.press(keys...)
						windows = append(windows, strings.Split(a.View().Content, "\n"))
					})
				}
				got := draw(picture.title, picture.width, windows, mode == "dark")
				path := filepath.Join("..", "..", "docs", "images", name+"-"+mode+".svg")
				if *update {
					if err := os.WriteFile(path, got, 0o600); err != nil {
						t.Fatal(err)
					}
					return
				}
				want, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(want, got) {
					t.Errorf("%s doesn't show how it looks now: run `mise run pictures`", path)
				}
			})
		}
	}
}

const (
	column, row = 8.43, 18.0
	edge, bar   = 14.0, 32.0 // the air at the sides, and the top of a window
	apart       = 28.0
)

// draw makes a picture of terminal windows next to each other.
func draw(title string, columns int, windows [][]string, dark bool) []byte {
	background, line, text := "#FCFCFD", "#C9CED6", "#1B1F24"
	if dark {
		background, line, text = "#14161B", "#4A515C", "#E6E8EB"
	}
	width, height := float64(columns)*column+2*edge, float64(len(windows[0]))*row+bar+edge
	all := float64(len(windows))*(width+apart) - apart

	var out bytes.Buffer
	fmt.Fprintf(&out, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" role="img" aria-labelledby="t" `, all, height, all, height)
	fmt.Fprintf(&out, `font-family="ui-monospace, SFMono-Regular, Menlo, Consolas, monospace" font-size="14" xml:space="preserve">`+"\n<title id=\"t\">%s</title>\n", html.EscapeString(title))
	for i, lines := range windows {
		x := float64(i) * (width + apart)
		fmt.Fprintf(&out, `<rect x="%.1f" y="0.5" width="%.1f" height="%.1f" rx="12" fill="%s" stroke="%s"/>`+"\n", x+0.5, width-1, height-1, background, line)
		for dot := range 3 {
			fmt.Fprintf(&out, `<circle cx="%.0f" cy="16" r="5" fill="%s"/>`+"\n", x+20+float64(dot)*17, line)
		}
		for y, each := range lines {
			for _, f := range fills(each) {
				fmt.Fprintf(&out, `<rect x="%.2f" y="%.1f" width="%.2f" height="%.0f" fill="%s"/>`+"\n", x+edge+float64(f.x)*column, bar+float64(y)*row, float64(f.width)*column, row, f.colour)
			}
			for _, p := range pieces(each) {
				left, top, wide := x+edge+float64(p.x)*column, bar+float64(y)*row, float64(ansi.StringWidth(p.text))*column
				colour, weight := p.colour, ""
				if colour == "" {
					colour = text
				}
				if p.bold {
					weight = ` font-weight="700"`
				}
				if p.reverse {
					fmt.Fprintf(&out, `<rect x="%.2f" y="%.1f" width="%.2f" height="%.0f" rx="3" fill="%s"/>`+"\n", left, top, wide, row, colour)
					colour = background
					// Spaces at the ends would be lost.
					words := strings.TrimLeft(p.text, " ")
					left += float64(len(p.text)-len(words)) * column
					p.text = strings.TrimRight(words, " ")
					wide = float64(ansi.StringWidth(p.text)) * column
				}
				fmt.Fprintf(&out, `<text x="%.2f" y="%.1f" fill="%s"%s textLength="%.2f" lengthAdjust="spacingAndGlyphs">%s</text>`+"\n",
					left, top+13.5, colour, weight, wide, html.EscapeString(p.text))
			}
		}
	}
	out.WriteString("</svg>\n")
	return out.Bytes()
}

// piece is text in one style without larger gaps in it.
type piece struct {
	x             int
	text          string
	colour        string
	bold, reverse bool
}

// pieces takes a line of terminal output apart.
func pieces(line string) []piece {
	var out []piece
	var style piece
	x, gap := 0, true
	state := byte(0)
	parser := ansi.NewParser()
	for line != "" {
		sequence, width, n, next := ansi.DecodeSequence(line, state, parser)
		state, line = next, line[n:]
		switch {
		case width == 0:
			if ansi.Cmd(parser.Command()).Final() == 'm' {
				style = restyle(style, parser.Params())
			}
			gap = true
			continue
		case sequence == " " && !style.reverse:
			// One space may be inside of a text. With two, it's another one.
			if !gap && strings.HasPrefix(line, " ") {
				gap = true
			}
			if !gap {
				out[len(out)-1].text += " "
			}
		case gap || width == 2 || ansi.StringWidth(out[len(out)-1].text) == 0:
			style.x, style.text = x, sequence
			out = append(out, style)
			gap = width == 2
		default:
			out[len(out)-1].text += sequence
		}
		x += width
	}
	for i := range out {
		if !out[i].reverse {
			out[i].text = strings.TrimRight(out[i].text, " ")
		}
	}
	return out
}

// fill is a part of a line with a background of its own.
type fill struct {
	x, width int
	colour   string
}

func fills(line string) []fill {
	var out []fill
	x, colour, state := 0, "", byte(0)
	parser := ansi.NewParser()
	for line != "" {
		_, width, n, next := ansi.DecodeSequence(line, state, parser)
		state, line = next, line[n:]
		if width == 0 {
			if ansi.Cmd(parser.Command()).Final() == 'm' {
				colour = background(colour, parser.Params())
			}
			continue
		}
		if last := len(out) - 1; last >= 0 && out[last].colour == colour && out[last].x+out[last].width == x {
			out[last].width += width
		} else if colour != "" {
			out = append(out, fill{x, width, colour})
		}
		x += width
	}
	return out
}

// background is the one after a change of style.
func background(now string, params ansi.Params) string {
	if len(params) == 0 {
		return ""
	}
	for i := 0; i < len(params); i++ {
		switch code, _, _ := params.Param(i, 0); code {
		case 0:
			now = ""
		case 38:
			i += 4
		case 48:
			now = rgb(params, i+2)
			i += 4
		}
	}
	return now
}

func rgb(params ansi.Params, from int) string {
	r, _, _ := params.Param(from, 0)
	g, _, _ := params.Param(from+1, 0)
	b, _, _ := params.Param(from+2, 0)
	return fmt.Sprintf("#%02X%02X%02X", r, g, b)
}

func restyle(p piece, params ansi.Params) piece {
	if len(params) == 0 {
		return piece{}
	}
	for i := 0; i < len(params); i++ {
		switch code, _, _ := params.Param(i, 0); code {
		case 0:
			p = piece{}
		case 1:
			p.bold = true
		case 7:
			p.reverse = true
		case 38:
			p.colour = rgb(params, i+2)
			i += 4
		case 48:
			i += 4
		}
	}
	return p
}
