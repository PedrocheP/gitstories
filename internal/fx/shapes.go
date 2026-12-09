package fx

import (
	"image/color"
	"math"
)

// Shapes and fills for scenes. Every one draws into a *Canvas in pixel
// coordinates (x: 0…PW, y: 0…PH; a pixel is half a cell, about square, and
// pixel x, y covers x…x+1, y…y+1). Edges are anti-aliased over one pixel.
// Each takes a colour and an opacity a (0…1) and paints over what is there.
// They are pure: the same arguments always paint the same pixels, nothing
// outside the canvas is touched and any size (even 0×0) is fine.

// Point is a position in pixels.
type Point struct{ X, Y float64 }

// cover is how much of a pixel a shape covers whose edge is at signed
// distance d from the pixel's centre (negative = the centre is inside).
func cover(d float64) float64 { return Clamp01(0.5 - d) }

// Disc fills a circle of radius r centred at cx, cy.
func Disc(c *Canvas, cx, cy, r float64, col color.Color, a float64) {
	rgb := ToRGB(col)
	x0, y0, x1, y1 := c.box(cx-r-1, cy-r-1, cx+r+1, cy+r+1)
	for y := y0; y < y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x < x1; x++ {
			dx := float64(x) + 0.5 - cx
			c.paint(x, y, rgb, a*cover(math.Sqrt(dx*dx+dy*dy)-r))
		}
	}
}

// Ring draws a circle's outline of the given width, centred on radius r.
func Ring(c *Canvas, cx, cy, r, width float64, col color.Color, a float64) {
	rgb := ToRGB(col)
	o := r + width/2 + 1
	x0, y0, x1, y1 := c.box(cx-o, cy-o, cx+o, cy+o)
	for y := y0; y < y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x < x1; x++ {
			dx := float64(x) + 0.5 - cx
			c.paint(x, y, rgb, a*cover(math.Abs(math.Sqrt(dx*dx+dy*dy)-r)-width/2))
		}
	}
}

// Glow is a soft disc: full at the centre, fading smoothly to nothing at
// radius r. Good for halos around a sun or a spotlight's pool.
func Glow(c *Canvas, cx, cy, r float64, col color.Color, a float64) {
	if !(r > 0) {
		return
	}
	rgb := ToRGB(col)
	x0, y0, x1, y1 := c.box(cx-r, cy-r, cx+r, cy+r)
	for y := y0; y < y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x < x1; x++ {
			dx := float64(x) + 0.5 - cx
			k := 1 - Smoothstep(math.Sqrt(dx*dx+dy*dy)/r)
			c.paint(x, y, rgb, a*k*k)
		}
	}
}

// Rays is a sunburst: n soft wedges around cx, cy, from radius r0 (fading
// in) to r1 (fading out). turn (in turns, 0…1) rotates them: drive it with
// a slow clock (0.01–0.05 turns a second).
func Rays(c *Canvas, cx, cy float64, n int, turn, r0, r1 float64, col color.Color, a float64) {
	if n <= 0 || !(r1 > r0) {
		return
	}
	rgb := ToRGB(col)
	x0, y0, x1, y1 := c.box(cx-r1, cy-r1, cx+r1, cy+r1)
	spin := 2 * math.Pi * turn
	fadeIn := math.Max(r1-r0, 1) * 0.25
	for y := y0; y < y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x < x1; x++ {
			dx := float64(x) + 0.5 - cx
			d := math.Sqrt(dx*dx + dy*dy)
			if d < r0 || d >= r1 {
				continue
			}
			radial := Smoothstep((d-r0)/fadeIn) * (1 - Smoothstep((d-r0)/(r1-r0)))
			w := 0.5 + 0.5*math.Cos(float64(n)*(math.Atan2(dy, dx)-spin))
			c.paint(x, y, rgb, a*radial*Smoothstep((w-0.35)/0.5))
		}
	}
}

// gradientLUT samples stops at 256 points, so a full-screen gradient costs
// a table lookup per pixel.
func gradientLUT(stops Stops) *[256]RGB {
	var t [256]RGB
	for i := range t {
		t[i] = stops.At(float64(i) / 255)
	}
	return &t
}

// LinearGradient covers the whole canvas with stops, from the first at
// (x0, y0) to the last at (x1, y1) (clamped beyond).
func LinearGradient(c *Canvas, x0, y0, x1, y1 float64, stops Stops, a float64) {
	if len(stops) == 0 || !(a > 0) {
		return
	}
	lut := gradientLUT(stops)
	dx, dy := x1-x0, y1-y0
	n := dx*dx + dy*dy
	if !(n > 0) {
		n, dx, dy = 1, 0, 0
	}
	for y := range c.PH() {
		py := float64(y) + 0.5 - y0
		for x := range c.W {
			t := ((float64(x)+0.5-x0)*dx + py*dy) / n
			c.paint(x, y, lut[int(Clamp01(t)*255+0.5)], a)
		}
	}
}

