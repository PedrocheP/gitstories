package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/heat"
	"github.com/PedrocheP/gitstories/internal/stats"
)

var commitsPage = story{id: "commits", render: commitsStory, scene: &commitsScene}

// commitsScene is "growth" (docs/ART-DIRECTION.md, 2): your year as a
// skyline. Twelve bold bars rise out of a slow green sea, one per month, as
// tall as that month's commits (the busiest one crowned with a glow);
// behind them a fainter skyline of every week's commits, on graph paper
// whose columns are the months. The bars grow with the counter, staggered
// month by month, and the sea drifts. Its motif is the busiest month's bar.
var commitsScene = Scene{Name: "growth", Colors: growthColors, Paint: paintGrowth, Motif: growthMotif}

func init() {
	// The skyline's colour field is shut by blinds that open onto the
	// fire, their edges glowing in the fire's orange (docs/ART-DIRECTION.md,
	// 2 → 3).
	sceneLinks[[2]string{"commits", "streak"}] = linkSpec{fx.KindBlinds, 0.45}
}

// growthColors: backdrop top, backdrop bottom, the bars, their tips, the
// weekly skyline (teal), the sea.
func growthColors(c canvas) []fx.RGB {
	p := c.pal
	g, teal := p.Green, fx.Shift(p.Green, 30)
	tip := fx.Brighten(g, 0.4)
	if !p.Dark() {
		tip = fx.Tone(g, -0.12, 1.1)
	}
	return []fx.RGB{
		sceneDepth(p, fx.Shift(g, 45), 0.4),
		sceneDepth(p, g, 0.3),
		g,
		tip,
		fx.Blend(teal, sceneDepth(p, teal, 0.2), 0.5),
		fx.Tone(fx.Shift(g, 40), -0.12, 1),
	}
}

// growthBars lays the twelve monthly bars on a pw×ph-pixel screen: the
// left edge of the first, the width of each slot, the line they stand on
// and their full heights (by commits, the busiest month the tallest).
func growthBars(r *stats.Report, pw, ph float64) (x0, step, baseY float64, hs [12]float64) {
	x0, baseY = pw*0.02, ph*0.9
	step = (pw - 2*x0) / 12
	top := 0
	for _, n := range r.Months {
		top = max(top, n)
	}
	for m, n := range r.Months {
		share := 0.0
		if top > 0 {
			share = float64(max(n, 0)) / float64(top)
		}
		hs[m] = ph * (0.06 + 0.66*share)
	}
	return x0, step, baseY, hs
}

// growthWeeks is commits per week (from the calendar), up to 53 weeks.
func growthWeeks(r *stats.Report) []int {
	weeks := make([]int, (len(r.Calendar)+6)/7)
	for d, n := range r.Calendar {
		weeks[d/7] += max(n, 0)
	}
	return weeks
}

func paintGrowth(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	top, bottom, bar, tip, weekly, sea := col[0], col[1], col[2], col[3], col[4], col[5]
	fx.LinearGradient(cv, 0, 0, 0, ph, fx.Stops{top, bottom}, 1)

	x0, step, baseY, hs := growthBars(c.r, pw, ph)
	// Graph paper: a column per month and a line every four rows.
	grid := fx.Blend(bottom, tip, 0.22)
	for y := 7.0; y < ph; y += 8 {
		fx.Box(cv, 0, y, pw, y+1, grid, 0.3)
	}
	for m := range 13 {
		x := x0 + float64(m)*step
		fx.Box(cv, x-0.5, 0, x+0.5, ph, grid, 0.5)
	}

	// Every week's commits, a fainter skyline behind the months.
	if weeks := growthWeeks(c.r); len(weeks) > 0 {
		most := 0
		for _, n := range weeks {
			most = max(most, n)
		}
		grow := fx.OutCubic(phase(c.t, 0, 0.7))
		wh := make([]float64, len(weeks))
		for i, n := range weeks {
			if most > 0 {
				wh[i] = ph * (0.03 + 0.6*float64(n)/float64(most)) * grow
			}
		}
		fx.Skyline(cv, 0, pw, baseY, wh, 1, weekly, 0.75)
	}

	// The months: rising one after another with the counter.
	best, bestH := 0, 0.0
	for m, h := range hs {
		if h > bestH {
			best, bestH = m, h
		}
	}
	gap := math.Max(step*0.22, 1)
	for m, full := range hs {
		h := full * fx.OutCubic(phase(c.t, 0.025*float64(m), 0.5+0.025*float64(m)))
		if h < 0.5 {
			continue
		}
		l, r := x0+float64(m)*step+gap/2, x0+float64(m+1)*step-gap/2
		share := (full/ph - 0.06) / 0.66
		fx.Box(cv, l, baseY-h, r, baseY, fx.Blend(bar, tip, 0.15+0.35*share), 1)
		fx.Box(cv, l, baseY-h, r, baseY-h+math.Min(3, h), tip, 1) // the bar's lit top
		if m == best {
			// The busiest month wears a slow, soft crown of light.
			fx.Glow(cv, (l+r)/2, baseY-h, math.Max(step*1.1, 8), tip, 0.35+0.1*fx.Breathe(c.clock, 0.2))
		}
	}

	// The sea the skyline grows out of, drifting both ways, slowly.
	fx.Waves(cv, baseY-ph*0.015, ph*0.018, pw*0.45, c.clock*0.12, 0, fx.Blend(sea, weekly, 0.4), 0.9)
	fx.Waves(cv, baseY+ph*0.035, ph*0.015, pw*0.3, -c.clock*0.09+2, 0, sea, 1)
}

