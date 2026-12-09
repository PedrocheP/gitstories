package fx

import (
	"image/color"
	"math"
)

// XCOrbit draws the same ellipse path as Orbit (radii rx, ry, the given
// width), pixel for pixel, but only visits the pixels near the path: on
// each row, the one or two short spans where the ring crosses it. Many
// large orbits then cost little more than their length.
func XCOrbit(c *Canvas, cx, cy, rx, ry, width float64, col color.Color, a float64) {
	if !(rx > 0) || !(ry > 0) {
		return
	}
	rgb := ToRGB(col)
	o := width/2 + 1
	k := math.Min(rx, ry)
	// Orbit paints nothing past |ρ−1|·k = o (ρ: the radius in units of the
	// ellipse), so only ρ within 1 ± e matters.
	e := o / k
	bx0, y0, bx1, y1 := c.box(cx-rx-o, cy-ry-o, cx+rx+o, cy+ry+o)
	for y := y0; y < y1; y++ {
		dy := (float64(y) + 0.5 - cy) / ry
		outer := (1+e)*(1+e) - dy*dy
		if outer < 0 {
			continue
		}
		xo := rx*math.Sqrt(outer) + 1
		xi := -1.0
		if inner := (1-e)*(1-e) - dy*dy; e < 1 && inner > 0 {
			xi = rx*math.Sqrt(inner) - 1
		}
		spans := [][2]float64{{cx - xo, cx + xo}}
		if xi > 0 {
			spans = [][2]float64{{cx - xo, cx - xi}, {cx + xi, cx + xo}}
		}
		for _, s := range spans {
			xa, _, xb, _ := c.box(s[0], 0, s[1], 0)
			for x := max(xa, bx0); x < min(xb, bx1); x++ {
				dx := (float64(x) + 0.5 - cx) / rx
				d := math.Abs(math.Sqrt(dx*dx+dy*dy)-1)*k - width/2
				c.paint(x, y, rgb, a*cover(d))
			}
		}
	}
}
