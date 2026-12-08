package fx

import (
	"image/color"
	"math"
)

// Cell is one character of a background Layer.
type Cell struct {
	Rune      rune    // a single-width character; 0 = empty
	Color     RGB     // the full-strength colour (usually a theme colour)
	Intensity float64 // 0 (invisible) … 1 (full); Compose turns it into a faint blend
}

// Layer is a grid of background cells, W×H, row by row. Effects draw into it
// (Plot, Splat) with full theme colours and an intensity; Compose decides how
// faint that ends up on screen. The zero Layer is empty and valid.
type Layer struct {
	W, H  int
	Cells []Cell
}

// NewLayer makes an empty w×h layer.
func NewLayer(w, h int) *Layer {
	w, h = max(w, 0), max(h, 0)
	return &Layer{W: w, H: h, Cells: make([]Cell, w*h)}
}

// Clear empties every cell, keeping the size (to reuse a layer).
func (l *Layer) Clear() { clear(l.Cells) }

// At is the cell at x, y; outside the layer it is empty.
func (l *Layer) At(x, y int) Cell {
	if x < 0 || y < 0 || x >= l.W || y >= l.H {
		return Cell{}
	}
	return l.Cells[y*l.W+x]
}

// Plot draws r at x, y with colour c at intensity (0…1). Where the cell
// already holds something brighter, that stays: overlapping particles never
// add up to a flash. Outside the layer, or at intensity 0, it does nothing.
func (l *Layer) Plot(x, y int, r rune, c color.Color, intensity float64) {
	l.plot(x, y, r, ToRGB(c), intensity)
}

func (l *Layer) plot(x, y int, r rune, c RGB, intensity float64) {
	if x < 0 || y < 0 || x >= l.W || y >= l.H || !(intensity > 0) {
		return
	}
	i := y*l.W + x
	if intensity <= l.Cells[i].Intensity {
		return
	}
	l.Cells[i] = Cell{Rune: r, Color: c, Intensity: min(intensity, 1)}
}

// Splat draws a particle at a fractional position, sharing its intensity
// between the (up to) four cells around it. A particle that moves with Splat
// fades from cell to cell instead of jumping, so no cell blinks as it passes.
func (l *Layer) Splat(x, y float64, r rune, c color.Color, intensity float64) {
	l.splat(x, y, r, ToRGB(c), intensity)
}

func (l *Layer) splat(x, y float64, r rune, c RGB, intensity float64) {
	if math.IsNaN(x) || math.IsNaN(y) || x < -1 || y < -1 || x >= float64(l.W) || y >= float64(l.H) {
		return
	}
	fx, fy := math.Floor(x), math.Floor(y)
	ix, iy := int(fx), int(fy)
	dx, dy := x-fx, y-fy
	l.plot(ix, iy, r, c, intensity*float64((1-dx)*(1-dy)))
	l.plot(ix+1, iy, r, c, intensity*float64(dx*(1-dy)))
	l.plot(ix, iy+1, r, c, intensity*float64((1-dx)*dy))
	l.plot(ix+1, iy+1, r, c, intensity*float64(dx*dy))
}
