package fx

import (
	"image/color"
	"math"
)

// The spotlight rule, in numbers. Stage enforces them whatever a scene
// paints, so a scene can be as bold as it likes away from the text.
const (
	// MaxScenePeak is the furthest a scene pixel may go from the screen's
	// background towards its own colour (0.9 = 90 % of the way).
	MaxScenePeak = 0.9
	// DefaultScenePeak is Spotlight.Peak when left at 0.
	DefaultScenePeak = 0.85
	// MinContrast is the WCAG ratio text keeps against everything around it.
	MinContrast = 4.5
	// MinContrastLarge is the ratio for big block glyphs (the headline
	// numbers, bars, calendar squares): WCAG's large-text / graphics level.
	MinContrastLarge = 3.0
	// ScrimMargin is how far (in rows; two columns count as one row) around
	// every cell of content the screen shows exactly its own background:
	// the "card" the text sits on.
	ScrimMargin = 1.5
	// ScrimFeather is how many rows past the margin the scrim takes to fade
	// out, so the card has a soft edge.
	ScrimFeather = 2.0
	// ContrastReach is how many rows past the feather the contrast bound
	// takes to let go (so no hard edge where it stops).
	ContrastReach = 2.5
)

// Spotlight says how a scene sits under content.
type Spotlight struct {
	// Base is the screen's background (the theme's). nil = unknown: Stage
	// draws no scene at all.
	Base color.Color
	// Text is the colour of text that sets none (the terminal's foreground).
	// nil = white on a dark Base, black on a light one.
	Text color.Color
	// Peak is how far towards its colour a fully painted pixel goes,
	// 0…MaxScenePeak (0 = DefaultScenePeak).
	Peak float64
	// Hold are other screens of the same size whose content also gets a
	// scrim: the settled frame of a story that is still animating, so its
	// card is there before its text types in.
	Hold []string
}

// Stage draws the scene cv under content, a rendered screen (text with ANSI
// styles) of cv.W×cv.H cells; the result is exactly that size. The rule:
//
//   - Content wins: a cell of content that shows anything is written back
//     byte for byte. The scene shows only in blank cells.
//   - Scrim: within ScrimMargin of any content cell (current or held) the
//     screen is exactly Base, so text sits on the theme's own background,
//     and words and table columns never sit on patches of colour. Past the
//     margin the scene fades in over ScrimFeather rows.
//   - Contrast: near text (margin + feather, then relaxing over
//     ContrastReach) no pixel may come closer in luminance to any text
//     colour on screen than MinContrast allows. Colours too bright (on a
//     dark theme) are pulled towards Base until they comply. Text colours
//     the theme itself gives less than MinContrast (a dim "muted", calendar
//     shades) cannot be fixed by a background; the margin keeps them on
//     exactly the theme's background, so they are never made worse.
//   - Away from the text the scene is bold: a pixel goes up to Peak (at
//     most 90 %) of the way from Base to its colour.
//   - Marks (decoration glyphs) show only where the scrim is nearly gone.
//
// Pixels render as half blocks ('▀', top pixel as foreground, bottom as
// background) or, when both halves match, as a space with a background.
func Stage(content string, cv *Canvas, s Spotlight) string {
	if cv == nil || cv.W <= 0 || cv.H <= 0 {
		return content
	}
	w, h := cv.W, cv.H
	if s.Base == nil {
		f := parseFrame(content, w, h)
		return f.render(nil)
	}
	peak := s.Peak
	if peak <= 0 {
		peak = DefaultScenePeak
	}
	peak = min(peak, MaxScenePeak)
	base := ToRGB(s.Base)
	lb := lum(base)
	text := white
	if s.Text != nil {
		text = ToRGB(s.Text)
	} else if lb > 0.4 {
		text = black
	}

	// What the content (and the held screens) say about the scrim and the
	// luminance band near text: cached while the screens stay the same.
	key := parsedKey{w: w, h: h, base: base, text: text}
	pf := stageParsed.get(content, key)
	f := &pf.f
	hi, lo := pf.hi, pf.lo
	var hold *parsed
	for i, hs := range s.Hold {
		hp := stageParsed.get(hs, key)
		hi, lo = min(hi, hp.hi), max(lo, hp.lo)
		if i == 0 {
			hold = hp
		} else {
			hold = nil // more than one: no cache for the union
		}
	}
	hi, lo = max(hi, lb), min(lo, lb) // Base itself always passes

	reach := ScrimMargin + ScrimFeather + ContrastReach
	var dist []float32
	switch len(s.Hold) {
	case 0, 1:
		dist = stageDist.get(pf, hold, reach)
	default:
		solid := make([]bool, w*h)
		copy(solid, pf.solid)
		for _, hs := range s.Hold {
			for i, v := range stageParsed.get(hs, key).solid {
				solid[i] = solid[i] || v
			}
		}
		dist = scrimDistance(solid, w, h, int(math.Ceil(reach)))
	}
	over := getOverlays(w * h)
	drawn := false

	// blend(base, c, peak) for every value of every channel.
	var peakTab [3][256]uint8
	pt := Clamp01(peak)
	for i, bc := range [3]uint8{base.R, base.G, base.B} {
		for v := range peakTab[i] {
			peakTab[i][v] = uint8(math.Round(float64(bc) + float64(float64(int(v)-int(bc))*pt)))
		}
	}
	whiteL := lum(white)
	shade := func(c RGB, sc, blo, bhi float64) RGB {
		v := RGB{peakTab[0][c.R], peakTab[1][c.G], peakTab[2][c.B]}
		if sc > 0 {
			v = blend(v, base, sc)
		}
		if blo <= 0 && bhi >= whiteL {
			return v // the band holds every colour
		}
		return clampBand(v, base, blo, bhi)
	}
	// Far from any content nothing is scrimmed and the band is open.
	farLo, farHi := lo*(1-1.0), hi+(1-hi)*1.0
	for y := range h {
		for x := range w {
			i := y*w + x
			if f.cells[i].solid {
				continue
			}
			d := float64(dist[i])
			if d <= ScrimMargin {
				continue // the card: exactly Base, left blank
			}
			var sc, blo, bhi float64
			if math.IsInf(d, 1) {
				sc, blo, bhi = 0, farLo, farHi
			} else {
				sc = 1 - Smoothstep((d-ScrimMargin)/ScrimFeather)
				r := Smoothstep((d - ScrimMargin - ScrimFeather) / ContrastReach)
				blo, bhi = lo*(1-r), hi+(1-hi)*r
			}
			tp, bp := cv.px[2*y*w+x], cv.px[(2*y+1)*w+x]
			top, bot := shade(RGB{to8(tp.r), to8(tp.g), to8(tp.b)}, sc, blo, bhi), shade(RGB{to8(bp.r), to8(bp.g), to8(bp.b)}, sc, blo, bhi)
			if m := cv.marks[i]; m.Rune != 0 && m.Alpha > 0 && sc < 0.25 {
				bg := blend(top, bot, 0.5)
				g := clampBand(blend(bg, blend(base, m.Color, peak), m.Alpha*(1-4*sc)), base, blo, bhi)
				if g != bg {
					over[i] = overlay{r: m.Rune, c: g, bg: bg, hasBg: true}
					drawn = true
					continue
				}
			}
			switch {
			case near(top, bot):
				bg := blend(top, bot, 0.5)
				if bg == base {
					continue
				}
				over[i] = overlay{r: ' ', c: bg, bg: bg, hasBg: true}
			default:
				over[i] = overlay{r: '▀', c: top, bg: bot, hasBg: true}
			}
			drawn = true
		}
	}
	if !drawn {
		putOverlays(over)
		return f.render(nil)
	}
	out := f.render(over)
	putOverlays(over)
	return out
}

