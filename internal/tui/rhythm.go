package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/heat"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// 4 · Rhythm

var rhythmPage = story{id: "rhythm", render: rhythmStory, scene: &rhythmScene}

// rhythmScene is "sky of the day" (docs/ART-DIRECTION.md, 4): the sky at
// your peak hour. Dawn (5–8) is peach and pink, day (8–17) blue with a
// yellow sun, dusk (17–21) orange and purple, night (21–5) deep indigo
// with twinkling stars and a moon. The sun or moon rises along an arc to
// where that hour puts it, with slow rays; hills close the horizon.
var rhythmScene = Scene{Name: "sky", Colors: skyColors, Paint: paintSky, Motif: skyMotif}

// skyTime is the part of the day a peak hour falls in.
type skyTime int

const (
	skyDawn skyTime = iota
	skyDay
	skyDusk
	skyNight
)

func skyFor(hour int) skyTime {
	switch h := ((hour % 24) + 24) % 24; {
	case h >= 5 && h < 8:
		return skyDawn
	case h >= 8 && h < 17:
		return skyDay
	case h >= 17 && h < 21:
		return skyDusk
	}
	return skyNight
}

// skyColors: sky top, sky middle, horizon, sun or moon, hills, stars.
func skyColors(c canvas) []fx.RGB {
	p := c.pal
	switch skyFor(c.r.Rhythm.PeakHour) {
	case skyDawn:
		return []fx.RGB{
			fx.Tone(fx.Blend(p.Blue, p.Magenta, 0.5), -0.15, 1),
			fx.Blend(p.Magenta, p.Red, 0.3),
			fx.Brighten(fx.Blend(p.Orange, p.Yellow, 0.4), 0.2),
			fx.Brighten(p.Yellow, 0.35),
			fx.Tone(fx.Blend(p.Magenta, p.Blue, 0.5), -0.3, 0.8),
			fx.Brighten(p.Yellow, 0.6),
		}
	case skyDay:
		return []fx.RGB{
			fx.Tone(p.Blue, -0.05, 1.1),
			fx.Blend(p.Blue, p.Cyan, 0.55),
			fx.Brighten(p.Cyan, 0.35),
			p.Yellow,
			fx.Tone(p.Green, -0.2, 1),
			fx.Brighten(p.Yellow, 0.6),
		}
	case skyDusk:
		return []fx.RGB{
			fx.Tone(fx.Blend(p.Blue, p.Magenta, 0.6), -0.25, 1),
			p.Magenta,
			p.Orange,
			fx.Blend(p.Orange, p.Red, 0.35),
			fx.Tone(fx.Blend(p.Blue, p.Magenta, 0.3), -0.4, 0.8),
			fx.Brighten(p.Orange, 0.5),
		}
	}
	return []fx.RGB{
		fx.Tone(fx.Shift(p.Blue, 15), -0.45, 0.9),
		fx.Tone(fx.Shift(p.Blue, 10), -0.35, 0.9),
		fx.Tone(fx.Blend(p.Blue, p.Magenta, 0.5), -0.25, 0.9),
		fx.Brighten(fx.Blend(p.Fg, p.Yellow, 0.35), 0.2),
		fx.Tone(p.Blue, -0.55, 0.6),
		fx.Brighten(p.Yellow, 0.6),
	}
}

// skyBody is where the sun (or moon) stands on a pw×ph-pixel screen, and
// its radius: on an arc from the left of the horizon to the right, at the
// share of its day that the peak hour is, risen in as the story enters.
func skyBody(c canvas, pw, ph float64) (x, y, r float64) {
	h := ((c.r.Rhythm.PeakHour % 24) + 24) % 24
	var f float64 // 0 = rising on the left … 1 = setting on the right
	switch skyFor(h) {
	case skyDawn:
		f = 0.04 + 0.18*(float64(h-5)+0.5)/3
	case skyDay:
		f = (float64(h-8) + 0.5) / 9
	case skyDusk:
		f = 0.78 + 0.18*(float64(h-17)+0.5)/4
	default:
		f = (float64((h-21+24)%24) + 0.5) / 8
	}
	horizon := ph * 0.84
	r = math.Max(4, 0.12*math.Min(pw, ph))
	// A squarish arc (a superellipse) that hugs the screen's edges, where
	// the text's card is not: up the left side, along the top, down the
	// right.
	s, co := math.Sincos(math.Pi * (1 - f))
	x = pw/2 + (pw/2-r)*math.Copysign(math.Sqrt(math.Abs(co)), co)
	y = horizon - ph*0.75*math.Sqrt(math.Abs(s))
	y += (1 - fx.OutCubic(phase(c.t, 0, 0.7))) * ph * 0.3 // rising in
	return x, y, r
}

