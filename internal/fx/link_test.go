package fx

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var allKinds = []Kind{KindSlide, KindIris, KindStripes, KindBlinds, KindMorph, KindWipe, KindDissolve}

// TestLinksEnd: every kind, with and without motifs, both ways, starts on
// the old screen and ends on exactly the new one, fits w×h at every step
// and is deterministic.
func TestLinksEnd(t *testing.T) {
	const w, h = 60, 20
	a := knownScreen(w, h)
	b := lipgloss.Place(w, h, lipgloss.Left, lipgloss.Top, lipgloss.NewStyle().Foreground(lipgloss.Color("#a6e3a1")).Render("next story 日本"))
	fire := Motif{X: 30, Y: 36, R: 10, Color: RGB{246, 130, 60}, Set: true}
	sun := Motif{X: 45, Y: 12, R: 5, Color: RGB{249, 226, 175}, Set: true}
	for _, k := range allKinds {
		for _, l := range []Link{{Kind: k}, {Kind: k, From: fire, To: sun, Base: RGB{16, 19, 21}, Time: 0.45}} {
			for _, dir := range []Direction{Forward, Back} {
				if got := l.Play(a, b, w, h, 0, dir); got != Fit(a, w, h) {
					t.Errorf("%v at 0 is not the old screen", k)
				}
				if got := l.Play(a, b, w, h, 1, dir); got != Fit(b, w, h) {
					t.Errorf("%v at 1 is not the new screen", k)
				}
				changed := false
				for _, p := range []float64{-1, 0.01, 0.2, 0.5, 0.8, 0.99, 2} {
					out := l.Play(a, b, w, h, p, dir)
					lines := strings.Split(out, "\n")
					if len(lines) != h {
						t.Fatalf("%v p=%v: %d lines", k, p, len(lines))
					}
					for i, ln := range lines {
						if ansi.StringWidth(ln) != w {
							t.Fatalf("%v p=%v: line %d is %d wide", k, p, i, ansi.StringWidth(ln))
						}
					}
					if out != l.Play(a, b, w, h, p, dir) {
						t.Fatalf("%v p=%v not deterministic", k, p)
					}
					if p > 0 && p < 1 && out != Fit(a, w, h) && out != Fit(b, w, h) {
						changed = true
					}
				}
				if !changed {
					t.Errorf("%v shows no in-between frame", k)
				}
			}
		}
		if d := (Link{Kind: k, Time: 9}).Duration(); d != MaxLinkTime {
			t.Errorf("duration not capped: %v", d)
		}
	}
}

// TestMorphCarriesTheMotif: early in a morph the rim sits around the
// outgoing motif in its colour; late, around the incoming one in its colour.
func TestMorphCarriesTheMotif(t *testing.T) {
	const w, h = 80, 24
	blank := strings.Repeat("\n", h-1)
	fire := Motif{X: 40, Y: 44, R: 10, Color: RGB{246, 130, 60}, Set: true}
	sun := Motif{X: 60, Y: 12, R: 5, Color: RGB{249, 226, 175}, Set: true}
	l := Link{Kind: KindMorph, From: fire, To: sun, Base: RGB{}}
	early := Inspect(l.Play(blank, blank, w, h, 0.08, Forward), w, h, RGB{}, RGB{})
	if c := early[21*w+40]; c.Text == " " && c.Bg == (RGB{}) {
		t.Error("no disc over the fire early on")
	}
	if c := early[6*w+60]; c.Bg != (RGB{}) || c.Fg != (RGB{}) {
		t.Errorf("the sun's place is already coloured early: %+v", c)
	}
	late := Inspect(l.Play(blank, blank, w, h, 0.6, Forward), w, h, RGB{}, RGB{})
	warm := 0
	for _, c := range late {
		if c.Text != " " && Contrast(c.Fg, sun.Color) < 1.3 {
			warm++
		}
	}
	if warm == 0 {
		t.Error("late in the morph no rim has the incoming colour")
	}
}
