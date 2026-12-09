package fx

import "math"

// Shapes for the intro ("scan"), commits ("growth") and summary ("collector
// card") scenes. Same contract as shapes.go: pixel coordinates, pure,
// clipped to the canvas, any size is fine. The A prefix keeps them apart
// from the other scenes' helpers.

// AHexRain is digital rain of hexadecimal digits on a canvas, like commit
// hashes going by (random digits, never real data). In about density of
// the columns a stream falls 1–3 rows a second: a head pixel in stops[0]
// trailing a tail that fades and turns towards the last stop, with hex
// digits (marks) along it. amount (0…1) fades the whole rain, so it can
// thin out smoothly. Each pixel brightens once as a head passes and then
// fades: one slow pulse every few seconds at most.
func AHexRain(c *Canvas, seed uint64, clock, density, amount float64, stops Stops) {
	if !(amount > 0) || len(stops) == 0 || c.W <= 0 || c.H <= 0 {
		return
	}
	lut := gradientLUT(stops)
	ph := float64(c.PH())
	for x := range c.W {
		r := newRng(seed, uint64(x))
		// An empty column: rain, not a wall. A column that density is
		// leaving fades out instead of vanishing.
		lane := amount * Clamp01((density-r.float())/0.08)
		if lane <= 0 {
			continue
		}
		speed := 2 * (1 + 2*r.float()) // pixels a second (two per row)
		tail := 2 * float64(5+r.intn(9))
		gap := ph * (0.3 + 1.1*r.float())
		cycle := ph + tail + gap
		head := fmod(clock*speed+r.float()*cycle, cycle) - 2
		glyphPhase := r.float()
		y0 := max(int(math.Floor(head-tail)), 0)
		y1 := min(int(math.Floor(head))+2, c.PH())
		for y := y0; y < y1; y++ {
			d := head - (float64(y) + 0.5) // pixels the head is past this one
			var k float64
			switch {
			case d < -1 || d > tail:
				continue
			case d < 0:
				k = 1 + d // the head arriving
			default:
				k = math.Pow(1-d/tail, 1.6)
			}
			c.paint(x, y, lut[int(Clamp01(math.Max(d, 0)/tail)*255+0.5)], lane*k)
			if y%2 == 1 { // one digit per cell, at its bottom pixel
				cy := y / 2
				g := newRng(seed^0x9e3779b97f4a7c15, uint64(cy)<<20|uint64(x)<<1)
				epoch := uint64(math.Floor(clock*0.4 + glyphPhase + g.float()))
				g = newRng(seed^epoch, uint64(cy)<<20|uint64(x))
				c.mark(x, cy, rune(hexDigits[g.intn(16)]), Brighten(lut[int(Clamp01(math.Max(d, 0)/tail)*255+0.5)], 0.25), lane*k)
			}
		}
	}
}

// ABand is a soft horizontal band of light centred on row y (pixels): a
// gaussian across half pixels either side, at opacity a in its middle. A
// scanner's beam.
func ABand(c *Canvas, y, half float64, col RGB, a float64) {
	if !(half > 0) || !(a > 0) {
		return
	}
	_, y0, _, y1 := c.box(0, y-3*half, 0, y+3*half)
	for py := y0; py < y1; py++ {
		d := (float64(py) + 0.5 - y) / half
		k := a * math.Exp(-d*d)
		for x := range c.W {
			c.paint(x, py, col, k)
		}
	}
}

// AHolo is a holographic foil over the whole canvas: colour bands running
// along stops (looping there and back) across the direction angle
// (radians), one full sweep every period pixels, bent by soft ripples of
// warp periods, with fine diagonal lines (fine: how far they shift the
// colour, in periods; a line every 6 pixels). phase (in periods) slides
// the colours: drive it with a slow clock for the shimmer of a collector
// card. The foil is laid over back at opacity a, and replaces what was
// painted before (it is meant as the first layer).
func AHolo(c *Canvas, angle, period, warp, ripple, phase, fine float64, stops Stops, back RGB, a float64) {
	if len(stops) == 0 || !(period > 0) || !(a > 0) {
		return
	}
	// The foil loops there and back, so sample stops 0 → 1 → 0 in the
	// table, already laid over the backdrop.
	var lut [256]RGB
	for i := range lut {
		lut[i] = blend(back, stops.Loop(2*float64(i)/256), Clamp01(a))
	}
	cs, sn := math.Cos(angle), math.Sin(angle)
	// u(x, y) = sx[x] + sy(y) + fine·sin(k(x+y)), the sine split into
	// per-column and per-row tables so no pixel needs a trig call.
	const k = 2 * math.Pi / 6
	sx := make([]float64, 3*c.W)
	fs, fc := sx[c.W:2*c.W], sx[2*c.W:]
	for x := range c.W {
		px := float64(x) + 0.5
		sx[x] = px*cs/period + warp*math.Sin(px/period*2.3+ripple) + 1024
		fs[x], fc[x] = math.Sincos(k * px)
		fs[x], fc[x] = fine*fs[x], fine*fc[x]
	}
	for y := range c.PH() {
		py := float64(y) + 0.5
		sy := py*sn/period + warp*math.Sin(py/period*3.1-ripple*0.7) + fmod(phase, 1)
		ys, yc := math.Sincos(k * py)
		row := c.px[y*c.W : (y+1)*c.W]
		for x := range row {
			u := sx[x] + sy + fs[x]*yc + fc[x]*ys // sin(a+b), always > 0
			v := lut[int(u*256)&255]
			row[x] = pixel{float32(v.R), float32(v.G), float32(v.B), 1}
		}
	}
}

