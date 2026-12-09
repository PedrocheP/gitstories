package fx

import (
	"image/color"
)

// The attention rule, in numbers. Compose enforces them whatever the caller
// asks for, so a story cannot make its background loud by mistake.
const (
	// MaxPeak is the furthest any background cell may go from the screen's
	// background colour towards its own colour (0.4 = 40 % of the way).
	MaxPeak = 0.4
	// DefaultPeak is Attention.Peak when left at 0.
	DefaultPeak = 0.34
	// MaxCalm is the most a cell inside a calm zone may show, as a share of
	// the peak (0.25 = a quarter of what it shows in the open).
	MaxCalm = 0.25
	// DefaultCalm is Attention.Calm when left at 0.
	DefaultCalm = 0.15
	// DefaultMargin is how many rows (two columns count as one row, as
	// cells are about twice as tall as wide) around a focus area stay calm.
	DefaultMargin = 1
	// DefaultRamp is how many rows past the margin the background takes to
	// come back to full strength.
	DefaultRamp = 4
	// minVisible is the faintest blend worth drawing; below it a cell is
	// left blank, so particles fade in from nothing instead of popping.
	minVisible = 0.03
)

// Attention says how a background sits under content.
type Attention struct {
	// Base is the colour under everything: the terminal's background (or the
	// theme's). Background cells are blended from Base towards their colour.
	// nil = unknown: Compose draws no background at all, since a guess could
	// put bright glyphs on a light terminal.
	Base color.Color
	// Peak is how far towards its colour a cell at intensity 1 goes, 0…MaxPeak
	// (0 = DefaultPeak).
	Peak float64
	// Calm is the share of Peak allowed in calm zones, 0…MaxCalm
	// (0 = DefaultCalm).
	Calm float64
	// Margin and Ramp shape the calm zone around each Focus rect (0 =
	// DefaultMargin, DefaultRamp; negative = none).
	Margin, Ramp int
	// Focus are the areas that hold what the reader must see. nil = one
	// rect around all of the content.
	Focus []Rect
}

func (a Attention) norm() Attention {
	if a.Peak <= 0 {
		a.Peak = DefaultPeak
	}
	a.Peak = min(a.Peak, MaxPeak)
	if a.Calm <= 0 {
		a.Calm = DefaultCalm
	}
	a.Calm = min(a.Calm, MaxCalm)
	switch {
	case a.Margin == 0:
		a.Margin = DefaultMargin
	case a.Margin < 0:
		a.Margin = 0
	}
	switch {
	case a.Ramp == 0:
		a.Ramp = DefaultRamp
	case a.Ramp < 0:
		a.Ramp = 0
	}
	return a
}

// Scale is how much of the peak cell x, y may show: Calm inside a focus
// rect or its margin, rising smoothly to 1 over Ramp rows.
func (a Attention) Scale(x, y int, focus []Rect) float64 {
	a = a.norm()
	return a.scale(x, y, focus)
}

func (a Attention) scale(x, y int, focus []Rect) float64 {
	if len(focus) == 0 {
		return 1
	}
	d := 1e9
	for _, r := range focus {
		if r.Empty() {
			continue
		}
		dx := max(r.X-x, 0, x-(r.X+r.W-1))
		dy := max(r.Y-y, 0, y-(r.Y+r.H-1))
		// Two columns are about as long as one row.
		d = min(d, max(float64(dx)/2, float64(dy)))
	}
	m := float64(a.Margin)
	switch {
	case d <= m:
		return a.Calm
	case a.Ramp == 0 || d >= m+float64(a.Ramp):
		return 1
	default:
		return Lerp(a.Calm, 1, Smoothstep((d-m)/float64(a.Ramp)))
	}
}

// Level is the blend (0…MaxPeak) a background cell of intensity i at x, y
// gets: what Compose draws, exposed so tests and effects can check it.
func (a Attention) Level(i float64, x, y int, focus []Rect) float64 {
	a = a.norm()
	return Clamp01(i) * a.Peak * a.scale(x, y, focus)
}

// Compose draws bg under content, which is a rendered screen (text with ANSI
// styles, as View returns) of bg.W×bg.H cells. The result is exactly that
// size. The rule it enforces:
//
//   - Content wins: a cell of content that shows anything (any character but
//     a space, or a styled space with a background) is written back exactly
//     as it was. Background shows only in blank cells.
//   - Low contrast: a background cell is Base blended towards its colour by
//     intensity × Peak, never more than MaxPeak of the way.
//   - Calm zones: around each Focus rect (default: the content's bounding
//     box) the blend drops to Calm × Peak, at most a quarter of the peak.
//   - Hands off the text: no background glyph right next to content on its
//     row, nor in a gap of up to Gap blank cells between two pieces of it
//     (the space between words, the columns of a table): a faint digit
//     there would read as part of the sentence.
//   - Too faint to see is not drawn, so particles fade in instead of popping.
//
// With a nil Base, a nil or empty bg, the content comes back unchanged but
// padded or cut to the layer's size.
func Compose(content string, bg *Layer, a Attention) string {
	if bg == nil || bg.W <= 0 || bg.H <= 0 {
		return content
	}
	f := parseFrame(content, bg.W, bg.H)
	if a.Base == nil {
		return f.render(nil)
	}
	a = a.norm()
	focus := a.Focus
	if focus == nil {
		if r := f.bounds(); !r.Empty() {
			focus = []Rect{r}
		}
	}
	base := ToRGB(a.Base)
	over := make([]overlay, len(f.cells))
	guard := make([]bool, bg.W)
	drawn := false
	for y := range bg.H {
		f.guardRow(y, guard)
		for x := range bg.W {
			i := y*bg.W + x
			c := bg.Cells[i]
			if c.Rune == 0 || !(c.Intensity > 0) || guard[x] {
				continue
			}
			lv := Clamp01(c.Intensity) * a.Peak * a.scale(x, y, focus)
			if lv < minVisible {
				continue
			}
			over[i] = overlay{r: c.Rune, c: blend(base, c.Color, lv)}
			drawn = true
		}
	}
	if !drawn {
		return f.render(nil)
	}
	return f.render(over)
}

// Gap is the widest run of blank cells between two pieces of content on a
// row that Compose still treats as part of the text (and keeps clear).
const Gap = 3

// guardRow marks, in guard, the cells of row y where no background may go:
// content, the cell on each side of it, and gaps of up to Gap blank cells
// between two pieces of content.
func (f *frame) guardRow(y int, guard []bool) {
	row := f.cells[y*f.w : (y+1)*f.w]
	clear(guard)
	last := -1 // the last solid cell seen
	for x := range row {
		if !row[x].solid {
			continue
		}
		guard[x] = true
		if x > 0 {
			guard[x-1] = true
		}
		if last >= 0 && x-last-1 <= Gap {
			for g := last + 1; g < x; g++ {
				guard[g] = true
			}
		}
		last = x
		if x+1 < len(row) && !row[x+1].solid {
			guard[x+1] = true
		}
	}
}

// Fit cuts or pads a rendered screen to exactly w×h cells, the same way
// Compose and the transitions do (without drawing anything).
func Fit(content string, w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	f := parseFrame(content, w, h)
	return f.render(nil)
}
