package fx

import (
	"image/color"
	"math"
)

// Wave 2D primitives (the "rain" of the lines story and the "two
// mountains" of the vs-last-year story). Same contract as shapes.go: pixel
// coordinates, pure, anti-aliased, any canvas size (even 0×0) is fine.

// XDRand is a fixed pseudo-random number in 0…1 for (seed, i, k): the same
// arguments always give the same number (splitmix64).
func XDRand(seed, i uint64, k int) float64 {
	h := seed ^ (i+1)*0x9e3779b97f4a7c15 ^ uint64(k+1)*0xd1b54a32d192ed03
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return float64(h>>11) / (1 << 53)
}

// XDDrop is one streak of a glyph rain: a one-pixel-wide trail in column X
// whose head is at pixel row Head, moving down (Down) or up, with a tail
// Len pixels long behind it, and a glyph mark riding on the head.
type XDDrop struct {
	X, Head, Len float64
	Down         bool
	Trail        RGB     // the trail's colour
	Glyph        rune    // the mark on the head (0 = none)
	GlyphColor   RGB     // the mark's colour
	A            float64 // the trail's opacity at the head (0…1)
	GlyphA       float64 // the mark's opacity (0…1)
}

// XDTrails paints drops. Each trail brightens smoothly into its head (over
// 1.5 pixels ahead of it) and fades out along its tail, so a drop that
// moves a few pixels a second never switches a pixel on or off at once;
// its glyph glides from cell to cell.
func XDTrails(c *Canvas, drops []XDDrop) {
	ph := float64(c.PH())
	for _, d := range drops {
		if !(d.Len > 0) || math.IsNaN(d.Head) || d.X < 0 || d.X >= float64(c.W) {
			continue
		}
		x := int(d.X)
		dir := 1.0 // the tail lies above a falling head
		lo, hi := d.Head-d.Len-1, d.Head+2
		if !d.Down {
			dir = -1 // and below a rising one
			lo, hi = d.Head-2, d.Head+d.Len+1
		}
		y0, y1 := int(math.Max(math.Floor(lo), 0)), int(math.Min(math.Ceil(hi), ph))
		for y := y0; y < y1; y++ {
			u := (d.Head - (float64(y) + 0.5)) * dir // distance behind the head
			var k float64
			if u < 0 {
				k = Smoothstep(1 + u/1.5)
			} else {
				k = math.Pow(Clamp01(1-u/d.Len), 1.6)
			}
			c.paint(x, y, d.Trail, d.A*k)
		}
		if d.Glyph != 0 && d.GlyphA > 0 {
			c.splatMark(float64(x), d.Head/2-0.5, d.Glyph, d.GlyphColor, d.GlyphA)
		}
	}
}

// XDRidge fills under the curve top(x) (pixel row of the ridge at pixel
// column x) down to the bottom of the canvas. Its colour runs through stops
// from y0 (the first stop; e.g. the peak) to the bottom (the last).
func XDRidge(c *Canvas, top func(x float64) float64, y0 float64, stops Stops, a float64) {
	if top == nil || len(stops) == 0 || !(a > 0) {
		return
	}
	lut := gradientLUT(stops)
	ph := float64(c.PH())
	span := math.Max(ph-y0, 1)
	for x := range c.W {
		t := top(float64(x) + 0.5)
		if math.IsNaN(t) || t >= ph+1 {
			continue
		}
		_, ya, _, yb := c.box(0, t-1, 0, ph)
		for y := ya; y < yb; y++ {
			cy := float64(y) + 0.5
			c.paint(x, y, lut[int(Clamp01((cy-y0)/span)*255+0.5)], a*cover(t-cy))
		}
	}
}

// XDContours draws the contour lines of a ridge: thin horizontal lines
// every spacing pixels of height (counted up from the bottom), only inside
// the ridge, width pixels thick, like a topographic map.
func XDContours(c *Canvas, top func(x float64) float64, spacing, width float64, col color.Color, a float64) {
	if top == nil || !(spacing > 2) || !(width > 0) || !(a > 0) {
		return
	}
	rgb := ToRGB(col)
	ph := float64(c.PH())
	for x := range c.W {
		t := top(float64(x) + 0.5)
		if math.IsNaN(t) || t >= ph {
			continue
		}
		_, ya, _, yb := c.box(0, t, 0, ph)
		for y := ya; y < yb; y++ {
			cy := float64(y) + 0.5
			v := math.Mod(ph-cy, spacing)
			d := math.Min(v, spacing-v) - width/2 // distance to the nearest line
			c.paint(x, y, rgb, a*cover(d)*cover(t-cy+0.5))
		}
	}
}

// XDRidgeLine draws the outline of a ridge, width pixels thick (measured
// across the slope). dash > 0 breaks it into dashes dash pixels long with
// gaps of half that.
func XDRidgeLine(c *Canvas, top func(x float64) float64, width, dash float64, col color.Color, a float64) {
	if top == nil || !(width > 0) || !(a > 0) {
		return
	}
	rgb := ToRGB(col)
	for x := range c.W {
		px := float64(x) + 0.5
		if dash > 0 {
			v := math.Mod(px, dash*1.5)
			if v > dash {
				continue
			}
		}
		t := top(px)
		if math.IsNaN(t) {
			continue
		}
		slope := (top(px+0.5) - top(px-0.5))
		k := math.Sqrt(1 + slope*slope)
		reach := width/2*k + 1
		_, ya, _, yb := c.box(0, t-reach, 0, t+reach)
		for y := ya; y < yb; y++ {
			d := math.Abs(float64(y)+0.5-t)/k - width/2
			c.paint(x, y, rgb, a*cover(d))
		}
	}
}
