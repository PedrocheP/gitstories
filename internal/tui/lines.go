package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// 8 · Busiest day, lines and biggest commit

var linesPage = story{id: "lines", render: linesStory, scene: &linesScene}

// linesScene is "rain" (docs/ART-DIRECTION.md, 8): green "+" streaks rising
// and red "−" streaks falling, in the real ratio of lines added to lines
// deleted, in columns of different speeds, thicker towards the sides (away
// from the centred text). Behind them the screen is two-tone: green rises
// from the bottom to the share of the lines that were added, red hangs
// from the top over the rest, with a slow wave where they meet.
var linesScene = Scene{Name: "rain", Colors: linesColors, Paint: paintLinesRain, Motif: linesMotif}

func init() {
	// The rain dissolves into the word cloud (docs/ART-DIRECTION.md, 8 → 9);
	// without words, blinds open from the top onto the mountains, their rim
	// in the next scene's gold.
	sceneLinks[[2]string{"lines", "words"}] = linkSpec{fx.KindDissolve, 0.45}
	sceneLinks[[2]string{"lines", "vs-last-year"}] = linkSpec{fx.KindBlinds, 0.45}
}

// linesShare is the share of the rain that is "+" (lines added): the real
// ratio, held between 8 % and 92 % so a tiny side still shows, except that
// a side with no lines at all shows none. With no lines either way, half.
func linesShare(r *stats.Report) float64 {
	a, d := max(r.Totals.LinesAdded, 0), max(r.Totals.LinesDeleted, 0)
	switch {
	case a == 0 && d == 0:
		return 0.5
	case d == 0:
		return 1
	case a == 0:
		return 0
	}
	return min(max(float64(a)/float64(a+d), 0.08), 0.92)
}

// linesColors: added, deleted, their bright heads, the added field (low)
// and the deleted field (high). The streaks are the bright detail; the two
// large fields are ambience: their hue at a set, muted lightness (deep on a
// dark theme, pale on a light one, whatever the theme's own green and red
// are like), held part of the way from the background towards it.
func linesColors(c canvas) []fx.RGB {
	p := c.pal
	field := func(col fx.RGB, l float64) fx.RGB {
		return fx.Blend(p.Base, fx.Tone(col, l-fx.ToHSL(col).L, 0.7), linesFieldStrength)
	}
	if p.Dark() {
		return []fx.RGB{
			p.Green, p.Red,
			fx.Brighten(p.Green, 0.4), fx.Brighten(p.Red, 0.35),
			field(p.Green, 0.3), field(p.Red, 0.32),
		}
	}
	return []fx.RGB{
		p.Green, p.Red,
		fx.Tone(p.Green, -0.12, 1.1), fx.Tone(p.Red, -0.12, 1.1),
		field(p.Green, 0.78), field(p.Red, 0.8),
	}
}

// linesFieldStrength is how far the large fields go from the background
// towards their muted hue at their strongest.
const linesFieldStrength = 0.72

// linesLevel is the pixel row where the added (green, below) and deleted
// (red, above) fields meet, risen in while the bars grow.
func linesLevel(c canvas, ph float64) float64 {
	return ph * (1 - linesShare(c.r)*fx.OutCubic(phase(c.t, 0, 0.8)))
}

func paintLinesRain(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	plus, minus, plusHead, minusHead, low := col[0], col[1], col[2], col[3], col[4]
	share := linesShare(c.r)
	level := linesLevel(c, ph)
	paintLinesField(c, cv, col)
	// The meniscus where they meet, drifting slowly: a thin, calm line.
	fx.Waves(cv, level, ph*0.018, pw*0.5, c.clock*0.22, 2, fx.Blend(low, plus, 0.4), 0.45)

	in := fx.OutCubic(phase(c.t, 0, 0.5))
	none := c.r.Totals.LinesAdded <= 0 && c.r.Totals.LinesDeleted <= 0
	if none {
		in *= 0.5 // no lines either way: a quieter, even drizzle
	}
	lanes := 1 + cv.H/30 // drops per busy column
	drops := make([]fx.XDDrop, 0, cv.W*lanes)
	n := 0
	for x := range cv.W {
		// More drops towards the sides, where the text is not.
		side := math.Abs(float64(x)+0.5-pw/2) / math.Max(pw/2, 1)
		dense := 0.18 + 0.62*fx.Smoothstep(side)
		for k := range lanes {
			if fx.XDRand(c.seed, uint64(x), k) >= dense {
				continue
			}
			// Low-discrepancy sign: across the drops, exactly the ratio.
			n++
			add := math.Mod(0.5+float64(n)*0.6180339887, 1) < share
			r1, r2, r3 := fx.XDRand(c.seed, uint64(x), k+10), fx.XDRand(c.seed, uint64(x), k+20), fx.XDRand(c.seed, uint64(x), k+30)
			length := 6 + 14*r2
			// "+" rises gently (1–2.25 rows a second), "−" falls (1.5–3).
			speed := 2 + 2.5*r1
			if !add {
				speed = 3 + 3*r1
			}
			loop := ph + length + 4
			pos := math.Mod(r3*loop+speed*c.clock, loop) - 2
			d := fx.XDDrop{X: float64(x), Len: length, Down: !add, A: 0.6 * in, GlyphA: 0.95 * in}
			if add {
				d.Head, d.Trail, d.Glyph, d.GlyphColor = ph-pos, plus, '+', plusHead
			} else {
				d.Head, d.Trail, d.Glyph, d.GlyphColor = pos, minus, '−', minusHead
			}
			drops = append(drops, d)
		}
	}
	fx.XDTrails(cv, drops)
}

