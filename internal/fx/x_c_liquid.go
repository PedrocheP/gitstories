package fx

import "math"

// xcReach is how far (in radii) a ball of XCLiquid pulls: its pull fades
// smoothly to nothing between 2 and xcReach radii.
const xcReach = 3.0

// XCLiquid draws metaballs like Blobs, as wax in a lava lamp: where balls
// come close they merge, and where they meet their colours flow into each
// other smoothly (a small ball inside a big one tints it softly instead of
// showing as a dot). The rim of the wax is a little deeper (by rim, 0…1)
// than its middle, so blobs read as round. Each ball pulls only within
// xcReach radii (fading out smoothly, so no seams), so on every row only
// the balls that reach it, and only the columns they reach, are visited.
func XCLiquid(c *Canvas, balls []Blob, rim, a float64) {
	if len(balls) == 0 || !(a > 0) {
		return
	}
	type ball struct{ x, y, r2, soft, reach, cr, cg, cb float64 }
	bs := make([]ball, 0, len(balls))
	for _, b := range balls {
		if !(b.R > 0) || math.IsNaN(b.X) || math.IsNaN(b.Y) || math.IsInf(b.X, 0) || math.IsInf(b.Y, 0) || math.IsInf(b.R, 0) {
			continue
		}
		bs = append(bs, ball{b.X, b.Y, b.R * b.R, 0.36 * b.R * b.R, xcReach * b.R, float64(b.Color.R), float64(b.Color.G), float64(b.Color.B)})
	}
	rim = Clamp01(rim)
	row := make([]int, 0, len(bs))
	for y := range c.PH() {
		py := float64(y) + 0.5
		row = row[:0]
		lo, hi := math.Inf(1), math.Inf(-1)
		for i := range bs {
			b := &bs[i]
			dy := py - b.y
			if math.Abs(dy) >= b.reach {
				continue
			}
			row = append(row, i)
			half := math.Sqrt(b.reach*b.reach - dy*dy)
			lo, hi = min(lo, b.x-half), max(hi, b.x+half)
		}
		if len(row) == 0 {
			continue
		}
		x0, _, x1, _ := c.box(lo, 0, hi, 0)
		for x := x0; x < x1; x++ {
			px := float64(x) + 0.5
			var f, wsum, r, g, bl float64
			for _, i := range row {
				b := &bs[i]
				dx, dy := px-b.x, py-b.y
				d2 := dx*dx + dy*dy
				u := d2 / b.r2 // (distance in radii)²
				if u >= xcReach*xcReach {
					continue
				}
				fall := 1.0
				if u > 4 {
					fall = 1 - Smoothstep((u-4)/(xcReach*xcReach-4))
				}
				f += fall / (u + 1e-9)
				w := fall * b.r2 / (d2 + b.soft) // finite at the centre: no dots
				w *= w
				wsum += w
				r += w * b.cr
				g += w * b.cg
				bl += w * b.cb
			}
			if f <= 0.8 || !(wsum > 0) {
				continue
			}
			k, depth := 1.0, 1.0
			if f < 1.2 {
				k = Smoothstep((f - 0.8) / 0.4)
			}
			if f < 3 { // deeper at the rim (field near the threshold), full inside
				depth = 1 - rim*(1-Smoothstep((f-1)/2))
			}
			c.paint(x, y, RGB{to8(float32(r / wsum * depth)), to8(float32(g / wsum * depth)), to8(float32(bl / wsum * depth))}, a*k)
		}
	}
}
