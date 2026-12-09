package fx

import (
	"math"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestContrastAndLuminance(t *testing.T) {
	if c := Contrast(RGB{}, RGB{255, 255, 255}); math.Abs(c-21) > 1e-9 {
		t.Errorf("black on white = %v", c)
	}
	if c := Contrast(RGB{119, 119, 119}, RGB{255, 255, 255}); math.Abs(c-4.48) > 0.01 {
		t.Errorf("#777 on white = %v", c) // the classic just-below-AA grey
	}
	for _, c := range []RGB{{243, 139, 168}, {137, 180, 250}, {0, 0, 0}, {255, 255, 255}, {10, 200, 30}} {
		if got := ToHSL(c).RGB(); got != c {
			t.Errorf("HSL round trip %v → %v", c, got)
		}
	}
	if s := Shift(RGB{255, 0, 0}, 120); s != (RGB{0, 255, 0}) {
		t.Errorf("Shift red 120° = %v", s)
	}
	p := Palette{Base: RGB{16, 19, 21}, Fg: RGB{202, 204, 204}}
	if !p.Dark() {
		t.Error("dark palette")
	}
}

// bigScreen is content like a story: a big block number, a bold title,
// muted notes, a footer.
func bigScreen(w, h int) string {
	num := lipgloss.NewStyle().Foreground(lipgloss.Color("#f5c2e7")).Bold(true).Render("█▀█ ▀█▀\n█▄█  █ ")
	title := lipgloss.NewStyle().Foreground(lipgloss.Color("#cdd6f4")).Bold(true).Render("days in a row")
	note := lipgloss.NewStyle().Foreground(lipgloss.Color("#4b4e55")).Render("a dim note the theme made dim")
	body := lipgloss.JoinVertical(lipgloss.Center, num, "", title, "", "plain text, no colour", "", note)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, body)
}

// loudCanvas paints every pixel in strong colours, bright and dark.
func loudCanvas(w, h int, base RGB) *Canvas {
	c := NewCanvas(w, h, base)
	Stripes(c, 0.3, 10, 0.5, 0, RGB{255, 255, 255}, 1)
	Stripes(c, -0.7, 14, 0.4, 0.2, RGB{255, 220, 0}, 0.8)
	Stripes(c, 1.2, 18, 0.3, 0.6, RGB{20, 20, 90}, 1)
	Starfield(c, 1, 0, 0.2, RGB{255, 255, 255})
	return c
}