// growthMotif is the busiest month's bar, fully grown, in green.
func growthMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	pw, ph := float64(w), float64(2*h)
	x0, step, baseY, hs := growthBars(c.r, pw, ph)
	m, _ := busiestMonth(c.r)
	bh := hs[m]
	return fx.Motif{
		X: x0 + (float64(m)+0.5)*step, Y: baseY - bh/2,
		R: math.Max(math.Max(step*0.5, bh*0.35), 6), Color: col[2],
	}
}

// 2 · Commits: the headline number, how it spreads over the year (active
// days, average per active day) and a calendar that fills in week by week.
func commitsStory(c canvas) string {
	t, r := c.txt.Commits, c.r
	total := r.Totals.Commits
	p := phase(c.t, 0, 0.6)

	big := fg(c.th.Number).Bold(true).Render(bigNumber(c.num(count(total, p))))
	unit := t.Unit
	if total == 1 {
		unit = t.UnitOne
	}
	unit = fg(c.th.Text).Bold(true).Render(fmt.Sprintf(unit, r.Year))

	days := len(r.Calendar)
	var facts []string
	if days > 0 {
		pct := fmtFloat1(100 * float64(r.Totals.ActiveDays) / float64(days))
		facts = append(facts, fmt.Sprintf(t.ActiveDays, c.hl(c.num(count(r.Totals.ActiveDays, p))), c.hl(pct), days))
	}
	if r.Totals.ActiveDays > 0 {
		avg := fmtFloat1(float64(total) / float64(r.Totals.ActiveDays))
		facts = append(facts, fmt.Sprintf(t.PerDay, c.hl(avg)))
	}

	cal, legend := calendar(c, phase(c.t, 0.1, 1))

	var month string
	if m, n := busiestMonth(r); n > 0 {
		month = fmt.Sprintf(t.BusiestMon, c.hl(c.lang.MonthsLong[m]), c.hl(c.num(n)))
	}
	return stack(c.h,
		center(c.w, big+"\n"+unit),
		center(c.w, strings.Join(facts, "\n")),
		center(c.w, cal),
		center(c.w, legend+"\n"+fg(c.th.Muted).Render(t.CalendarWhy)),
		center(c.w, month),
	)
}

// busiestMonth returns the month with most commits (earliest on a tie).
func busiestMonth(r *stats.Report) (month, commits int) {
	for m, n := range r.Months {
		if n > commits {
			month, commits = m, n
		}
	}
	return month, commits
}

// calendar draws the year as weeks (columns, Monday on top) with month names
// above, revealed left to right as p goes 0 → 1. It returns the calendar
// and its legend, which spells out how many commits each shade means.
func calendar(c canvas, p float64) (cal, legend string) {
	r := c.r
	days := len(r.Calendar)
	if days == 0 {
		return "", ""
	}
	offset := (int(time.Date(r.Year, 1, 1, 0, 0, 0, 0, time.UTC).Weekday()) + 6) % 7 // Monday = 0
	cols := (offset + days + 6) / 7
	const labelW = 4
	cellW := 1
	if c.w >= labelW+2*cols {
		cellW = 2
	}
	if c.w < labelW+cols {
		return "", "" // too narrow to be readable: leave it out
	}
	ranges := heat.Ranges(r.Calendar)
	shown := int(p*float64(cols) + 0.999)
	muted := fg(c.th.Muted)

	// Month names over the column of each month's first day.
	head := []rune(strings.Repeat(" ", labelW+cols*cellW))
	free := 0
	for m := range 12 {
		d := time.Date(r.Year, time.Month(m+1), 1, 0, 0, 0, 0, time.UTC).YearDay() - 1
		x := labelW + (offset+d)/7*cellW
		name := []rune(c.lang.MonthsShort[m])
		if x < free || x+len(name) > len(head) {
			continue
		}
		copy(head[x:], name)
		free = x + len(name) + 1
	}
	rows := []string{muted.Render(strings.TrimRight(string(head), " "))}

	for wd := range 7 {
		var b strings.Builder
		label := ""
		if wd%2 == 0 && wd < 6 { // Mon, Wed, Fri like GitHub
			label = c.lang.WeekdaysShort[wd]
		}
		b.WriteString(muted.Render(fmt.Sprintf("%-*s", labelW, label)))
		for col := range cols {
			i := col*7 + wd - offset
			switch {
			case i < 0 || i >= days || col >= shown:
				b.WriteString(strings.Repeat(" ", cellW))
			default:
				b.WriteString(c.heatCell(heat.Level(r.Calendar[i], ranges), cellW))
			}
		}
		rows = append(rows, strings.TrimRight(b.String(), " "))
	}
	// Left-align rows inside the block so centring keeps the grid straight.
	cal = lipgloss.NewStyle().Width(labelW + cols*cellW).Render(strings.Join(rows, "\n"))

	return cal, c.heatLegend(ranges, c.txt.Commits.LegendUnit)
}
