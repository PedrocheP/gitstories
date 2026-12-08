package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/PedrocheP/gitstories/internal/heat"
	"github.com/PedrocheP/gitstories/internal/stats"
)

var commitsPage = story{id: "commits", render: commitsStory}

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