// RadialGradient covers the whole canvas with stops, the first at cx, cy
// and the last at radius r and beyond.
func RadialGradient(c *Canvas, cx, cy, r float64, stops Stops, a float64) {
	if len(stops) == 0 || !(a > 0) || !(r > 0) {
		return
	}
	lut := gradientLUT(stops)
	for y := range c.PH() {
		dy := float64(y) + 0.5 - cy
		for x := range c.W {
			dx := float64(x) + 0.5 - cx
			c.paint(x, y, lut[int(Clamp01(math.Sqrt(dx*dx+dy*dy)/r)*255+0.5)], a)
		}
	}
}

// Waves fills under the curve y = y0 + amp·sin(2π·x/length + phase): to the
// bottom of the canvas, or only a band thick pixels deep when thick > 0.
// Rolling hills, a sea, a sine band.
func Waves(c *Canvas, y0, amp, length, phase, thick float64, col color.Color, a float64) {
	if !(length > 0) {
		return
	}
	rgb := ToRGB(col)
	ph := float64(c.PH())
	for x := range c.W {
		top := y0 + amp*math.Sin(2*math.Pi*(float64(x)+0.5)/length+phase)
		bottom := ph
		if thick > 0 {
			bottom = top + thick
		}
		_, ya, _, yb := c.box(0, top-1, 0, bottom+1)
		for y := ya; y < yb; y++ {
			cy := float64(y) + 0.5
			c.paint(x, y, rgb, a*cover(math.Max(top-cy, cy-bottom)))
		}
	}
}

// Blob is one ball of a metaball field.
type Blob struct {
	X, Y, R float64 // centre and radius, in pixels
	Color   RGB
}

// Blobs draws metaballs: liquid shapes that merge where balls come close.
// Each pixel takes the colours of the balls near it, weighted by their pull.
func Blobs(c *Canvas, balls []Blob, a float64) {
	if len(balls) == 0 {
		return
	}
	bx0, by0, bx1, by1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, b := range balls {
		bx0, by0 = min(bx0, b.X-2*b.R), min(by0, b.Y-2*b.R)
		bx1, by1 = max(bx1, b.X+2*b.R), max(by1, b.Y+2*b.R)
	}
	x0, y0, x1, y1 := c.box(bx0, by0, bx1, by1)
	for y := y0; y < y1; y++ {
		py := float64(y) + 0.5
		for x := x0; x < x1; x++ {
			px := float64(x) + 0.5
			var f, r, g, bl float64
			for _, b := range balls {
				dx, dy := px-b.X, py-b.Y
				w := b.R * b.R / (dx*dx + dy*dy + 1e-6)
				f += w
				r += w * float64(b.Color.R)
				g += w * float64(b.Color.G)
				bl += w * float64(b.Color.B)
			}
			k := Smoothstep((f - 0.8) / 0.4)
			if k <= 0 {
				continue
			}
			col := RGB{uint8(r / f), uint8(g / f), uint8(bl / f)}
			c.paint(x, y, col, a*k)
		}
	}
}

// Stripes covers the canvas with parallel stripes: angle (radians, 0 =
// vertical stripes), one stripe + gap every period pixels, duty the share of
// it that is stripe (0…1), phase (in periods) slides them.
func Stripes(c *Canvas, angle, period, duty, phase float64, col color.Color, a float64) {
	if !(period > 1) || !(duty > 0) {
		return
	}
	rgb := ToRGB(col)
	duty = math.Min(duty, 1)
	cs, sn := math.Cos(angle), math.Sin(angle)
	for y := range c.PH() {
		for x := range c.W {
			u := fmod(((float64(x)+0.5)*cs+(float64(y)+0.5)*sn)/period+phase, 1)
			var d float64 // signed distance to the nearest stripe edge, in pixels
			if u < duty {
				d = -math.Min(u, duty-u) * period
			} else {
				d = math.Min(u-duty, 1-u) * period
			}
			c.paint(x, y, rgb, a*cover(d))
		}
	}
}

// Box fills x0…x1 × y0…y1 (pixels), anti-aliased.
func Box(c *Canvas, x0, y0, x1, y1 float64, col color.Color, a float64) {
	rgb := ToRGB(col)
	ax, ay, bx, by := c.box(x0-1, y0-1, x1+1, y1+1)
	for y := ay; y < by; y++ {
		cy := float64(y) + 0.5
		dy := math.Max(y0-cy, cy-y1)
		for x := ax; x < bx; x++ {
			cx := float64(x) + 0.5
			c.paint(x, y, rgb, a*cover(math.Max(math.Max(x0-cx, cx-x1), dy)))
		}
	}
}

