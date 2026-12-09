package fx

import (
	"math"
	"math/rand/v2"
)

// Direction is which way a transition moves.
type Direction int

const (
	Forward Direction = 1  // to the next story: the new screen comes in from the right
	Back    Direction = -1 // to the previous one: it comes in from the left
)

// TransitionTime is how long a transition between stories should last.
const TransitionTime = 0.35 // seconds

// The transitions below take two rendered screens (text with ANSI styles)
// and a progress p (0…1, clamped) and return one screen of exactly w×h
// cells: p = 0 is `from`, p = 1 is `to`, both as Fit would cut them. They
// apply their own easing, so p can grow linearly with time. Cells are moved
// whole, never recoloured; a wide character cut in half becomes a space.

// Slide pushes from out and to in, sideways (InOutCubic).
func Slide(from, to string, w, h int, p float64, dir Direction) string {
	return mix(from, to, w, h, slidePick(w, p, dir))
}

func slidePick(w int, p float64, dir Direction) func(x, y int) (int, int) {
	off := int(math.Round(InOutCubic(p) * float64(w)))
	return func(x, _ int) (int, int) {
		if dir == Back {
			if x-off >= 0 {
				return 0, x - off
			}
			return 1, x - off + w
		}
		if x+off < w {
			return 0, x + off
		}
		return 1, x + off - w
	}
}

// Wipe uncovers to behind a slanted edge that sweeps across (InOutSine).
func Wipe(from, to string, w, h int, p float64, dir Direction) string {
	return mix(from, to, w, h, wipePick(w, h, p, dir))
}

func wipePick(w, h int, p float64, dir Direction) func(x, y int) (int, int) {
	const slant = 1.0 // columns per row: the edge leans, which reads as motion
	e := InOutSine(p) * (float64(w) + slant*float64(h))
	return func(x, y int) (int, int) {
		col := x
		if dir == Back {
			col = w - 1 - x
		}
		if float64(col)+slant*float64(h-1-y) < e {
			return 1, x
		}
		return 0, x
	}
}

// Dissolve swaps cells from `from` to `to` in a fixed random order (seeded),
// linearly.
func Dissolve(from, to string, w, h int, p float64, seed uint64) string {
	return mix(from, to, w, h, dissolvePick(w, p, seed))
}

func dissolvePick(w int, p float64, seed uint64) func(x, y int) (int, int) {
	p = Clamp01(p)
	var r rand.PCG
	return func(x, y int) (int, int) {
		if p >= 1 {
			return 1, x
		}
		r.Seed(seed, uint64(y*w+x))
		if float64(r.Uint64()>>11)/(1<<53) < p {
			return 1, x
		}
		return 0, x
	}
}

// mix builds a w×h screen whose cell x, y is cell (sx, y) of from (src 0)
// or to (src 1), as pick says.
func mix(from, to string, w, h int, pick func(x, y int) (src, sx int)) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	a, b := parseFrame(from, w, h), parseFrame(to, w, h)
	return mixFrames(&a, &b, pick)
}

// mixFrames is mix on frames already cut to the same size. It does not
// change a or b (a frozen frame is reused on every step).
func mixFrames(a, b *frame, pick func(x, y int) (src, sx int)) string {
	w, h := a.w, a.h
	pens := make([]string, 0, len(a.pens)+len(b.pens))
	out := frame{w: w, h: h, cells: make([]pcell, w*h), pens: append(append(pens, a.pens...), b.pens...), srcs: []string{a.srcs[0], b.srcs[0]}}
	shift := uint16(len(a.pens))
	for y := range h {
		for x := range w {
			src, sx := pick(x, y)
			if sx < 0 || sx >= w {
				out.cells[y*w+x] = blank
				continue
			}
			var c pcell
			if src == 0 {
				c = *a.at(sx, y)
			} else {
				c = *b.at(sx, y)
				if c.pen != 0 {
					c.pen += shift
				}
				if c.pre != 0 {
					c.pre += shift
				}
			}
			c.src = uint8(src)
			out.cells[y*w+x] = c
		}
	}
	return out.render(nil)
}
