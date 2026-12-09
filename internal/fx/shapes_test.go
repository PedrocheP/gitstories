package fx

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/charmbracelet/x/exp/golden"
)

var (
	sceneBase  = RGB{26, 27, 38}
	fireStops  = Stops{RGB{255, 240, 180}, RGB{249, 226, 175}, RGB{246, 182, 171}, RGB{243, 139, 168}, RGB{120, 40, 60}}
	shapeColor = RGB{137, 180, 250}
)

// shapes are every primitive, drawn on a canvas sized by the caller, as a
// function of a seed and a clock.
var shapes = map[string]func(c *Canvas, seed uint64, clock float64){
	"disc": func(c *Canvas, _ uint64, t float64) {
		Disc(c, float64(c.PW())/2+3*math.Sin(t), float64(c.PH())/2, float64(c.PH())/3, shapeColor, 1)
	},
	"ring": func(c *Canvas, _ uint64, t float64) {
		Ring(c, float64(c.PW())/2, float64(c.PH())/2, float64(c.PH())/3+math.Sin(t), 2, shapeColor, 1)
	},
	"glow": func(c *Canvas, _ uint64, _ float64) {
		Glow(c, float64(c.PW())/2, float64(c.PH())/2, float64(c.PH())/2, shapeColor, 1)
	},
	"rays": func(c *Canvas, _ uint64, t float64) {
		Rays(c, float64(c.PW())/2, float64(c.PH()), 12, t*0.03, 4, float64(c.PW()), shapeColor, 1)
	},
	"linear": func(c *Canvas, _ uint64, _ float64) {
		LinearGradient(c, 0, 0, 0, float64(c.PH()), fireStops, 1)
	},
	"radial": func(c *Canvas, _ uint64, _ float64) {
		RadialGradient(c, float64(c.PW())/2, float64(c.PH())/2, float64(c.PW())/2, fireStops, 1)
	},
	"waves": func(c *Canvas, _ uint64, t float64) {
		Waves(c, float64(c.PH())*0.7, 3, 30, t*0.3, 0, shapeColor, 1)
	},
	"band": func(c *Canvas, _ uint64, t float64) {
		Waves(c, float64(c.PH())*0.4, 4, 50, t*0.3, 5, shapeColor, 1)
	},
	"blobs": func(c *Canvas, s uint64, t float64) {
		w, h := float64(c.PW()), float64(c.PH())
		Blobs(c, []Blob{
			{w * (0.35 + 0.05*math.Sin(t*0.4)), h * 0.5, h * 0.22, RGB{0, 173, 216}},
			{w * 0.55, h * (0.45 + 0.05*math.Cos(t*0.3)), h * 0.18, RGB{243, 139, 168}},
			{w * 0.7, h * 0.6, h * 0.12, RGB{166, 227, 161}},
		}, 1)
	},
	"stripes": func(c *Canvas, _ uint64, t float64) {
		Stripes(c, math.Pi/4, 12, 0.4, t*0.1, shapeColor, 1)
	},
	"triangle": func(c *Canvas, _ uint64, _ float64) {
		w, h := float64(c.PW()), float64(c.PH())
		Triangle(c, Point{w * 0.2, h * 0.9}, Point{w * 0.5, h * 0.1}, Point{w * 0.8, h * 0.9}, shapeColor, 1)
	},
	"skyline": func(c *Canvas, _ uint64, t float64) {
		h := float64(c.PH())
		hs := make([]float64, 12)
		for i := range hs {
			hs[i] = h * (0.2 + 0.05*float64(i%5)) * Smoothstep(t/2)
		}
		Skyline(c, 0, float64(c.PW()), h, hs, 2, shapeColor, 1)
	},
	"flames": func(c *Canvas, s uint64, t float64) {
		Flames(c, s, t, 0, float64(c.PW()), float64(c.PH()), float64(c.PH())*0.6, fireStops, 1)
	},
	"halftone": func(c *Canvas, _ uint64, _ float64) {
		w := float64(c.PW())
		Halftone(c, 6, func(x, _ float64) float64 { return x / w }, shapeColor, 1)
	},
	"orbit": func(c *Canvas, _ uint64, _ float64) {
		Orbit(c, float64(c.PW())/2, float64(c.PH())/2, float64(c.PW())/3, float64(c.PH())/4, 1.5, shapeColor, 1)
	},
	"stars": func(c *Canvas, s uint64, t float64) {
		Starfield(c, s, t, 0.03, RGB{230, 230, 255})
	},
	"sparks": func(c *Canvas, s uint64, t float64) {
		Sparks(c, s, t, 0, float64(c.PW()), float64(c.PH()), float64(c.PH())*0.8, 30, fireStops)
	},
}

