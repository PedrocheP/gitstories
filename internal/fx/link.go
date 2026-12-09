package fx

import (
	"image/color"
	"math"
)

// Kind is the shape of a transition between two stories.
type Kind int

const (
	KindSlide    Kind = iota // the new screen pushes the old one out sideways
	KindIris                 // a circle grows from a point and uncovers the new screen
	KindStripes              // diagonal stripes wipe in one after another
	KindBlinds               // horizontal slats open from top to bottom
	KindMorph                // the old scene's dominant shape travels, grows and recolours into the new one's
	KindWipe                 // a slanted edge sweeps across
	KindDissolve             // cells swap in a fixed random order
)

// String is for tests and debugging.
func (k Kind) String() string {
	switch k {
	case KindIris:
		return "iris"
	case KindStripes:
		return "stripes"
	case KindBlinds:
		return "blinds"
	case KindMorph:
		return "morph"
	case KindWipe:
		return "wipe"
	case KindDissolve:
		return "dissolve"
	}
	return "slide"
}

// Motif is a scene's dominant shape, the one a linked transition carries
// from one story to the next: a disc at X, Y with radius R (pixels of the
// screen the transition plays on; a pixel is half a cell) and its colour.
// The zero Motif means "none": the centre of the screen and no colour.
type Motif struct {
	X, Y, R float64
	Color   RGB
	Set     bool // false = no motif
}

// Shared limits of linked transitions (seconds).
const (
	MinLinkTime = 0.35
	MaxLinkTime = 0.5
)

// Link describes how one story hands over to the next.
type Link struct {
	Kind     Kind
	Time     float64     // seconds, MinLinkTime…MaxLinkTime (0 = TransitionTime)
	From, To Motif       // the outgoing and incoming scenes' dominant shapes
	Base     color.Color // the screen's background, for cells without one (nil = black)
	Seed     uint64      // for KindDissolve
}

// Duration is how long the transition lasts, in seconds.
func (l Link) Duration() float64 {
	if l.Time <= 0 {
		return TransitionTime
	}
	return min(max(l.Time, MinLinkTime), MaxLinkTime)
}

// Play is the transition from `from` to `to` (rendered screens) at progress
// p (0…1, linear in time; each kind eases itself), as exactly w×h cells.
// p ≤ 0 is `from` and p ≥ 1 is `to`, exactly as Fit cuts them, so the last
// frame is always the incoming screen itself.
func (l Link) Play(from, to string, w, h int, p float64, dir Direction) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	return l.PlayFrozen(Freeze(from, w, h), to, w, h, p, dir)
}

// Frozen is a screen cut into cells once, for a transition that shows it
// on every frame (the outgoing story does not change while it leaves).
type Frozen struct{ f frame }

// Freeze cuts a rendered screen into w×h cells, as Fit would.
func Freeze(s string, w, h int) *Frozen {
	return &Frozen{parseFrame(s, max(w, 0), max(h, 0))}
}

// PlayFrozen is Play with the outgoing screen already frozen (at w×h).
func (l Link) PlayFrozen(from *Frozen, to string, w, h int, p float64, dir Direction) string {
	if w <= 0 || h <= 0 || from == nil || from.f.w != w || from.f.h != h {
		return Fit(to, w, h)
	}
	a := &from.f
	switch {
	case !(p > 0):
		return a.render(nil)
	case p >= 1:
		return Fit(to, w, h)
	}
	b := parseFrameInto(to, w, h, getCells(w*h))
	defer putCells(b.cells)
	switch l.Kind {
	case KindIris:
		return l.iris(a, &b, p)
	case KindMorph:
		return l.morph(a, &b, p)
	case KindStripes:
		return l.stripes(a, &b, p, dir)
	case KindBlinds:
		return l.blinds(a, &b, p)
	case KindWipe:
		return mixFrames(a, &b, wipePick(w, h, p, dir))
	case KindDissolve:
		return mixFrames(a, &b, dissolvePick(w, h, p, l.Seed))
	}
	return mixFrames(a, &b, slidePick(w, p, dir))
}