func paintSky(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	top, mid, low, body, hills, stars := col[0], col[1], col[2], col[3], col[4], col[5]
	night := skyFor(c.r.Rhythm.PeakHour) == skyNight
	horizon := ph * 0.84
	sky := fx.Stops{top, mid, low}
	fx.LinearGradient(cv, 0, 0, 0, horizon, sky, 1)
	if night {
		fx.Starfield(cv, c.seed, c.clock, 0.035, stars)
	}
	x, y, r := skyBody(c, pw, ph)
	if !night {
		fx.Rays(cv, x, y, 14, c.clock*0.015, r*1.5, math.Max(pw, ph)*0.9, body, 0.2)
	}
	fx.Glow(cv, x, y, r*3.5, body, 0.4)
	fx.Disc(cv, x, y, r, body, 1)
	if night { // a crescent: the sky takes a bite out of the moon
		fx.Disc(cv, x+r*0.45, y-r*0.25, r*0.85, sky.At(y/horizon), 1)
	}
	// Two rows of hills drifting very slowly.
	fx.Waves(cv, horizon-ph*0.02, ph*0.025, pw*0.55, c.clock*0.03+1, 0, fx.Blend(hills, low, 0.4), 1)
	fx.Waves(cv, horizon+ph*0.04, ph*0.03, pw*0.8, -c.clock*0.02, 0, hills, 1)
}

// skyMotif is the sun or moon, where it ends up.
func skyMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	c.t = 1
	x, y, r := skyBody(c, float64(w), float64(2*h))
	return fx.Motif{X: x, Y: y, R: r, Color: col[3]}
}

func hasRhythm(r *stats.Report) bool {
	for _, row := range r.Rhythm.Grid {
		for _, n := range row {
			if n > 0 {
				return true
			}
		}
	}
	return false
}

func rhythmStory(c canvas) string {
	t, r := c.txt.Rhythm, c.r
	hour := fmt.Sprintf("%02d:00–%02d:00", r.Rhythm.PeakHour%24, (r.Rhythm.PeakHour+1)%24)
	day := c.lang.WeekdaysLong[min(max(r.Rhythm.PeakWeekday, 0), 6)]
	facts := fmt.Sprintf(t.PeakHour, c.hl(hour)) + "\n" + fmt.Sprintf(t.PeakDay, c.hl(day))

	grid, legend := hourGrid(c, phase(c.t, 0.05, 0.8))

	// The same sentences the persona uses, so the numbers always agree.
	shares := []string{
		fmt.Sprintf(c.lang.PersonaWhy[stats.MetricNightShare], pct(r.Rhythm.NightShare)),
		fmt.Sprintf(c.lang.PersonaWhy[stats.MetricMorningShare], pct(r.Rhythm.MorningShare)),
		fmt.Sprintf(c.lang.PersonaWhy[stats.MetricWeekendShare], pct(r.Rhythm.WeekendShare)),
	}
	return stack(c.h,
		center(c.w, c.heading(t.Title)),
		centerBlock(c.w, grid),
		center(c.w, legend+"\n"+fg(c.th.Muted).Render(t.GridWhy)),
		center(c.w, facts),
		center(c.w, fg(c.th.Muted).Render(strings.Join(shares, "\n"))),
	)
}

// hourGrid draws weekdays (rows) × hours (columns), revealed left to right as
// p goes 0 → 1, with a legend of what each shade means.
func hourGrid(c canvas, p float64) (grid, legend string) {
	const labelW = 4
	cellW := 1
	if c.w >= labelW+2*24 {
		cellW = 2
	}
	var flat []int
	for _, row := range c.r.Rhythm.Grid {
		flat = append(flat, row[:]...)
	}
	ranges := heat.Ranges(flat)
	shown := int(p*24 + 0.999)
	muted := fg(c.th.Muted)

	// Hour labels every 3 hours (6 when cells are narrow).
	step := 3
	if cellW == 1 {
		step = 6
	}
	head := []rune(strings.Repeat(" ", labelW+24*cellW))
	for h := 0; h < 24; h += step {
		copy(head[labelW+h*cellW:], []rune(fmt.Sprintf("%d", h)))
	}
	rows := []string{muted.Render(strings.TrimRight(string(head), " "))}
	for wd := range 7 {
		var b strings.Builder
		b.WriteString(muted.Render(padRight(c.lang.WeekdaysShort[wd], labelW)))
		for h := range 24 {
			if h >= shown {
				b.WriteString(strings.Repeat(" ", cellW))
				continue
			}
			b.WriteString(c.heatCell(heat.Level(c.r.Rhythm.Grid[wd][h], ranges), cellW))
		}
		rows = append(rows, strings.TrimRight(b.String(), " "))
	}
	return strings.Join(rows, "\n"), c.heatLegend(ranges, c.txt.Rhythm.LegendUnit)
}
