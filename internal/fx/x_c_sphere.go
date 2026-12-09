package fx

import (
	"image/color"
	"math"
)

// XCSphere fills a disc of radius r at cx, cy shaded as a ball lit from
// the direction lx, ly (pixels; it is normalised, 0, 0 = lit from the
// front): the side facing the light shows lit, the far side turns to dark,
// over a smooth terminator. A planet lit by its sun.
func XCSphere(c *Canvas, cx, cy, r, lx, ly float64, lit, dark color.Color, a float64) {
	if !(r > 0) {
		return
	}
	l, d := ToRGB(lit), ToRGB(dark)
	// The light in 3D: from the side given, a little in front of the ball.
	n := math.Hypot(lx, ly)
	if n > 0 {
		lx, ly = lx/n, ly/n
	}
	lz := 0.55
	k := 1 / math.Sqrt(lx*lx+ly*ly+lz*lz)
	lx, ly, lz = lx*k, ly*k, lz*k
	x0, y0, x1, y1 := c.box(cx-r-1, cy-r-1, cx+r+1, cy+r+1)
	for y := y0; y < y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x < x1; x++ {
			dx := float64(x) + 0.5 - cx
			dist := math.Sqrt(dx*dx + dy*dy)
			cv := cover(dist - r)
			if cv <= 0 {
				continue
			}
			u, v := dx/r, dy/r
			z := math.Sqrt(math.Max(0, 1-u*u-v*v))
			shade := Smoothstep((u*lx + v*ly + z*lz + 0.15) / 0.9)
			c.paint(x, y, blend(d, l, shade), a*cv)
		}
	}
}
