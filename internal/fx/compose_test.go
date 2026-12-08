package fx

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// knownScreen is a w×h screen with styled text in the middle, a styled
// space with a background (it shows, so it is content), wide characters and
// a footer.
func knownScreen(w, h int) string {
	title := lipgloss.NewStyle().Foreground(lipgloss.Color("#f5c2e7")).Bold(true).Render("2026 · your year")
	badge := lipgloss.NewStyle().Background(lipgloss.Color("#89b4fa")).Render("  ")
	body := lipgloss.JoinVertical(lipgloss.Center, title, "", "12 repos "+badge+" 日本語", "", "1,234 commits")
	screen := lipgloss.Place(w, h-1, lipgloss.Center, lipgloss.Center, body)
	footer := lipgloss.PlaceHorizontal(w, lipgloss.Center, lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render("1/11 → next"))
	return screen + "\n" + footer
}

func fullLayer(w, h int, c RGB) *Layer {
	l := NewLayer(w, h)
	for y := range h {
		for x := range w {
			l.Plot(x, y, '#', c, 1)
		}
	}
	return l
}

var fgRe = regexp.MustCompile(`38;2;(\d+);(\d+);(\d+)`)

// TestAttentionRule composes the loudest possible background (every cell,
// full intensity, pure red) under known content and checks the rule.
func TestAttentionRule(t *testing.T) {
	const w, h = 80, 24
	content := knownScreen(w, h)
	red := RGB{255, 0, 0}
	for _, a := range []Attention{
		{Base: RGB{}},
		{Base: RGB{}, Peak: 0.95, Calm: 0.9, Margin: -1}, // asks for too much: capped
	} {
		out := Compose(content, fullLayer(w, h, red), a)
		in, got := parseFrame(content, w, h), parseFrame(out, w, h)
		focus := []Rect{in.bounds()}
		if focus[0].Empty() {
			t.Fatal("no content found")
		}
		lines := strings.Split(out, "\n")
		if len(lines) != h {
			t.Fatalf("%d lines", len(lines))
		}
		for y, l := range lines {
			if ansi.StringWidth(l) != w {
				t.Fatalf("line %d is %d wide", y, ansi.StringWidth(l))
			}
		}
		an := a.norm()
		drawn := 0
		for y := range h {
			for x := range w {
				ic, oc := in.at(x, y), got.at(x, y)
				if ic.solid {
					// (a) content is never overwritten: same text, same style.
					if got.text(oc) != in.text(ic) || got.pens[oc.pen] != in.pens[ic.pen] {
						t.Fatalf("content cell %d,%d changed: %q %q → %q %q", x, y, in.text(ic), in.pens[ic.pen], got.text(oc), got.pens[oc.pen])
					}
					continue
				}
				if got.text(oc) == " " {
					continue
				}
				drawn++
				m := fgRe.FindStringSubmatch(got.pens[oc.pen])
				if m == nil || got.text(oc) != "#" {
					t.Fatalf("background cell %d,%d: %q %q", x, y, got.text(oc), got.pens[oc.pen])
				}
				r, _ := strconv.Atoi(m[1])
				level := float64(r) / 255
				// (c) never more than MaxPeak of the way to the colour.
				if level > MaxPeak+1.0/255 {
					t.Fatalf("cell %d,%d at %.3f of the way, cap is %v", x, y, level, MaxPeak)
				}
				// (b) the calm zone: inside the content's box plus the
				// margin, at most MaxCalm of the peak.
				fr := focus[0]
				inZone := x >= fr.X-2*an.Margin && x < fr.X+fr.W+2*an.Margin && y >= fr.Y-an.Margin && y < fr.Y+fr.H+an.Margin
				if inZone && level > MaxCalm*an.Peak+1.0/255 {
					t.Fatalf("cell %d,%d in the calm zone at %.3f (peak %.2f)", x, y, level, an.Peak)
				}
			}
		}
		if drawn < w*h/2 {
			t.Fatalf("only %d background cells drawn", drawn)
		}
		// Far from the content the background reaches its (capped) peak.
		if c := got.at(0, 0); !strings.Contains(got.pens[c.pen], strconv.Itoa(int(an.Peak*255+0.5))+";0;0") {
			t.Errorf("corner is %q, want the peak %.2f", got.pens[c.pen], an.Peak)
		}
	}
}

