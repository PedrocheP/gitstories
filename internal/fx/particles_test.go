package fx

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/exp/golden"
)

var testStops = Stops{RGB{245, 194, 231}, RGB{137, 180, 250}, RGB{166, 227, 161}}

// effects are every background effect, as func(layer, seed, clock).
var effects = map[string]func(l *Layer, seed uint64, clock float64){
	"rain":   func(l *Layer, s uint64, c float64) { Rain(l, s, c, testStops[1]) },
	"stars":  func(l *Layer, s uint64, c float64) { Stars(l, s, c, testStops[0]) },
	"embers": func(l *Layer, s uint64, c float64) { Embers(l, s, c, testStops) },
	"aurora": func(l *Layer, s uint64, c float64) { Aurora(l, s, c, testStops) },
	"confetti": func(l *Layer, s uint64, c float64) {
		Confetti(l, s, math.Mod(c, 6), float64(l.W)/2, float64(l.H)/2, testStops)
	},
}

func draw(name string, w, h int, seed uint64, clock float64) *Layer {
	l := NewLayer(w, h)
	effects[name](l, seed, clock)
	return l
}

func TestEffectsAreDeterministic(t *testing.T) {
	for name := range effects {
		for _, clock := range []float64{0, 1.37, 42.5, 3600.25} {
			a, b := draw(name, 120, 40, 7, clock), draw(name, 120, 40, 7, clock)
			if !reflect.DeepEqual(a, b) {
				t.Errorf("%s at %v: two draws differ", name, clock)
			}
			lit := 0
			for _, c := range a.Cells {
				if c.Intensity > 0 {
					lit++
				}
				if c.Intensity > 1 || c.Intensity < 0 || math.IsNaN(c.Intensity) {
					t.Fatalf("%s: intensity %v", name, c.Intensity)
				}
			}
			if lit == 0 && !(name == "confetti" && (clock == 0 || clock > 5)) {
				t.Errorf("%s at %v draws nothing", name, clock)
			}
		}
		// Another seed, another picture.
		if reflect.DeepEqual(draw(name, 120, 40, 7, 1.37), draw(name, 120, 40, 8, 1.37)) {
			t.Errorf("%s ignores its seed", name)
		}
		// Tiny and empty layers are fine.
		for _, sz := range [][2]int{{0, 0}, {1, 1}, {3, 2}} {
			draw(name, sz[0], sz[1], 1, 2.5)
		}
	}
}

// TestEffectsDoNotFlash checks rule (d): sampled at 60 fps for several
// seconds, no cell's intensity changes faster than a 3 Hz full-swing sine
// would (π·3 per second), at any size.
func TestEffectsDoNotFlash(t *testing.T) {
	const fps = 60.0
	limit := math.Pi*MaxHz + 0.5 // a little slack for sampling
	for name := range effects {
		for _, sz := range [][2]int{{80, 24}, {200, 60}} {
			var prev *Layer
			worst := 0.0
			for f := range int(6 * fps) {
				l := draw(name, sz[0], sz[1], 11, 0.3+float64(f)/fps)
				if prev != nil {
					for i, c := range l.Cells {
						worst = max(worst, math.Abs(c.Intensity-prev.Cells[i].Intensity)*fps)
					}
				}
				prev = l
			}
			t.Logf("%s %v: worst %.2f/s", name, sz, worst)
			if worst > limit {
				t.Errorf("%s %v: brightness changes at %.1f/s, limit %.1f", name, sz, worst, limit)
			}
		}
	}
}

// TestEffectFrames keeps one frame of each effect as text in testdata (only
// where something is drawn, not colours, so it reads the same everywhere).
func TestEffectFrames(t *testing.T) {
	for name := range effects {
		t.Run(name, func(t *testing.T) {
			l := draw(name, 80, 24, 2026, 2.37)
			var b strings.Builder
			for y := range l.H {
				for x := range l.W {
					c := l.At(x, y)
					if c.Rune == 0 || c.Intensity < 0.1 {
						b.WriteByte(' ')
						continue
					}
					b.WriteRune(c.Rune)
				}
				b.WriteByte('\n')
			}
			golden.RequireEqual(t, trimLines(b.String()))
		})
	}
}