// ABorder is the outline of a rounded rectangle x0…x1 × y0…y1 (pixels),
// corner radius r, width pixels wide, whose colour runs along stops
// around it (looping there and back, twice per lap) and turns with phase
// (in laps). A brighter glint, glint wide (in laps), travels around at
// glintAt (in laps). For the edge of a collector card.
func ABorder(c *Canvas, x0, y0, x1, y1, r, width, phase, glintAt, glint float64, stops Stops, a float64) {
	if len(stops) == 0 || !(x1 > x0) || !(y1 > y0) || !(width > 0) {
		return
	}
	r = math.Min(r, math.Min(x1-x0, y1-y0)/2)
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hx, hy := (x1-x0)/2-r, (y1-y0)/2-r
	o := width/2 + 1
	ax, ay, bx, by := c.box(x0-o, y0-o, x1+o, y1+o)
	for y := ay; y < by; y++ {
		dy := float64(y) + 0.5 - cy
		qy := math.Abs(dy) - hy
		for x := ax; x < bx; x++ {
			dx := float64(x) + 0.5 - cx
			qx := math.Abs(dx) - hx
			// Signed distance to the rounded rectangle's edge.
			d := math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
			k := cover(math.Abs(d) - width/2)
			if k <= 0 {
				continue
			}
			// Where around the card this is, in laps (0…1), as the angle
			// seen from the centre on a squared-up card.
			u := math.Atan2(dy/math.Max(hy+r, 1), dx/math.Max(hx+r, 1))/(2*math.Pi) + 0.5
			col := stops.Loop(4 * (u + phase))
			if glint > 0 {
				g := math.Abs(fmod(u-glintAt+0.5, 1) - 0.5)
				col = blend(col, white, 0.6*(1-Smoothstep(g/glint)))
			}
			c.paint(x, y, col, a*k)
		}
	}
}

var aConfettiGlyphs = []rune("▪•◆*+~▴")

// AConfetti is one burst of n pieces of confetti (marks) from ox, oy
// (cells). burst (0…1) is how far it has gone: the pieces fly out and come
// to rest across the screen, where they then sway gently with clock (one
// sway every 5–10 s, about a cell wide). Each piece takes a colour from
// stops. It never repeats: drive burst with the story's entry progress.
func AConfetti(c *Canvas, seed uint64, burst, clock, ox, oy float64, n int, stops Stops) {
	if !(burst > 0) || c.W <= 0 || c.H <= 0 {
		return
	}
	w, h := float64(c.W), float64(c.H)
	fly := OutCubic(burst)
	for i := range n {
		r := newRng(seed, uint64(i))
		// Where it lands: anywhere on screen, most of them away from the
		// middle (where the card is).
		tx, ty := r.float()*w, r.float()*h
		if r.float() < 0.7 {
			side := 0.12 + 0.13*r.float()
			if r.float() < 0.5 {
				tx = side * w
			} else {
				tx = (1 - side) * w
			}
		}
		// The arc: up first, then down where it lands.
		x := Lerp(ox, tx, fly)
		y := Lerp(oy, ty, fly) - math.Sin(math.Pi*fly)*h*0.25*(0.5+r.float())
		hz := 0.1 + 0.1*r.float()
		x += math.Sin(2*math.Pi*(clock*hz+r.float())) * 0.8 * fly
		y += math.Sin(2*math.Pi*(clock*hz*0.7+r.float())) * 0.3 * fly
		g := aConfettiGlyphs[r.intn(len(aConfettiGlyphs))]
		c.splatMark(x, y, g, stops.At(r.float()), Smoothstep(burst/0.25)*(0.7+0.3*r.float()))
	}
}
