package tui

import (
	"fmt"
	"math"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// 10 · Against last year

var vsLastPage = story{id: "vs-last-year", render: vsLastStory, scene: &vsLastScene}

// vsLastScene is "two mountains" (docs/ART-DIRECTION.md, 10): last year
// stands on the left as a ghost (a faint fill and a dashed outline), this
// year on the right as a teal mountain with a gold-lit summit and contour
// lines, each as tall as that year's commits (the taller one won). This
// year's mountain rises while the counter rolls; the ghost fades in first.
// A gold sun glows slowly over the winner and bands of mist drift across.
// With no commits last year there is one mountain.
var vsLastScene = Scene{Name: "mountains", Colors: vsLastColors, Paint: paintVsLast, Motif: vsLastMotif}

func init() {
	// The winner's sunlit summit swells, travels and opens onto the summary
	// (docs/ART-DIRECTION.md, 10 → 11).
	sceneLinks[[2]string{"vs-last-year", "summary"}] = linkSpec{fx.KindMorph, 0.45}
}

// vsLastColors: gold, teal, deep teal, sky top, sky low, ghost.
func vsLastColors(c canvas) []fx.RGB {
	p := c.pal
	gold := fx.Blend(p.Yellow, p.Orange, 0.35)
	teal := fx.Shift(fx.Blend(p.Cyan, p.Green, 0.2), -10)
	ghost := fx.Blend(fx.Blend(p.Fg, teal, 0.25), p.Base, 0.4)
	if p.Dark() {
		top := fx.Tone(teal, -0.42, 0.7)
		return []fx.RGB{gold, teal, fx.Tone(teal, -0.28, 1), top, fx.Blend(top, gold, 0.4), ghost}
	}
	// A pale sky: the headline counts up over it and its card's edge moves
	// a little with every digit, so a sky dark enough to be pulled lighter
	// near the text would shimmer there. Pale enough, it is left alone.
	top := fx.Tone(teal, 0.34, 0.6)
	for i := 0; i < 20 && fx.Luminance(top) < 0.74; i++ {
		top = fx.Tone(top, 0.02, 1)
	}
	return []fx.RGB{gold, teal, fx.Tone(teal, -0.18, 1), top, fx.Blend(top, fx.Brighten(gold, 0.4), 0.55), ghost}
}

// vsLastPeak is one mountain: the column of its summit, its height and
// half its base width (pixels).
type vsLastPeak struct{ x, h, half float64 }

// ridge is the pixel row of the mountain's outline at column x: a sharp
// summit with concave flanks, a shoulder, and a rough crest (never rough
// at the summit itself, so its height is exact).
func (p vsLastPeak) ridge(seed uint64, ph float64) func(x float64) float64 {
	return func(x float64) float64 {
		t := math.Abs(x-p.x) / p.half
		if t >= 1.4 {
			return ph + 2
		}
		main := math.Pow(math.Max(1-t, 0), 1.5)
		side := 1.0
		if x < p.x {
			side = -1
		}
		st := math.Abs(x-(p.x+side*p.half*0.45)) / (p.half * 0.5)
		shoulder := 0.42 * math.Pow(math.Max(1-st, 0), 1.3)
		f := math.Max(main, shoulder)
		f += 0.06 * (fx.Noise(x*0.07, 0.5, seed) - 0.5) * math.Min(t*4, 1) * f
		return ph - p.h*f
	}
}

// vsLastPeaks are the ghost (last year, ok false without commits) and this
// year's mountain on a pw×ph-pixel screen at progress t.
func vsLastPeaks(c canvas, pw, ph float64) (ghost vsLastPeak, ok bool, now vsLastPeak) {
	cur, prev := max(c.r.Totals.Commits, 0), max(c.r.PreviousYear.Commits, 0)
	top := float64(max(cur, prev, 1))
	tall := ph * 0.7
	h := func(n int) float64 { return tall * math.Max(float64(n)/top, 0.12) }
	half := math.Max(pw*0.4, ph*0.6)
	grow := fx.OutCubic(phase(c.t, 0, 0.6))
	if prev <= 0 {
		return vsLastPeak{}, false, vsLastPeak{pw * 0.8, h(cur) * grow, half}
	}
	return vsLastPeak{pw * 0.17, h(prev), half}, true, vsLastPeak{pw * 0.83, h(cur) * grow, half}
}

// vsLastSun is where the sun stands: high on the winner's side (this
// year's on a tie), out near the edge, clear of the headline's card.
func vsLastSun(c canvas, pw, ph float64) (x, y, r float64) {
	x = pw * 0.88
	if c.r.PreviousYear.Commits > max(c.r.Totals.Commits, 0) { // the ghost, on the left
		x = pw * 0.12
	}
	return x, ph * 0.2, math.Max(3, 0.06*math.Min(pw, ph))
}

func paintVsLast(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	gold, teal, deep, skyTop, skyLow, ghostCol := col[0], col[1], col[2], col[3], col[4], col[5]
	mist := fx.Blend(ghostCol, skyLow, 0.3)
	fx.LinearGradient(cv, 0, 0, 0, ph, fx.Stops{skyTop, fx.Blend(skyTop, skyLow, 0.5), skyLow}, 1)

	sx, sy, sr := vsLastSun(c, pw, ph)
	fx.Glow(cv, sx, sy, sr*(4.2+0.4*fx.Breathe(c.clock, 0.07)), gold, 0.45)
	fx.Disc(cv, sx, sy, sr, fx.Brighten(gold, 0.15), 1)
	// High mist behind the mountains.
	fx.Waves(cv, ph*0.48, ph*0.02, pw*0.9, c.clock*0.05, ph*0.04, mist, 0.2)

	ghost, ok, now := vsLastPeaks(c, pw, ph)
	var ghostRidge func(float64) float64
	if ok {
		ghostRidge = ghost.ridge(c.seed+1, ph)
		in := fx.OutCubic(phase(c.t, 0, 0.3))
		fx.XDRidge(cv, ghostRidge, ph-ghost.h, fx.Stops{ghostCol, fx.Blend(ghostCol, deep, 0.5)}, 0.42*in)
	}
	if now.h > 0.5 {
		r := now.ridge(c.seed+2, ph)
		fx.XDRidge(cv, r, ph-now.h, fx.Stops{gold, fx.Blend(gold, teal, 0.6), teal, deep, deep}, 1)
		fx.XDContours(cv, r, math.Max(ph*0.07, 4), 0.9, fx.Blend(teal, gold, 0.45), 0.35)
	}
	if ok { // the ghost's outline stays visible over this year's mountain
		fx.XDRidgeLine(cv, ghostRidge, 1.6, 5, ghostCol, 0.9*fx.OutCubic(phase(c.t, 0, 0.3)))
	}
	// Low mist in front, drifting the other way.
	fx.Waves(cv, ph*0.8, ph*0.02, pw*0.6, 2-c.clock*0.07, ph*0.05, mist, 0.25)
	fx.Waves(cv, ph*0.92, ph*0.015, pw*0.75, 4+c.clock*0.06, ph*0.06, mist, 0.3)
}

// vsLastMotif is the winner's summit, in gold.
func vsLastMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	c.t = 1
	pw, ph := float64(w), float64(2*h)
	ghost, ok, now := vsLastPeaks(c, pw, ph)
	p := now
	if ok && c.r.PreviousYear.Commits > c.r.Totals.Commits {
		p = ghost
	}
	return fx.Motif{X: p.x, Y: ph - p.h, R: math.Max(ph*0.1, 4), Color: col[0]}
}