// Polygon fills a closed polygon (any winding, may be concave).
func Polygon(c *Canvas, pts []Point, col color.Color, a float64) {
	if len(pts) < 3 {
		return
	}
	rgb := ToRGB(col)
	bx0, by0, bx1, by1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range pts {
		bx0, by0, bx1, by1 = min(bx0, p.X), min(by0, p.Y), max(bx1, p.X), max(by1, p.Y)
	}
	x0, y0, x1, y1 := c.box(bx0-1, by0-1, bx1+1, by1+1)
	for y := y0; y < y1; y++ {
		py := float64(y) + 0.5
		for x := x0; x < x1; x++ {
			px := float64(x) + 0.5
			in := false
			d := math.Inf(1)
			for i := range pts {
				p, q := pts[i], pts[(i+1)%len(pts)]
				if (p.Y > py) != (q.Y > py) && px < (q.X-p.X)*(py-p.Y)/(q.Y-p.Y)+p.X {
					in = !in
				}
				d = math.Min(d, segDist(px, py, p, q))
			}
			if in {
				d = -d
			}
			c.paint(x, y, rgb, a*cover(d))
		}
	}
}

// Triangle fills the triangle p, q, r.
func Triangle(c *Canvas, p, q, r Point, col color.Color, a float64) {
	Polygon(c, []Point{p, q, r}, col, a)
}

// segDist is the distance from (px, py) to the segment p–q.
func segDist(px, py float64, p, q Point) float64 {
	dx, dy := q.X-p.X, q.Y-p.Y
	t := 0.0
	if n := dx*dx + dy*dy; n > 0 {
		t = Clamp01(((px-p.X)*dx + (py-p.Y)*dy) / n)
	}
	ex, ey := px-(p.X+t*dx), py-(p.Y+t*dy)
	return math.Sqrt(ex*ex + ey*ey)
}

// Skyline draws len(heights) bars side by side across x0…x1, standing on
// baseY, each heights[i] pixels tall, gap pixels apart.
func Skyline(c *Canvas, x0, x1, baseY float64, heights []float64, gap float64, col color.Color, a float64) {
	n := len(heights)
	if n == 0 || !(x1 > x0) {
		return
	}
	step := (x1 - x0) / float64(n)
	for i, h := range heights {
		if !(h > 0) {
			continue
		}
		l := x0 + float64(i)*step
		Box(c, l+gap/2, baseY-h, l+step-gap/2, baseY, col, a)
	}
}

// Halftone covers the canvas with a grid of dots every spacing pixels; the
// dot at x, y has radius size(x, y)·spacing/2 (size 0…1, clamped), so a
// size that falls off with distance reads as a printed gradient.
func Halftone(c *Canvas, spacing float64, size func(x, y float64) float64, col color.Color, a float64) {
	if !(spacing >= 2) || size == nil {
		return
	}
	rgb := ToRGB(col)
	for y := range c.PH() {
		py := float64(y) + 0.5
		gy := (math.Floor(py/spacing) + 0.5) * spacing
		for x := range c.W {
			px := float64(x) + 0.5
			gx := (math.Floor(px/spacing) + 0.5) * spacing
			r := Clamp01(size(gx, gy)) * spacing / 2
			if r <= 0 {
				continue
			}
			dx, dy := px-gx, py-gy
			c.paint(x, y, rgb, a*cover(math.Sqrt(dx*dx+dy*dy)-r))
		}
	}
}

// Orbit draws an ellipse path (radii rx, ry) of the given width.
func Orbit(c *Canvas, cx, cy, rx, ry, width float64, col color.Color, a float64) {
	if !(rx > 0) || !(ry > 0) {
		return
	}
	rgb := ToRGB(col)
	o := width/2 + 1
	x0, y0, x1, y1 := c.box(cx-rx-o, cy-ry-o, cx+rx+o, cy+ry+o)
	k := math.Min(rx, ry)
	for y := y0; y < y1; y++ {
		dy := (float64(y) + 0.5 - cy) / ry
		for x := x0; x < x1; x++ {
			dx := (float64(x) + 0.5 - cx) / rx
			d := math.Abs(math.Sqrt(dx*dx+dy*dy)-1)*k - width/2
			c.paint(x, y, rgb, a*cover(d))
		}
	}
}

// OrbitPoint is where a body at turn (0…1, clockwise from the right) sits
// on the ellipse of Orbit.
func OrbitPoint(cx, cy, rx, ry, turn float64) Point {
	s, co := math.Sincos(2 * math.Pi * turn)
	return Point{cx + rx*co, cy + ry*s}
}