func drawShape(name string, w, h int, seed uint64, clock float64) *Canvas {
	c := NewCanvas(w, h, sceneBase)
	shapes[name](c, seed, clock)
	return c
}

// TestShapes: every primitive is deterministic, stays inside the canvas,
// keeps opacities in 0…1, draws something at a normal size and survives
// tiny and empty canvases.
func TestShapes(t *testing.T) {
	for name := range shapes {
		for _, clock := range []float64{0, 1.37, 42.5} {
			a, b := drawShape(name, 80, 24, 7, clock), drawShape(name, 80, 24, 7, clock)
			if !reflect.DeepEqual(a, b) {
				t.Errorf("%s at %v: two draws differ", name, clock)
			}
			if len(a.px) != 80*48 || len(a.marks) != 80*24 {
				t.Fatalf("%s: canvas resized", name)
			}
			painted := 0
			for _, p := range a.px {
				if p.a < 0 || p.a > 1.0001 || math.IsNaN(float64(p.a)) {
					t.Fatalf("%s: opacity %v", name, p.a)
				}
				if p.a > 0.01 {
					painted++
				}
			}
			for _, m := range a.marks {
				if m.Alpha < 0 || m.Alpha > 1 || math.IsNaN(m.Alpha) {
					t.Fatalf("%s: mark alpha %v", name, m.Alpha)
				}
				if m.Alpha > 0.01 {
					painted++
				}
			}
			if painted == 0 && !(name == "skyline" && clock == 0) {
				t.Errorf("%s at %v paints nothing", name, clock)
			}
		}
		for _, sz := range [][2]int{{0, 0}, {1, 1}, {3, 2}, {2, 7}} {
			drawShape(name, sz[0], sz[1], 1, 2.5)
		}
	}
	// Seeded shapes change with the seed.
	for _, name := range []string{"flames", "stars", "sparks"} {
		if reflect.DeepEqual(drawShape(name, 80, 24, 7, 1.37), drawShape(name, 80, 24, 8, 1.37)) {
			t.Errorf("%s ignores its seed", name)
		}
	}
}

func TestNoise(t *testing.T) {
	prev := Noise(0, 0.3, 3)
	for i := 1; i < 2000; i++ {
		x := float64(i) * 0.01
		v := Noise(x, 0.3, 3)
		if v < 0 || v > 1 {
			t.Fatalf("noise %v out of range", v)
		}
		if math.Abs(v-prev) > 0.05 {
			t.Fatalf("noise jumps at %v: %v → %v", x, prev, v)
		}
		prev = v
	}
	if Noise(1.5, 2.5, 1) == Noise(1.5, 2.5, 2) {
		t.Error("noise ignores its seed")
	}
}