// centre is where a motif sits, or the middle of a w×h-cell screen.
func (m Motif) centre(w, h int) (float64, float64) {
	if !m.Set {
		return float64(w) / 2, float64(h)
	}
	return m.X, m.Y
}

// cover is the radius from cx, cy (pixels) that reaches every corner of a
// w×h-cell screen.
func coverRadius(cx, cy float64, w, h int) float64 {
	r := 0.0
	for _, c := range [][2]float64{{0, 0}, {float64(w), 0}, {0, float64(2 * h)}, {float64(w), float64(2 * h)}} {
		r = max(r, math.Hypot(c[0]-cx, c[1]-cy))
	}
	return r + 1
}

// Pixel classes in a transition frame.
const (
	pxFrom = iota
	pxTo
	pxRim
)

// rings classifies every pixel by its distance d from a centre: inside
// inner is the new screen, up to outer the rim, beyond it the old screen.
func (l Link) rings(a, b *frame, cx, cy, inner, outer float64, rim func(d float64) RGB) string {
	// Pixels clearly inside or outside the rim are told apart from the
	// squared distance; only those near it need the exact one.
	const eps = 1e-9
	in2, out2 := -1.0, math.Inf(1)
	if inner > 0 {
		in2 = inner * (1 - eps) * inner * (1 - eps)
	}
	if outer > 0 && !math.IsInf(outer, 0) {
		out2 = outer * (1 + eps) * outer * (1 + eps)
	}
	return l.byPixel(a, b, func(px, py float64) (int, RGB) {
		dx, dy := px-cx, py-cy
		if s := dx*dx + dy*dy; s < in2 {
			return pxTo, RGB{}
		} else if s > out2 {
			return pxFrom, RGB{}
		}
		d := math.Hypot(px-cx, py-cy)
		switch {
		case d < inner:
			return pxTo, RGB{}
		case d < outer:
			return pxRim, rim((d - inner) / math.Max(outer-inner, 1e-9))
		}
		return pxFrom, RGB{}
	})
}

func (l Link) iris(a, b *frame, p float64) string {
	w, h := a.w, a.h
	cx, cy := l.To.centre(w, h)
	const rimW = 3.0
	inner := (coverRadius(cx, cy, w, h) + rimW) * OutCubic(p)
	outer := inner + rimW
	if !l.To.Set {
		outer = inner
	}
	return l.rings(a, b, cx, cy, inner, outer, func(float64) RGB { return l.To.Color })
}

// morph: a disc of the outgoing motif's colour swells out of it, travels
// to where the incoming motif is while its colour turns into the incoming
// one's, then opens like an iris onto the new screen.
func (l Link) morph(a, b *frame, p float64) string {
	w, h := a.w, a.h
	fx0, fy0 := l.From.centre(w, h)
	tx, ty := l.To.centre(w, h)
	move := InOutCubic(Phase(p, 0, 0.7))
	cx, cy := Lerp(fx0, tx, move), Lerp(fy0, ty, move)
	open := InOutCubic(Phase(p, 0.3, 1))
	inner := coverRadius(cx, cy, w, h) * open
	fromR, toR := math.Max(l.From.R, 4), math.Max(l.To.R, 3)
	band := Lerp(fromR, toR, open) * (0.5 + 0.5*Smoothstep(Phase(p, 0, 0.3)))
	col := blend(l.From.Color, l.To.Color, Smoothstep(Phase(p, 0.1, 0.7)))
	if !l.From.Set && !l.To.Set {
		col = ToRGB(l.Base)
	}
	glow := Brighten(col, 0.3)
	return l.rings(a, b, cx, cy, inner, inner+band, func(u float64) RGB {
		return blend(glow, col, Smoothstep(u*1.5)) // hot at the opening edge
	})
}