// Noise is smooth value noise in 0…1: neighbouring points get close values
// and it changes at most once per unit, so sampling it at clock·speed moves
// no faster than speed cycles a second.
func Noise(x, y float64, seed uint64) float64 {
	fx, fy := math.Floor(x), math.Floor(y)
	ix, iy := int64(fx), int64(fy)
	tx, ty := fade(x-fx), fade(y-fy)
	a := Lerp(lattice(ix, iy, seed), lattice(ix+1, iy, seed), tx)
	b := Lerp(lattice(ix, iy+1, seed), lattice(ix+1, iy+1, seed), tx)
	return Lerp(a, b, ty)
}

// fade is the quintic smoothing of value noise (flat at 0 and 1).
func fade(t float64) float64 { return t * t * t * float64(t*float64(t*6-15)+10) }

// lattice is a fixed pseudo-random value in 0…1 for an integer point.
func lattice(x, y int64, seed uint64) float64 {
	h := seed ^ uint64(x)*0x9e3779b97f4a7c15 ^ uint64(y)*0xc2b2ae3d27d4eb4f
	h ^= h >> 30
	h *= 0xbf58476d1ce4e5b9
	h ^= h >> 27
	h *= 0x94d049bb133111eb
	h ^= h >> 31
	return float64(h>>11) / (1 << 53)
}

// Flames paints fire standing on baseY across x0…x1 (pixels), about height
// pixels tall, its tongues licking up and flickering slowly with clock.
// stops go from the hottest colour (at the base) to the tips.
func Flames(c *Canvas, seed uint64, clock, x0, x1, baseY, height float64, stops Stops, a float64) {
	if !(height > 0) || !(x1 > x0) || len(stops) == 0 {
		return
	}
	lut := gradientLUT(stops)
	span := x1 - x0
	ax, ay, bx, by := c.box(x0, baseY-1.6*height, x1, baseY)
	const rise = 0.9 // noise units a second: well under MaxHz
	for x := ax; x < bx; x++ {
		px := float64(x) + 0.5
		// Taper at both ends, and a slowly changing height per column.
		edge := Smoothstep(math.Min(px-x0, x1-px) / math.Max(span*0.08, 1))
		hx := height * edge * (0.6 + 0.55*Noise(px*0.06, clock*0.25, seed))
		if hx < 0.5 {
			continue
		}
		for y := ay; y < by; y++ {
			py := float64(y) + 0.5
			v := (baseY - py) / hx // 0 at the base, 1 at the column's top
			if v > 1.6 {
				continue
			}
			n := 0.65*Noise(px*0.11, py*0.09+clock*rise, seed+1) + 0.35*Noise(px*0.23+7, py*0.19+clock*rise+3, seed+2)
			u := v + 0.55*(n-0.5)
			k := 1 - Smoothstep((u-0.5)/0.5)
			if k <= 0 {
				continue
			}
			c.paint(x, y, lut[int(Clamp01(u)*255+0.5)], a*k)
		}
	}
}

// Sparks are embers: glyph marks that rise from baseY across x0…x1 (pixels)
// up to about rise pixels, swaying, fading in and out. count of them.
func Sparks(c *Canvas, seed uint64, clock, x0, x1, baseY, rise float64, count int, stops Stops) {
	if !(x1 > x0) || !(rise > 0) {
		return
	}
	for i := range count {
		r := newRng(seed, uint64(i))
		life := 4 + 4*r.float() // seconds
		start := r.float()
		k := math.Floor(clock/life + start)
		age := clock/life + start - k
		born := newRng(seed^uint64(k)*0x632be59bd9b4e019, uint64(i))
		x := x0 + born.float()*(x1-x0) + (1+2*r.float())*math.Sin(2*math.Pi*(age*0.6+r.float()))
		y := baseY - age*rise*(0.5+0.5*r.float())
		s := math.Sin(math.Pi * age)
		glyph := '·'
		if r.float() < 0.3 {
			glyph = '•'
		}
		c.splatMark(x, y/2, glyph, stops.At(age), (0.6+0.4*r.float())*s*math.Sqrt(s))
	}
}

var twinkleGlyphs = []rune("··∙∙+*")

// Starfield scatters stars as marks (about density per cell) that twinkle
// slowly, each at its own pace (one breath every 4–20 s).
func Starfield(c *Canvas, seed uint64, clock, density float64, col color.Color) {
	rgb := ToRGB(col)
	n := int(float64(c.W*c.H) * density)
	for i := range n {
		r := newRng(seed, uint64(i))
		x, y := r.intn(c.W), r.intn(c.H)
		hz := 0.05 + 0.2*r.float()
		low := 0.2 + 0.3*r.float()
		g := twinkleGlyphs[r.intn(len(twinkleGlyphs))]
		c.mark(x, y, g, rgb, low+(1-low)*Breathe(clock+r.float()/hz, hz))
	}
}