// TestStageSpotlight composes the loudest scene under content and checks
// the spotlight rule: content byte for byte, the margin is exactly Base,
// text colours that pass on Base keep MinContrast against every cell near
// them, the peak is capped, and far away the scene is bold.
func TestStageSpotlight(t *testing.T) {
	for _, base := range []RGB{{16, 19, 21}, {250, 244, 237}} {
		const w, h = 80, 24
		content := bigScreen(w, h)
		text := RGB{205, 214, 244}
		if lum(base) > 0.5 {
			text = RGB{40, 40, 60}
		}
		out := Stage(content, loudCanvas(w, h, base), Spotlight{Base: base, Text: text})
		in, got := parseFrame(content, w, h), parseFrame(out, w, h)
		for i := range in.cells {
			ic, oc := &in.cells[i], &got.cells[i]
			if ic.solid && (in.text(ic) != got.text(oc) || in.pens[ic.pen] != got.pens[oc.pen]) {
				t.Fatalf("content cell %d changed", i)
			}
		}
		looks := Inspect(out, w, h, text, base)
		plain := Inspect(content, w, h, text, base)
		bold := 0
		for y := range h {
			for x := range w {
				l := looks[y*w+x]
				if !plain[y*w+x].Solid {
					if Contrast(l.Bg, base) > 3 {
						bold++
					}
					continue
				}
				own := Contrast(l.Fg, base)
				for dy := -2; dy <= 2; dy++ {
					for dx := -4; dx <= 4; dx++ {
						xx, yy := x+dx, y+dy
						if xx < 0 || yy < 0 || xx >= w || yy >= h {
							continue
						}
						n := looks[yy*w+xx]
						inMargin := math.Abs(float64(dx)) <= 2 && math.Abs(float64(dy)) <= 1
						for _, c := range []RGB{n.Bg, n.Fg} {
							if c == n.Fg && (plain[yy*w+xx].Solid || n.Text == " ") {
								continue // another glyph of the content, or a plain space
							}
							switch {
							case inMargin && !plain[yy*w+xx].Solid && n.Bg != base:
								t.Fatalf("base %v: cell %d,%d beside text is %v, not the background", base, xx, yy, n.Bg)
							case own >= MinContrast && Contrast(l.Fg, c) < MinContrast:
								t.Fatalf("base %v: text at %d,%d (%v) has %.2f:1 against %v at %d,%d", base, x, y, l.Fg, Contrast(l.Fg, c), c, xx, yy)
							}
						}
					}
				}
			}
		}
		if bold < w*h/5 {
			t.Errorf("base %v: only %d bold cells: the scene is too timid", base, bold)
		}
	}
	// Peak is capped: a pure white canvas on black reaches at most 90 %.
	c := NewCanvas(10, 4, RGB{})
	Box(c, 0, 0, 10, 8, RGB{255, 255, 255}, 1)
	out := Inspect(Stage("", c, Spotlight{Base: RGB{}, Peak: 5}), 10, 4, RGB{255, 255, 255}, RGB{})
	for _, l := range out {
		if float64(l.Bg.R) > MaxScenePeak*255+1 {
			t.Fatalf("peak not capped: %v", l.Bg)
		}
	}
}

func TestStageWithoutBaseOrCanvas(t *testing.T) {
	content := bigScreen(60, 20)
	if got := Stage(content, loudCanvas(60, 20, RGB{}), Spotlight{}); got != Fit(content, 60, 20) {
		t.Error("no Base must draw no scene")
	}
	if got := Stage(content, nil, Spotlight{Base: RGB{}}); got != content {
		t.Error("nil canvas returns the content")
	}
	// Held text gets its card too.
	hold := lipgloss.Place(60, 20, lipgloss.Left, lipgloss.Top, "held")
	out := Inspect(Stage("", loudCanvas(60, 20, RGB{}), Spotlight{Base: RGB{}, Hold: []string{hold}}), 60, 20, RGB{255, 255, 255}, RGB{})
	if out[1].Bg != (RGB{}) || out[0].Text != " " {
		t.Errorf("held text has no card: %+v", out[1])
	}
	// Every line exactly w wide.
	for _, l := range strings.Split(Stage(bigScreen(80, 24), loudCanvas(80, 24, RGB{}), Spotlight{Base: RGB{}}), "\n") {
		if ansi.StringWidth(l) != 80 {
			t.Fatalf("line %d wide", ansi.StringWidth(l))
		}
	}
}

func TestInspect(t *testing.T) {
	s := "\x1b[38;2;1;2;3;48;5;196mx\x1b[m \x1b[7;31my\x1b[m"
	l := Inspect(s, 3, 1, RGB{9, 9, 9}, RGB{8, 8, 8})
	if l[0].Fg != (RGB{1, 2, 3}) || l[0].Bg != (RGB{255, 0, 0}) || l[0].Text != "x" {
		t.Errorf("cell 0: %+v", l[0])
	}
	if l[1].Fg != (RGB{9, 9, 9}) || l[1].Bg != (RGB{8, 8, 8}) || l[1].Solid {
		t.Errorf("cell 1: %+v", l[1])
	}
	if l[2].Fg != (RGB{8, 8, 8}) || l[2].Bg != (RGB{205, 0, 0}) {
		t.Errorf("cell 2 (reverse): %+v", l[2])
	}
}