// TestTextIsKeptClear: no background glyph next to text on its row, nor in
// the small gaps between words and table columns.
func TestTextIsKeptClear(t *testing.T) {
	content := "          one two  three   four    five      \n" +
		"     " + lipgloss.NewStyle().Bold(true).Render("x") + "         日本         "
	out := ansi.Strip(Compose(content, fullLayer(46, 2, RGB{255, 0, 0}), Attention{Base: RGB{}, Peak: MaxPeak, Calm: MaxCalm}))
	lines := strings.Split(out, "\n")
	for y, l := range lines {
		rs := []rune(l)
		for x, r := range rs {
			if r != '#' {
				continue
			}
			for _, d := range []int{-1, 1} {
				if n := x + d; n >= 0 && n < len(rs) && rs[n] != ' ' && rs[n] != '#' {
					t.Errorf("row %d: background at %d touches %q:\n%s", y, x, rs[n], l)
				}
			}
		}
	}
	if !strings.Contains(lines[0], "one two  three   four") {
		t.Errorf("small gaps got background: %q", lines[0])
	}
	// "four" and "five" are 4 apart, more than Gap: background in between,
	// one cell clear on each side.
	if !strings.Contains(lines[0], "four ## five") || !strings.HasPrefix(lines[0], "######### one") {
		t.Errorf("wide gaps should show background: %q", lines[0])
	}
}

func TestComposeWithoutBaseOrLayer(t *testing.T) {
	content := knownScreen(60, 20)
	if got := Compose(content, fullLayer(60, 20, RGB{255, 0, 0}), Attention{}); got != Fit(content, 60, 20) {
		t.Error("no Base must draw no background")
	}
	if got := Compose(content, nil, Attention{Base: RGB{}}); got != content {
		t.Error("nil layer must return the content")
	}
	// Fit keeps the text exactly and pads every line.
	if a, b := ansi.Strip(Fit(content, 60, 20)), ansi.Strip(content); trimLines(a) != trimLines(b) {
		t.Errorf("Fit changed the text:\n%s\n---\n%s", a, b)
	}
}

func trimLines(s string) string {
	ls := strings.Split(s, "\n")
	for i := range ls {
		ls[i] = strings.TrimRight(ls[i], " ")
	}
	return strings.Join(ls, "\n")
}

func TestFocusOverridesBounds(t *testing.T) {
	a := Attention{Base: RGB{}}
	f := []Rect{{X: 10, Y: 5, W: 4, H: 2}}
	if s := a.Scale(11, 6, f); s != DefaultCalm {
		t.Errorf("inside: %v", s)
	}
	if s := a.Scale(70, 20, f); s != 1 {
		t.Errorf("far: %v", s)
	}
	prev := 0.0
	for x := 13; x < 40; x++ { // rises smoothly, never falls, away from the box
		s := a.Scale(x, 6, f)
		if s < prev {
			t.Fatalf("scale falls at x=%d", x)
		}
		prev = s
	}
	if a.Level(1, 70, 20, f) != DefaultPeak {
		t.Error("Level at full")
	}
}

func TestBounds(t *testing.T) {
	s := "\n   " + lipgloss.NewStyle().Bold(true).Render("ab") + "\n     c  \n"
	if got := Bounds(s); got != (Rect{3, 1, 3, 2}) {
		t.Errorf("Bounds = %+v", got)
	}
	if !Bounds("   \n  ").Empty() {
		t.Error("blank has no bounds")
	}
}