// paintLinesField paints the two large colour fields (no streaks, no
// wave): red above the level, green below, blended into each other over a
// band around it, and calmer (nearer the background) towards the top and
// bottom edges.
func paintLinesField(c canvas, cv *fx.Canvas, col []fx.RGB) {
	ph := float64(cv.PH())
	low, high := col[4], col[5]
	base := cv.Base
	level := linesLevel(c, ph)
	const n = 48 // stops down the screen: one gradient pass does it all
	stops := make(fx.Stops, n+1)
	for i := range stops {
		y := ph * float64(i) / n
		hue := fx.Blend(high, low, fx.Smoothstep((y-level+ph*0.18)/(ph*0.36)))
		edge := fx.Smoothstep(math.Min(y, ph-y) / (ph * 0.35))
		stops[i] = fx.Blend(base, hue, 0.6+0.4*edge)
	}
	// Towards the text the spotlight's card and its soft edge already sink
	// the fields into the background; a second full-screen pass for it
	// (tried: a glow) made every cell a different colour and the frame
	// slower, so the fields stay a single gradient.
	fx.LinearGradient(cv, 0, 0, 0, ph, stops, 1)
}

// linesMotif is where the two fields meet, in the colour of the larger side.
func linesMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	c.t = 1
	ph := float64(2 * h)
	m := fx.Motif{X: float64(w) / 2, Y: linesLevel(c, ph), R: math.Max(ph*0.15, 4), Color: col[0]}
	if linesShare(c.r) < 0.5 {
		m.Color = col[1]
	}
	return m
}

func hasLines(r *stats.Report) bool {
	return r.BusiestDay.Commits > 0 || r.Totals.LinesAdded+r.Totals.LinesDeleted > 0 || r.BiggestCommit != nil
}

func linesStory(c canvas) string {
	t, r := c.txt.Lines, c.r

	var busiest string
	if d := r.BusiestDay; d.Commits > 0 {
		when := c.weekdayName(d.Date)
		if day := c.day(d.Date); day != "" {
			when += ", " + day
		}
		n := fmt.Sprintf(t.BusiestCount, c.hl(c.num(count(d.Commits, phase(c.t, 0, 0.4)))))
		if d.Commits == 1 {
			n = t.BusiestOne
		}
		busiest = fmt.Sprintf(t.BusiestDay, c.hl(strings.TrimPrefix(when, ", "))) + "\n" + n
	}

	var lines, ratio string
	if a, d := r.Totals.LinesAdded, r.Totals.LinesDeleted; a+d > 0 {
		top := float64(max(a, d))
		p := phase(c.t, 0.2, 0.8)
		lines = c.barRows([]barRow{
			{label: fmt.Sprintf(t.Added, c.num(a)), frac: float64(a) / top, color: c.th.Good},
			{label: fmt.Sprintf(t.Deleted, c.num(d)), frac: float64(d) / top, color: c.th.Bad},
		}, c.blockW(), p)
		if a > 0 && c.t >= 0.8 {
			per100 := int(math.Round(100 * float64(d) / float64(a)))
			ratio = fmt.Sprintf(t.Ratio, c.hl(c.num(per100))) + "\n" +
				fg(c.th.Muted).Render(t.RatioWhy+" "+t.LinesWhy)
		}
	}

	var biggest string
	if b := r.BiggestCommit; b != nil && c.t >= 0.6 {
		subject := ansi.Truncate(`"`+clean(b.Subject)+`"`, c.w, "…")
		size := fmt.Sprintf(t.BiggestSize, c.hl(c.num(b.Added)), c.hl(c.num(b.Deleted)), c.hl(c.num(b.Files)))
		if b.Files == 1 {
			size = fmt.Sprintf(t.BiggestOne, c.hl(c.num(b.Added)), c.hl(c.num(b.Deleted)))
		}
		where := fmt.Sprintf(t.BiggestWhere, clean(b.Project), c.day(b.Date))
		biggest = c.heading(t.Biggest) + "\n" + subject + "\n" + fg(c.th.Muted).Render(where) + "\n" + size +
			"\n" + fg(c.th.Muted).Render(t.BiggestWhy)
		biggest = center(c.w, biggest)
	}
	return stack(c.h,
		center(c.w, busiest),
		centerBlock(c.w, lines),
		center(c.w, ratio),
		biggest,
	)
}