func (l Link) stripes(a, b *frame, p float64, dir Direction) string {
	w, h := a.w, a.h
	const sw = 8.0 // stripe width, pixels along the diagonal
	n := math.Ceil(float64(w+2*h) / sw)
	rim := l.To.Color
	// Every pixel of a stripe moves together: its progress is worked out
	// once per stripe.
	local := func(k float64) float64 {
		delay := 0.5 * k / math.Max(n-1, 1)
		return InOutSine(Phase(p, delay, delay+0.5))
	}
	tab := make([]float64, int(n)+3)
	for k := range tab {
		tab[k] = local(float64(k))
	}
	return l.byPixel(a, b, func(px, py float64) (int, RGB) {
		x := px
		if dir == Back {
			x = float64(w) - px
		}
		u := x + py
		k := math.Floor(u / sw)
		var lc float64
		if k >= 0 && k < float64(len(tab)) {
			lc = tab[int(k)]
		} else {
			lc = local(k)
		}
		v := u/sw - k
		switch {
		case v < lc:
			return pxTo, RGB{}
		case l.To.Set && v < lc+0.2 && lc > 0:
			return pxRim, rim
		}
		return pxFrom, RGB{}
	})
}

func (l Link) blinds(a, b *frame, p float64) string {
	h := a.h
	const slat = 8.0 // pixels (4 rows)
	n := math.Ceil(float64(2*h) / slat)
	rim := l.To.Color
	local := func(k float64) float64 {
		delay := 0.4 * k / math.Max(n-1, 1)
		return OutCubic(Phase(p, delay, delay+0.6))
	}
	tab := make([]float64, int(n)+3)
	for k := range tab {
		tab[k] = local(float64(k))
	}
	return l.byPixel(a, b, func(px, py float64) (int, RGB) {
		k := math.Floor(py / slat)
		var lc float64
		if k >= 0 && k < float64(len(tab)) {
			lc = tab[int(k)]
		} else {
			lc = local(k)
		}
		v := py/slat - k
		switch {
		case v < lc:
			return pxTo, RGB{}
		case l.To.Set && v < lc+0.15 && lc > 0:
			return pxRim, rim
		}
		return pxFrom, RGB{}
	})
}

// byPixel builds a transition frame from a classifier of pixel centres
// (pixels are half cells): a cell whose two pixels are both from or both to
// is that screen's cell, moved whole; rim pixels are painted, at half-cell
// resolution where a cell is half rim.
func (l Link) byPixel(a, b *frame, class func(px, py float64) (int, RGB)) string {
	w, h := a.w, a.h
	out := frame{w: w, h: h, cells: getCells(w * h), pens: append(append(make([]string, 0, len(a.pens)+len(b.pens)), a.pens...), b.pens...), srcs: []string{a.srcs[0], b.srcs[0]}}
	defer putCells(out.cells)
	shift := uint16(len(a.pens))
	over := getOverlays(w * h)
	defer putOverlays(over)
	base := ToRGB(l.Base)
	bgOf := func(fr *frame, i int) RGB {
		if pl := resolvePen(fr.pens[fr.cells[i].pen]); pl.hasBg {
			return pl.bg
		}
		return base
	}
	drawn := false
	for y := range h {
		for x := range w {
			i := y*w + x
			px := float64(x) + 0.5
			ct, rt := class(px, float64(2*y)+0.5)
			cb, rb := class(px, float64(2*y)+1.5)
			src := pxFrom
			if ct == pxTo || (ct == pxRim && cb == pxTo) {
				src = pxTo
			}
			if src == pxFrom {
				out.cells[i] = *a.at(x, y)
			} else {
				c := *b.at(x, y)
				if c.pen != 0 {
					c.pen += shift
				}
				if c.pre != 0 {
					c.pre += shift
				}
				c.src = 1
				out.cells[i] = c
			}
			if ct != pxRim && cb != pxRim {
				continue
			}
			other := func(cl int) RGB {
				if cl == pxTo {
					return bgOf(b, i)
				}
				return bgOf(a, i)
			}
			drawn = true
			switch {
			case ct == pxRim && cb == pxRim:
				over[i] = overlay{r: '▀', c: rt, bg: rb, hasBg: true, force: true}
			case ct == pxRim:
				over[i] = overlay{r: '▀', c: rt, bg: other(cb), hasBg: true, force: true}
			default:
				over[i] = overlay{r: '▄', c: rb, bg: other(ct), hasBg: true, force: true}
			}
		}
	}
	if !drawn {
		return out.render(nil)
	}
	return out.render(over)
}