// TestShapeFrames keeps one frame of some shapes as text in testdata: the
// paint coverage as a density ramp and the marks' glyphs, no colours, at a
// fixed clock, so it reads the same everywhere.
func TestShapeFrames(t *testing.T) {
	const ramp = " .:+#"
	for _, name := range []string{"flames", "rays", "blobs", "triangle", "orbit", "stars"} {
		t.Run(name, func(t *testing.T) {
			c := drawShape(name, 80, 24, 2026, 2.37)
			var b strings.Builder
			for y := range c.H {
				for x := range c.W {
					if m := c.MarkAt(x, y); m.Alpha >= 0.3 {
						b.WriteRune(m.Rune)
						continue
					}
					_, top := c.Pixel(x, 2*y)
					_, bot := c.Pixel(x, 2*y+1)
					b.WriteByte(ramp[min(int((top+bot)/2*4+0.5), 4)])
				}
				b.WriteByte('\n')
			}
			golden.RequireEqual(t, trimLines(b.String()))
		})
	}
}

func TestCanvasPaint(t *testing.T) {
	c := NewCanvas(4, 2, RGB{0, 0, 0})
	c.Paint(1, 1, RGB{200, 100, 0}, 0.5)
	if col, a := c.Pixel(1, 1); col != (RGB{100, 50, 0}) || a != 0.5 {
		t.Errorf("half paint: %v %v", col, a)
	}
	c.Paint(1, 1, RGB{10, 20, 30}, 1)
	if col, a := c.Pixel(1, 1); col != (RGB{10, 20, 30}) || a != 1 {
		t.Errorf("full paint: %v %v", col, a)
	}
	if col, a := c.Pixel(9, 9); col != c.Base || a != 0 {
		t.Error("outside is Base")
	}
	c.Mark(0, 0, '*', RGB{1, 1, 1}, 0.7)
	c.Mark(0, 0, '.', RGB{1, 1, 1}, 0.2) // weaker: ignored
	if m := c.MarkAt(0, 0); m.Rune != '*' {
		t.Errorf("mark %q", m.Rune)
	}
	c.Clear()
	if _, a := c.Pixel(1, 1); a != 0 || c.MarkAt(0, 0).Rune != 0 {
		t.Error("Clear")
	}
}

// TestShapesDoNotFlash: sampled at 60 fps for 6 s, no pixel or mark of an
// animated primitive swings in luminance more than 2·MaxHz times a second.
func TestShapesDoNotFlash(t *testing.T) {
	const fps = 60.0
	for _, name := range []string{"flames", "rays", "waves", "band", "blobs", "stripes", "stars", "sparks", "disc", "ring"} {
		for _, sz := range [][2]int{{80, 24}, {200, 60}} {
			w, h := sz[0], sz[1]
			n := int(6 * fps)
			px := make([][]float64, w*h*2)
			mk := make([][]float64, w*h)
			for f := range n {
				c := drawShape(name, w, h, 11, 0.3+float64(f)/fps)
				for i := range px {
					col, _ := c.Pixel(i%w, i/w)
					px[i] = append(px[i], lum(col))
				}
				for i := range mk {
					m := c.MarkAt(i%w, i/w)
					mk[i] = append(mk[i], m.Alpha*lum(m.Color))
				}
			}
			worst := 0
			for _, s := range append(px, mk...) {
				worst = max(worst, Swings(s, fps))
			}
			t.Logf("%s %v: worst %d swings/s", name, sz, worst)
			if worst > 2*MaxHz {
				t.Errorf("%s %v: %d luminance swings in a second, limit %v", name, sz, worst, 2*MaxHz)
			}
		}
	}
}

func TestSwings(t *testing.T) {
	sine := func(hz float64) []float64 {
		s := make([]float64, 240)
		for i := range s {
			s[i] = 0.5 + 0.4*math.Sin(2*math.Pi*hz*float64(i)/60)
		}
		return s
	}
	if n := Swings(sine(1), 60); n < 2 || n > 3 { // two swings a cycle, plus the edge of the window
		t.Errorf("1 Hz: %d swings", n)
	}
	if n := Swings(sine(5), 60); n < 9 {
		t.Errorf("5 Hz: %d swings", n)
	}
	if n := Swings([]float64{0.2, 0.25, 0.22, 0.27}, 60); n != 0 {
		t.Errorf("small wobble: %d", n)
	}
}
