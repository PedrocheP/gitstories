package tui

import (
	"fmt"
	"strings"

	"github.com/PedrocheP/gitstories/internal/heat"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// 4 · Rhythm

var rhythmPage = story{id: "rhythm", render: rhythmStory}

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
