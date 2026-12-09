package fx

import (
	"math"
	"testing"
)

// The wave-2B shapes: pure, safe at any size, and drawing where they say.

func xbDraw(c *Canvas) {
	col := RGB{200, 100, 50}
	XBCone(c, 5, -4, 30, 30, 0.2, 60, col, 0.8)
	XBRays(c, 20, 15, 12, 0.3, 3, 40, col, 0.5)
	XBRipples(c, 30, 15, 8, 4, 6, 1.4, 2.5, 30, []RGB{col, {10, 200, 90}}, 0.7)
	XBDrape(c, 0, func(y float64) float64 { return 6 + math.Sin(y/5) }, 0, 30, 2, Stops{col, RGB{255, 255, 255}}, 1)
	XBCurtain(c, 0, 60, func(x float64) float64 { return 10 - math.Abs(math.Sin(x/4)) }, 8, Stops{col, RGB{0, 0, 0}}, 1)
	XBLine(c, 3, 40, 50, 2, 1, col, 0.9)
	XBLine(c, 0, 20, 60, 21, 1, col, 0.9)
	XBTrace(c, 0, 60, func(x float64) float64 { return 25 + 3*math.Sin(x/3) }, 1.5, col, 1)
	XBPixelText(c, 4.3, 30.6, 2, "Añadir 42!", col, 0.5)
}

func TestXBShapesArePureAndSafe(t *testing.T) {
	for _, sz := range [][2]int{{0, 0}, {1, 1}, {60, 20}} {
		a, b := NewCanvas(sz[0], sz[1], RGB{}), NewCanvas(sz[0], sz[1], RGB{})
		xbDraw(a)
		xbDraw(b)
		for y := range a.PH() {
			for x := range a.PW() {
				pa, ka := a.Pixel(x, y)
				pb, kb := b.Pixel(x, y)
				if pa != pb || ka != kb {
					t.Fatalf("%v: pixel %d,%d differs", sz, x, y)
				}
			}
		}
	}
}

func TestXBShapesDrawWhereTheySay(t *testing.T) {
	col := RGB{255, 255, 255}
	paint := func(f func(c *Canvas)) *Canvas {
		c := NewCanvas(60, 30, RGB{})
		f(c)
		return c
	}
	at := func(c *Canvas, x, y int) float64 { _, a := c.Pixel(x, y); return a }

	c := paint(func(c *Canvas) { XBCone(c, 30, 0, 30, 50, 0.2, 55, col, 1) })
	if at(c, 30, 20) < 0.5 || at(c, 5, 20) != 0 {
		t.Error("cone: not along its axis only")
	}
	c = paint(func(c *Canvas) { XBRipples(c, 30, 30, 10, 5, 8, 2, 0, 25, []RGB{col}, 1) })
	if at(c, 30, 30) != 0 || at(c, 30+10+12, 30) < 0.5 {
		t.Error("ripples: a ring must sit half a gap out from the box, none inside it")
	}
	c = paint(func(c *Canvas) { XBCurtain(c, 0, 60, func(float64) float64 { return 20 }, 8, Stops{col}, 1) })
	if at(c, 10, 10) < 0.99 || at(c, 10, 30) != 0 {
		t.Error("curtain: must cover down to its bottom and no further")
	}
	c = paint(func(c *Canvas) { XBDrape(c, 60, func(float64) float64 { return 50 }, 0, 60, 2, Stops{col}, 1) })
	if at(c, 55, 10) < 0.99 || at(c, 40, 10) != 0 {
		t.Error("drape: must hang from the right edge to its inner edge")
	}
	c = paint(func(c *Canvas) { XBLine(c, 10, 0, 10, 60, 2, col, 1) })
	if at(c, 10, 30) < 0.99 || at(c, 14, 30) != 0 {
		t.Error("line: wrong place")
	}
	if w := XBPixelTextWidth("ab", 2); w != 14 {
		t.Errorf("text width %v", w)
	}
	c = paint(func(c *Canvas) { XBPixelText(c, 0, 0, 2, "I", col, 1) })
	if at(c, 0, 0) < 0.99 || at(c, 0, 3) != 0 || at(c, 2, 3) < 0.99 {
		t.Error("pixel text: 'I' is a bar on top and a stem in the middle")
	}
	// Rays: the same picture as Rays, without the trigonometry.
	a, b := NewCanvas(60, 30, RGB{}), NewCanvas(60, 30, RGB{})
	Rays(a, 30, 30, 14, 0.13, 3, 50, col, 0.8)
	XBRays(b, 30, 30, 14, 0.13, 3, 50, col, 0.8)
	for y := range a.PH() {
		for x := range a.PW() {
			if math.Abs(at(a, x, y)-at(b, x, y)) > 1e-3 {
				t.Fatalf("XBRays differs from Rays at %d,%d: %v vs %v", x, y, at(a, x, y), at(b, x, y))
			}
		}
	}
}
