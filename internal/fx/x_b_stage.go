package fx

import (
	"image/color"
	"math"
	"unicode"
)

// Shapes for the persona "stage" and the words "cloud" scenes (wave 2B).
// Like shapes.go: pixel coordinates, anti-aliased edges, pure, any size.
// The XB prefix keeps them apart from the other scenes' additions.

// XBCone is a soft beam of light from (sx, sy) towards (tx, ty): a cone
// half radians wide on each side, its edges feathered, fading out over the
// last 40 % of length pixels. A stage spotlight.
func XBCone(c *Canvas, sx, sy, tx, ty, half, length float64, col color.Color, a float64) {
	dx, dy := tx-sx, ty-sy
	n := math.Hypot(dx, dy)
	if !(n > 0) || !(half > 0) || !(length > 0) || !(a > 0) {
		return
	}
	dx, dy = dx/n, dy/n
	half = math.Min(half, 1.4)
	tan := math.Tan(half)
	// The cone's bounding box: the source and its two far corners.
	w := length * tan / math.Cos(half)
	px, py := -dy, dx
	ex, ey := sx+dx*length, sy+dy*length
	x0 := math.Min(sx, math.Min(ex-px*w, ex+px*w))
	x1 := math.Max(sx, math.Max(ex-px*w, ex+px*w))
	y0 := math.Min(sy, math.Min(ey-py*w, ey+py*w))
	y1 := math.Max(sy, math.Max(ey-py*w, ey+py*w))
	ax, ay, bx, by := c.box(x0, y0, x1, y1)
	rgb := ToRGB(col)
	for y := ay; y < by; y++ {
		vy := float64(y) + 0.5 - sy
		for x := ax; x < bx; x++ {
			vx := float64(x) + 0.5 - sx
			along := vx*dx + vy*dy
			if along <= 0 || along >= length {
				continue
			}
			t := math.Abs(vx*dy-vy*dx) / (along * tan)
			if t >= 1 {
				continue
			}
			k := 1 - Smoothstep((t-0.35)/0.65)
			k *= 1 - Smoothstep((along-0.6*length)/(0.4*length))
			c.paint(x, y, rgb, a*k)
		}
	}
}

// XBRays is Rays (the same sunburst, the same arguments) without a
// trigonometric call per pixel: the wedges come from the n-th power of the
// pixel's direction as a complex number, so a full-screen burst is cheap.
func XBRays(c *Canvas, cx, cy float64, n int, turn, r0, r1 float64, col color.Color, a float64) {
	if n <= 0 || !(r1 > r0) || !(a > 0) {
		return
	}
	rgb := ToRGB(col)
	x0, y0, x1, y1 := c.box(cx-r1, cy-r1, cx+r1, cy+r1)
	sr, cr := math.Sincos(-2 * math.Pi * turn * float64(n)) // e^{-i·n·spin}
	fadeIn := math.Max(r1-r0, 1) * 0.25
	for y := y0; y < y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x < x1; x++ {
			dx := float64(x) + 0.5 - cx
			d := math.Sqrt(dx*dx + dy*dy)
			if d < r0 || d >= r1 || d == 0 {
				continue
			}
			// (dx + i·dy)/d to the n-th power: cos and sin of n·θ.
			ur, ui := dx/d, dy/d
			pr, pi := 1.0, 0.0
			for k := n; k > 0; k >>= 1 {
				if k&1 == 1 {
					pr, pi = pr*ur-pi*ui, pr*ui+pi*ur
				}
				ur, ui = ur*ur-ui*ui, 2*ur*ui
			}
			radial := Smoothstep((d-r0)/fadeIn) * (1 - Smoothstep((d-r0)/(r1-r0)))
			w := 0.5 + 0.5*(pr*cr-pi*sr) // cos(n·(θ − spin))
			c.paint(x, y, rgb, a*radial*Smoothstep((w-0.35)/0.5))
		}
	}
}

// XBRipples are rings spreading out from a box (centre cx, cy, half sizes
// hx, hy, in pixels): rounded rectangles hugging it near and rounder
// further out, gap pixels apart, width wide, pushed outward by phase pixels
// (drive it with a slow clock). Each ring keeps one of cols, in turn; they
// fade out by reach pixels from the box and in over the first gap.
func XBRipples(c *Canvas, cx, cy, hx, hy, gap, width, phase, reach float64, cols []RGB, a float64) {
	if len(cols) == 0 || !(gap > 1) || !(width > 0) || !(reach > 0) || !(a > 0) {
		return
	}
	hx, hy = math.Max(hx, 0), math.Max(hy, 0)
	ax, ay, bx, by := c.box(cx-hx-reach, cy-hy-reach, cx+hx+reach, cy+hy+reach)
	for y := ay; y < by; y++ {
		qy := math.Max(math.Abs(float64(y)+0.5-cy)-hy, 0)
		for x := ax; x < bx; x++ {
			qx := math.Max(math.Abs(float64(x)+0.5-cx)-hx, 0)
			s := math.Sqrt(qx*qx + qy*qy)
			if s <= 0 || s >= reach {
				continue
			}
			u := (s - phase) / gap
			k := math.Floor(u)
			d := math.Abs(u-k-0.5) * gap
			cv := cover(d - width/2)
			if cv <= 0 {
				continue
			}
			i := int(k) % len(cols)
			if i < 0 {
				i += len(cols)
			}
			fade := Smoothstep(s/gap) * (1 - Smoothstep(s/reach))
			c.paint(x, y, cols[i], a*cv*fade)
		}
	}
}