// near says whether two colours are too close for a half block to matter.
func near(a, b RGB) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= 2 && d(a.G, b.G) <= 2 && d(a.B, b.B) <= 2
}

// clampBand pulls c towards base until its luminance is within lo…hi
// (base itself must be): the least change that keeps text readable.
func clampBand(c, base RGB, lo, hi float64) RGB {
	if l := lum(c); l >= lo && l <= hi {
		return c
	}
	bad, good := 0.0, 1.0
	for range 8 {
		mid := (bad + good) / 2
		if l := lum(blend(c, base, mid)); l >= lo && l <= hi {
			good = mid
		} else {
			bad = mid
		}
	}
	return blend(c, base, good)
}

// scrimDistance is, for every cell, the distance (in rows; two columns are
// one row) to the nearest solid cell, looking at most reach rows up and
// down; +Inf where there is none that close.
func scrimDistance(solid []bool, w, h, reach int) []float32 {
	inf := float32(math.Inf(1))
	hd := make([]float32, w*h) // horizontal distance in rows, per row
	for y := range h {
		row := solid[y*w : (y+1)*w]
		out := hd[y*w : (y+1)*w]
		last := -1
		for x := range w {
			if row[x] {
				last = x
			}
			if last < 0 {
				out[x] = inf
			} else {
				out[x] = float32(x-last) / 2
			}
		}
		last = -1
		for x := w - 1; x >= 0; x-- {
			if row[x] {
				last = x
			}
			if last >= 0 {
				out[x] = min(out[x], float32(last-x)/2)
			}
		}
	}
	dist := make([]float32, w*h)
	for y := range h {
		for x := range w {
			// Nearest rows first: stop once a row is further than the best.
			best := hd[y*w+x]
			for k := 1; k <= reach && float32(k) < best; k++ {
				fk := float32(k * k)
				for _, yy := range [2]int{y - k, y + k} {
					if yy < 0 || yy >= h {
						continue
					}
					if v := hd[yy*w+x]; v != inf {
						best = min(best, float32(math.Sqrt(float64(v*v+fk))))
					}
				}
			}
			dist[y*w+x] = best
		}
	}
	return dist
}
