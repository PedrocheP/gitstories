package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// canvas is everything a story needs to draw one frame.
type canvas struct {
	r    *stats.Report
	opt  *Options
	txt  *i18n.Stories
	th   Theme
	t    float64 // animation progress of this story, 0 → 1
	w, h int     // the area the story may use
}

// hl highlights a number inside a sentence.
func (c canvas) hl(s string) string { return fg(c.th.Accent).Bold(true).Render(s) }

func (c canvas) num(n int) string { return fmtInt(n, c.txt.Thousands) }

// story is one full-screen page.
type story struct {
	id     string
	render func(c canvas) string
}

// buildStories returns the stories for a report, in docs/SCOPE.md order.
func buildStories(r *stats.Report) []story {
	return []story{
		{id: "intro", render: introStory},
		{id: "commits", render: commitsStory},
	}
}

// 1 · Intro: the year, and what was scanned, so the numbers that follow can
// be trusted ("all my repos, clones counted once").
func introStory(c canvas) string {
	t, r := c.txt.Intro, c.r
	year := fg(c.th.Number).Bold(true).Render(bigNumber(fmt.Sprintf(t.Title, r.Year)))
	sub := fg(c.th.Text).Bold(true).Render(t.Subtitle)

	var lines []string
	if p := phase(c.t, 0.25, 0.55); p > 0 {
		lines = append(lines, fmt.Sprintf(t.Scanned, c.hl(c.num(count(r.Scan.Repos, p))), c.opt.Root))
		if merged := r.Scan.Repos - r.Scan.Projects; merged > 0 {
			lines = append(lines, fmt.Sprintf(t.Clones, c.hl(c.num(count(merged, p)))))
		}
	}
	if p := phase(c.t, 0.5, 0.8); p > 0 {
		lines = append(lines, fmt.Sprintf(t.Active, c.hl(c.num(count(activeProjects(r), p))), c.hl(c.num(r.Scan.Projects))))
	}
	var who string
	if c.t >= 0.8 && len(r.Identity) > 0 {
		who = fg(c.th.Muted).Render(fmt.Sprintf(t.Identity, strings.Join(r.Identity, ", ")))
	}
	return stack(c.h,
		center(c.w, year),
		center(c.w, sub),
		center(c.w, strings.Join(lines, "\n")),
		center(c.w, who),
	)
}

// activeProjects is how many projects had your commits this year.
func activeProjects(r *stats.Report) int {
	n := 0
	for _, p := range r.Projects {
		if p.Commits > 0 {
			n++
		}
	}
	return n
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
		month = fmt.Sprintf(t.BusiestMon, c.hl(c.txt.MonthsLong[m]), c.hl(c.num(n)))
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

// heatGlyphs draw calendar levels; the shape alone tells the level, so the
// calendar still reads without colour (NO_COLOR, colour-blind users).
var heatGlyphs = [5]string{"·", "░", "▒", "▓", "█"}

// heatRanges splits the commit counts of active days into at most four
// ranges by quartile, e.g. [1,1] [2,3] [4,6] [7,21]. Ranges never overlap,
// so with few distinct counts there are fewer ranges.
func heatRanges(cal []int) [][2]int {
	var nz []int
	for _, n := range cal {
		if n > 0 {
			nz = append(nz, n)
		}
	}
	if len(nz) == 0 {
		return nil
	}
	sort.Ints(nz)
	var out [][2]int
	lo := 1
	for k := 1; k <= 4; k++ {
		hi := nz[(k*len(nz)+3)/4-1]
		if hi >= lo {
			out = append(out, [2]int{lo, hi})
			lo = hi + 1
		}
	}
	return out
}

// heatLevel maps a day's commits to 0–4; the busiest range is always 4.
func heatLevel(n int, ranges [][2]int) int {
	if n <= 0 {
		return 0
	}
	for i, rg := range ranges {
		if n <= rg[1] {
			return 4 - (len(ranges) - 1 - i)
		}
	}
	return 4
}

func (c canvas) heatCell(level, width int) string {
	// Wide cells are a glyph and a gap, like GitHub's spaced squares.
	s := heatGlyphs[level] + strings.Repeat(" ", width-1)
	st := fg(c.th.Heat[level])
	if level == 4 && c.th.BoldTop {
		st = st.Bold(true)
	}
	return st.Render(s)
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
	ranges := heatRanges(r.Calendar)
	shown := int(p*float64(cols) + 0.999)
	muted := fg(c.th.Muted)

	// Month names over the column of each month's first day.
	head := []rune(strings.Repeat(" ", labelW+cols*cellW))
	free := 0
	for m := range 12 {
		d := time.Date(r.Year, time.Month(m+1), 1, 0, 0, 0, 0, time.UTC).YearDay() - 1
		x := labelW + (offset+d)/7*cellW
		name := []rune(c.txt.MonthsShort[m])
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
			label = c.txt.WeekdaysShort[wd]
		}
		b.WriteString(muted.Render(fmt.Sprintf("%-*s", labelW, label)))
		for col := range cols {
			i := col*7 + wd - offset
			switch {
			case i < 0 || i >= days || col >= shown:
				b.WriteString(strings.Repeat(" ", cellW))
			default:
				b.WriteString(c.heatCell(heatLevel(r.Calendar[i], ranges), cellW))
			}
		}
		rows = append(rows, strings.TrimRight(b.String(), " "))
	}
	// Left-align rows inside the block so centring keeps the grid straight.
	cal = lipgloss.NewStyle().Width(labelW + cols*cellW).Render(strings.Join(rows, "\n"))

	parts := []string{c.heatCell(0, 1) + " " + muted.Render(c.txt.Commits.LegendNone)}
	for i, rg := range ranges {
		lv := 4 - (len(ranges) - 1 - i)
		label := c.num(rg[0])
		if rg[1] != rg[0] {
			label += "–" + c.num(rg[1])
		}
		parts = append(parts, c.heatCell(lv, 1)+" "+label)
	}
	legend = strings.Join(parts, "   ") + "   " + muted.Render(c.txt.Commits.LegendUnit)
	return cal, legend
}