func hasPrevYear(r *stats.Report) bool {
	p := r.PreviousYear.CommitsChangePct
	return p != nil && !math.IsNaN(*p) && !math.IsInf(*p, 0)
}

func vsLastStory(c canvas) string {
	t, r := c.txt.VsLast, c.r
	prev := r.PreviousYear
	change := *prev.CommitsChangePct
	p := phase(c.t, 0, 0.6)

	label := t.More
	switch {
	case math.Abs(change) < 0.05:
		label = t.Same
	case change < 0:
		label = t.Fewer
	}
	// The sign is part of the big number; it counts up like the others.
	big := fg(c.th.Number).Bold(true).Render(bigNumber(signedPct(change * p)))
	unit := fg(c.th.Text).Bold(true).Render(fmt.Sprintf(label, prev.Year))

	pair := func(head string, now, before int) string {
		top := float64(max(now, before, 1))
		return c.heading(head) + "\n" + c.barRows([]barRow{
			{label: fmt.Sprint(prev.Year), frac: float64(before) / top, value: c.num(before), color: c.th.Muted},
			{label: fmt.Sprint(r.Year), frac: float64(now) / top, value: c.num(now)},
		}, min(c.blockW(), 50), phase(c.t, 0.3, 1))
	}
	return stack(c.h,
		center(c.w, big+"\n"+unit),
		centerBlock(c.w, pair(t.Commits, r.Totals.Commits, prev.Commits)),
		centerBlock(c.w, pair(t.ActiveDays, r.Totals.ActiveDays, prev.ActiveDays)),
		c.note(t.Why),
	)
}