// XBDrape is a side curtain: it hangs from y0 to y1, from the screen edge
// at xOuter to its inner edge at edge(y) (either side of xOuter), shaded
// with folds vertical folds across its width, from the first stop (in the
// fold) to the last (on its crest).
func XBDrape(c *Canvas, xOuter float64, edge func(y float64) float64, y0, y1, folds float64, stops Stops, a float64) {
	if edge == nil || len(stops) == 0 || !(y1 > y0) || !(a > 0) {
		return
	}
	lut := gradientLUT(stops)
	_, ya, _, yb := c.box(0, y0-1, 0, y1+1)
	for y := ya; y < yb; y++ {
		cy := float64(y) + 0.5
		vy := cover(math.Max(y0-cy, cy-y1))
		e := edge(cy)
		w := math.Abs(e - xOuter)
		if vy <= 0 || !(w > 0) {
			continue
		}
		xa, _, xb, _ := c.box(math.Min(xOuter, e)-1, 0, math.Max(xOuter, e)+1, 0)
		for x := xa; x < xb; x++ {
			d := math.Abs(float64(x) + 0.5 - xOuter)
			k := cover(d - w)
			if k <= 0 {
				continue
			}
			shade := 0.5 + 0.5*math.Cos(2*math.Pi*folds*math.Min(d/w, 1))
			c.paint(x, y, lut[int(shade*255+0.5)], a*k*vy)
		}
	}
}

// XBCurtain is a curtain across x0…x1 hanging from the top of the canvas
// down to bottom(x), with vertical folds every foldW pixels shaded from the
// first stop (in the fold) to the last (on its crest). Raise it by moving
// bottom up: the folds stay put, so nothing flickers while it goes.
func XBCurtain(c *Canvas, x0, x1 float64, bottom func(x float64) float64, foldW float64, stops Stops, a float64) {
	if bottom == nil || len(stops) == 0 || !(x1 > x0) || !(foldW > 0) || !(a > 0) {
		return
	}
	lut := gradientLUT(stops)
	xa, _, xb, _ := c.box(x0-1, 0, x1+1, 0)
	for x := xa; x < xb; x++ {
		cx := float64(x) + 0.5
		vx := cover(math.Max(x0-cx, cx-x1))
		b := bottom(cx)
		if vx <= 0 || !(b > -1) {
			continue
		}
		col := lut[int((0.5+0.5*math.Cos(2*math.Pi*cx/foldW))*255+0.5)]
		_, ya, _, yb := c.box(0, 0, 0, b+1)
		for y := ya; y < yb; y++ {
			c.paint(x, y, col, a*vx*cover(float64(y)+0.5-b))
		}
	}
}

// XBLine is a straight stroke from x0, y0 to x1, y1, width pixels wide.
func XBLine(c *Canvas, x0, y0, x1, y1, width float64, col color.Color, a float64) {
	if !(width > 0) || !(a > 0) {
		return
	}
	rgb := ToRGB(col)
	o := width/2 + 1
	ax, ay, bx, by := c.box(math.Min(x0, x1)-o, math.Min(y0, y1)-o, math.Max(x0, x1)+o, math.Max(y0, y1)+o)
	p, q := Point{x0, y0}, Point{x1, y1}
	dx, dy := x1-x0, y1-y0
	steep := math.Abs(dy) > 1e-9 && math.Abs(dy) >= 0.25*math.Abs(dx)
	// On a steep line only the few pixels around where it crosses a row
	// can be touched: o/|sin| either side of the crossing.
	reach := o * math.Hypot(dx, dy) / math.Max(math.Abs(dy), 1e-9)
	for y := ay; y < by; y++ {
		cy := float64(y) + 0.5
		xa, xb := ax, bx
		if steep {
			xc := x0 + (cy-y0)*dx/dy
			xa, _, xb, _ = c.box(math.Max(xc-reach, float64(ax)), 0, math.Min(xc+reach, float64(bx)), 0)
		}
		for x := xa; x < xb; x++ {
			c.paint(x, y, rgb, a*cover(segDist(float64(x)+0.5, cy, p, q)-width/2))
		}
	}
}

// XBTrace draws the curve y = f(x) across x0…x1 as a stroke about width
// pixels thick (a heartbeat line, a signal).
func XBTrace(c *Canvas, x0, x1 float64, f func(x float64) float64, width float64, col color.Color, a float64) {
	if f == nil || !(x1 > x0) || !(width > 0) || !(a > 0) {
		return
	}
	rgb := ToRGB(col)
	xa, _, xb, _ := c.box(x0, 0, x1, 0)
	for x := xa; x < xb; x++ {
		ya, yb := f(float64(x)), f(float64(x)+1)
		lo, hi := math.Min(ya, yb)-width/2, math.Max(ya, yb)+width/2
		_, py0, _, py1 := c.box(0, lo-1, 0, hi+1)
		for y := py0; y < py1; y++ {
			cy := float64(y) + 0.5
			c.paint(x, y, rgb, a*cover(math.Max(lo-cy, cy-hi)))
		}
	}
}

