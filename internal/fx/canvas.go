package fx

import (
	"image/color"
	"math"
	"sync"
)

// Canvas is the picture of a scene: a bold, full-colour background for a
// whole screen. It has W×H cells, and each cell is two pixels stacked (top
// and bottom half), so pixels are W wide and 2H tall and about square: a
// circle drawn in pixel coordinates looks round on screen. Pixels start
// empty (showing Base) and are painted with an opacity, like layers in a
// paint program. On top of the pixels, each cell may carry a Mark: a
// decoration glyph (a star, an ember) drawn only where the content is blank.
//
// Stage puts a Canvas under a rendered screen with the spotlight rule.
type Canvas struct {
	W, H  int // cells; pixels are W × 2H
	Base  RGB // what an unpainted pixel shows: the screen's background
	px    []pixel
	marks []Mark
}

type pixel struct {
	r, g, b float32 // the colour so far (Base when nothing is painted)
	a       float32 // how much of it is paint (0 = untouched)
}

// Mark is a decoration glyph in one cell, above the pixels.
type Mark struct {
	Rune  rune    // single-width; 0 = none
	Color RGB     // full-strength colour
	Alpha float64 // 0…1
}

// NewCanvas makes an empty canvas of w×h cells over base.
func NewCanvas(w, h int, base color.Color) *Canvas {
	w, h = max(w, 0), max(h, 0)
	c := &Canvas{W: w, H: h, Base: ToRGB(base), px: make([]pixel, w*h*2), marks: make([]Mark, w*h)}
	c.Clear()
	return c
}

var canvasPool sync.Pool

// AcquireCanvas is NewCanvas reusing the memory of a canvas given back with
// Release: for code that paints one canvas per frame.
func AcquireCanvas(w, h int, base color.Color) *Canvas {
	w, h = max(w, 0), max(h, 0)
	if c, ok := canvasPool.Get().(*Canvas); ok && cap(c.px) >= w*h*2 && cap(c.marks) >= w*h {
		c.W, c.H, c.Base = w, h, ToRGB(base)
		c.px, c.marks = c.px[:w*h*2], c.marks[:w*h]
		c.Clear()
		return c
	}
	return NewCanvas(w, h, base)
}

// Release gives c back for AcquireCanvas to reuse; c must not be used
// afterwards.
func (c *Canvas) Release() { canvasPool.Put(c) }

// PW and PH are the canvas size in pixels.
func (c *Canvas) PW() int { return c.W }
func (c *Canvas) PH() int { return 2 * c.H }

// Clear empties every pixel and mark (to reuse a canvas).
func (c *Canvas) Clear() {
	b := pixel{float32(c.Base.R), float32(c.Base.G), float32(c.Base.B), 0}
	for i := range c.px {
		c.px[i] = b
	}
	clear(c.marks)
}

// Paint lays col over pixel x, y with opacity a (0…1). Outside the canvas,
// or at opacity 0, it does nothing.
func (c *Canvas) Paint(x, y int, col color.Color, a float64) { c.paint(x, y, ToRGB(col), a) }

func (c *Canvas) paint(x, y int, col RGB, a float64) {
	if x < 0 || y < 0 || x >= c.W || y >= 2*c.H || !(a > 0) {
		return
	}
	p := &c.px[y*c.W+x]
	if a >= 1 {
		*p = pixel{float32(col.R), float32(col.G), float32(col.B), 1}
		return
	}
	k := float32(a)
	p.r += (float32(col.R) - p.r) * k
	p.g += (float32(col.G) - p.g) * k
	p.b += (float32(col.B) - p.b) * k
	p.a += (1 - p.a) * k
}

// Pixel is the colour of pixel x, y (Base where unpainted) and how much
// paint it holds (0…1). Outside the canvas it is Base, 0.
func (c *Canvas) Pixel(x, y int) (RGB, float64) {
	if x < 0 || y < 0 || x >= c.W || y >= 2*c.H {
		return c.Base, 0
	}
	p := c.px[y*c.W+x]
	return RGB{to8(p.r), to8(p.g), to8(p.b)}, float64(p.a)
}

func to8(v float32) uint8 {
	switch {
	case v <= 0:
		return 0
	case v >= 255:
		return 255
	}
	return uint8(v + 0.5)
}

// Mark puts a decoration glyph in cell x, y; a stronger mark already there
// stays, so overlapping particles never add up to a flash.
func (c *Canvas) Mark(x, y int, r rune, col color.Color, a float64) {
	c.mark(x, y, r, ToRGB(col), a)
}

func (c *Canvas) mark(x, y int, r rune, col RGB, a float64) {
	if x < 0 || y < 0 || x >= c.W || y >= c.H || !(a > 0) || r == 0 {
		return
	}
	m := &c.marks[y*c.W+x]
	if a <= m.Alpha {
		return
	}
	*m = Mark{r, col, min(a, 1)}
}

// MarkAt is the mark in cell x, y (none outside the canvas).
func (c *Canvas) MarkAt(x, y int) Mark {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return Mark{}
	}
	return c.marks[y*c.W+x]
}

// splatMark is Mark at a fractional cell position, its opacity shared among
// the (up to) four cells around it, so a moving glyph glides.
func (c *Canvas) splatMark(x, y float64, r rune, col RGB, a float64) {
	if math.IsNaN(x) || math.IsNaN(y) || x < -1 || y < -1 || x >= float64(c.W) || y >= float64(c.H) {
		return
	}
	fx, fy := math.Floor(x), math.Floor(y)
	ix, iy := int(fx), int(fy)
	dx, dy := x-fx, y-fy
	c.mark(ix, iy, r, col, a*float64((1-dx)*(1-dy)))
	c.mark(ix+1, iy, r, col, a*float64(dx*(1-dy)))
	c.mark(ix, iy+1, r, col, a*float64((1-dx)*dy))
	c.mark(ix+1, iy+1, r, col, a*float64(dx*dy))
}

// box clips a pixel-space rectangle (x0, y0 inclusive; x1, y1 exclusive)
// to the canvas.
func (c *Canvas) box(x0, y0, x1, y1 float64) (int, int, int, int) {
	clampI := func(v float64, hi int) int {
		switch {
		case math.IsNaN(v) || v < 0:
			return 0
		case v > float64(hi):
			return hi
		}
		return int(v)
	}
	return clampI(math.Floor(x0), c.W), clampI(math.Floor(y0), 2*c.H), clampI(math.Ceil(x1), c.W), clampI(math.Ceil(y1), 2*c.H)
}
