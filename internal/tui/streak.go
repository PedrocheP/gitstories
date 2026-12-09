package tui

import (
	"fmt"
	"math"

	"github.com/PedrocheP/gitstories/internal/fx"
)

// 3 · Longest streak

var streakPage = story{id: "streak", render: streakStory, scene: &streakScene}

// streakScene is "fire" (docs/ART-DIRECTION.md, 3): flames rise from the
// bottom, as tall as the streak is long (fullStreak days or more = full
// height), growing while the counter rolls up, with embers drifting off
// their tips, over a warm glow. Its motif, the fire's heart, is what the
// next story's sun grows out of.
var streakScene = Scene{Name: "fire", Colors: fireColors, Paint: paintFire, Motif: fireMotif}

// fullStreak is the streak (days) whose flames reach full height.
const fullStreak = 31

// fireColors: white-hot, yellow, orange, red, deep red, from the theme.
func fireColors(c canvas) []fx.RGB {
	p := c.pal
	return []fx.RGB{
		fx.Brighten(p.Yellow, 0.45),
		p.Yellow,
		p.Orange,
		p.Red,
		fx.Tone(p.Red, -0.28, 1.1),
	}
}

// flameHeight is how tall the fire stands (pixels) on a screen ph pixels
// tall: a share of it set by the streak, grown in with the counter.
func flameHeight(c canvas, ph float64) float64 {
	days := float64(max(c.r.LongestStreak.Days, 0))
	share := 0.18 + 0.62*math.Min(days/fullStreak, 1)
	return ph * share * fx.OutCubic(phase(c.t, 0, 0.6))
}

func paintFire(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	hot, yellow, orange, red, deep := col[0], col[1], col[2], col[3], col[4]
	// A hot sky: deep crimson high up, an orange glow low down.
	fx.LinearGradient(cv, 0, 0, 0, ph, fx.Stops{fx.Tone(deep, -0.08, 1), deep, fx.Blend(deep, red, 0.6), fx.Blend(red, orange, 0.5)}, 1)
	fh := flameHeight(c, ph)
	fx.Glow(cv, pw/2, ph, math.Max(fh*2.2, ph*0.4), orange, 0.45)
	fx.Flames(cv, c.seed, c.clock, -pw*0.05, pw*1.05, ph+1, fh, fx.Stops{hot, yellow, orange, red, deep}, 1)
	fx.Sparks(cv, c.seed+7, c.clock, 0, pw, ph-fh*0.5, fh+ph*0.25, cv.W*cv.H/70, fx.Stops{hot, yellow, orange, red})
}

// fireMotif is the heart of the fire: low in the middle, in orange.
func fireMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	ph := float64(2 * h)
	fh := flameHeight(c, ph)
	return fx.Motif{X: float64(w) / 2, Y: ph - fh*0.4, R: math.Max(fh*0.5, 6), Color: col[2]}
}

func streakStory(c canvas) string {
	t, s := c.txt.Streak, c.r.LongestStreak
	p := phase(c.t, 0, 0.6)

	big := fg(c.th.Number).Bold(true).Render(bigNumber(c.num(count(s.Days, p))))
	unit := t.Unit
	if s.Days == 1 {
		unit = t.UnitOne
	}
	unit = fg(c.th.Text).Bold(true).Render(unit)

	var when string
	if from, to := c.day(s.Start), c.day(s.End); from != "" && to != "" && phase(c.t, 0.3, 0.6) > 0 {
		if s.Days == 1 || s.Start == s.End {
			when = fmt.Sprintf(t.RangeOne, c.hl(from))
		} else {
			when = fmt.Sprintf(t.Range, c.hl(from), c.hl(to))
		}
	}

	// The streak against the whole year: how much of it you were on a roll.
	var share string
	if days := len(c.r.Calendar); days > 0 {
		frac := float64(s.Days) / float64(days)
		w := min(c.blockW(), 60)
		share = c.bar(frac, w, phase(c.t, 0.2, 1), nil) + "\n" +
			center(w, fg(c.th.Muted).Render(fmt.Sprintf(t.OfYear, fmtFloat1(100*frac))))
	}
	return stack(c.h,
		center(c.w, big+"\n"+unit),
		center(c.w, when),
		centerBlock(c.w, share),
		c.note(t.What),
	)
}