// xbFont is a 3×5 pixel font: five rows of three bits, top row first,
// most significant bit on the left.
var xbFont = map[rune][5]uint8{
	'A': {2, 5, 7, 5, 5}, 'B': {6, 5, 6, 5, 6}, 'C': {3, 4, 4, 4, 3}, 'D': {6, 5, 5, 5, 6},
	'E': {7, 4, 6, 4, 7}, 'F': {7, 4, 6, 4, 4}, 'G': {3, 4, 5, 5, 3}, 'H': {5, 5, 7, 5, 5},
	'I': {7, 2, 2, 2, 7}, 'J': {1, 1, 1, 5, 2}, 'K': {5, 5, 6, 5, 5}, 'L': {4, 4, 4, 4, 7},
	'M': {5, 7, 7, 5, 5}, 'N': {6, 5, 5, 5, 5}, 'O': {2, 5, 5, 5, 2}, 'P': {6, 5, 6, 4, 4},
	'Q': {2, 5, 5, 6, 3}, 'R': {6, 5, 6, 5, 5}, 'S': {3, 4, 2, 1, 6}, 'T': {7, 2, 2, 2, 2},
	'U': {5, 5, 5, 5, 7}, 'V': {5, 5, 5, 5, 2}, 'W': {5, 5, 7, 7, 5}, 'X': {5, 5, 2, 5, 5},
	'Y': {5, 5, 2, 2, 2}, 'Z': {7, 1, 2, 4, 7},
	'0': {7, 5, 5, 5, 7}, '1': {2, 6, 2, 2, 7}, '2': {6, 1, 2, 4, 7}, '3': {6, 1, 2, 1, 6},
	'4': {5, 5, 7, 1, 1}, '5': {7, 4, 6, 1, 6}, '6': {3, 4, 6, 5, 2}, '7': {7, 1, 2, 2, 2},
	'8': {2, 5, 2, 5, 2}, '9': {2, 5, 3, 1, 6},
	'-': {0, 0, 7, 0, 0}, '_': {0, 0, 0, 0, 7}, '.': {0, 0, 0, 0, 2}, '\'': {2, 2, 0, 0, 0},
	'/': {1, 1, 2, 4, 4}, '#': {5, 7, 5, 7, 5}, '+': {0, 2, 7, 2, 0},
}

// xbGlyph is r's 3×5 bitmap: letters in any case, digits and a few signs;
// anything else is blank.
func xbGlyph(r rune) [5]uint8 { return xbFont[unicode.ToUpper(r)] }

// XBPixelTextWidth is how wide (pixels) XBPixelText draws text at scale.
func XBPixelTextWidth(text string, scale float64) float64 {
	n := 0
	for range text {
		n++
	}
	if n == 0 {
		return 0
	}
	return (4*float64(n) - 1) * scale
}

// XBPixelText writes text in a 3×5 pixel font with its top-left corner at
// x, y (pixels), each font pixel scale×scale pixels: giant letters made of
// colour, for a backdrop. It moves smoothly at fractional positions (the
// edges are anti-aliased, with no seams between font pixels).
func XBPixelText(c *Canvas, x, y, scale float64, text string, col color.Color, a float64) {
	if !(scale > 0) || !(a > 0) || text == "" {
		return
	}
	var rows [5][]bool // the whole word as one bitmap
	for _, r := range text {
		g := xbGlyph(r)
		for i := range 5 {
			for b := 2; b >= 0; b-- {
				rows[i] = append(rows[i], g[i]>>b&1 == 1)
			}
			rows[i] = append(rows[i], false)
		}
	}
	cols := len(rows[0])
	rgb := ToRGB(col)
	ax, ay, bx, by := c.box(x, y, x+float64(cols)*scale, y+5*scale)
	// overlap of [p, p+1) with font cell k (at origin o): in 0…1.
	span := func(p, o float64, k int) float64 {
		lo := o + float64(k)*scale
		return math.Max(0, math.Min(p+1, lo+scale)-math.Max(p, lo))
	}
	for py := ay; py < by; py++ {
		fy := float64(py)
		r0 := int(math.Floor((fy - y) / scale))
		for px := ax; px < bx; px++ {
			fx := float64(px)
			c0 := int(math.Floor((fx - x) / scale))
			cov := 0.0
			for r := r0; r <= r0+1; r++ {
				if r < 0 || r >= 5 {
					continue
				}
				sy := span(fy, y, r)
				if sy <= 0 {
					continue
				}
				for k := c0; k <= c0+1; k++ {
					if k < 0 || k >= cols || !rows[r][k] {
						continue
					}
					cov += sy * span(fx, x, k)
				}
			}
			c.paint(px, py, rgb, a*math.Min(cov, 1))
		}
	}
}
