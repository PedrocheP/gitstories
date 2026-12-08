package tui

import (
	"fmt"
	"image/color"
	"math"
	"slices"
	"sort"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/heat"
	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// canvas is everything a story needs to draw one frame.
type canvas struct {
	r    *stats.Report
	opt  *Options
	txt  *i18n.Stories
	lang *i18n.Text // shared text: months, weekdays, personas
	th   Theme
	t    float64 // animation progress of this story, 0 → 1
	w, h int     // the area the story may use

	// Result of the last "save card" key press, shown by the summary.
	saved   string // the file written, "" if none
	saveErr error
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
// A story with nothing to say for this report (no languages, no previous
// year…) is left out, so the progress bar only counts real pages.
func buildStories(r *stats.Report) []story {
	ss := []story{
		{id: "intro", render: introStory},
		{id: "commits", render: commitsStory},
	}
	add := func(ok bool, id string, render func(canvas) string) {
		if ok {
			ss = append(ss, story{id: id, render: render})
		}
	}
	add(r.LongestStreak.Days > 0, "streak", streakStory)
	add(hasRhythm(r), "rhythm", rhythmStory)
	add(true, "persona", personaStory)
	add(len(r.Languages) > 0, "languages", languagesStory)
	add(activeProjects(r) > 0, "projects", projectsStory)
	add(hasLines(r), "lines", linesStory)
	add(hasWords(r), "words", wordsStory)
	add(hasPrevYear(r), "vs-last-year", vsLastStory)
	add(true, "summary", summaryStory)
	return ss
}

// 1 · Intro: the year, and what was scanned, so the numbers that follow can
// be trusted ("all my repos, clones counted once").
func introStory(c canvas) string {
	t, r := c.txt.Intro, c.r
	year := fg(c.th.Number).Bold(true).Render(bigNumber(fmt.Sprintf(t.Title, r.Year)))
	sub := fg(c.th.Text).Bold(true).Render(t.Subtitle)

	// Scan.Projects is every project found, active or not; a hand-made or
	// older report may say less than the active ones, which can't be.
	active := activeProjects(r)
	found := max(r.Scan.Projects, active)
	var lines []string
	if p := phase(c.t, 0.25, 0.55); p > 0 {
		lines = append(lines, fmt.Sprintf(t.Scanned, c.hl(c.num(count(r.Scan.Repos, p))), clean(c.opt.Root)))
		if merged := r.Scan.Repos - found; merged > 0 {
			lines = append(lines, fmt.Sprintf(t.Clones, c.hl(c.num(count(merged, p)))))
		}
	}
	if p := phase(c.t, 0.5, 0.8); p > 0 {
		lines = append(lines, fmt.Sprintf(t.Active, c.hl(c.num(count(active, p))), c.hl(c.num(found))))
	}
	var who string
	// Emails help you trust the numbers, but --autoplay is for recordings
	// that get shared: leave them out there.
	if c.t >= 0.8 && len(r.Identity) > 0 && !c.opt.Autoplay {
		who = fg(c.th.Muted).Render(fmt.Sprintf(t.Identity, clean(strings.Join(r.Identity, ", "))))
	}
	// With only one or two repos found, the likely mistake is the folder:
	// say how to point at a bigger one. Last block, so it is the first to
	// go when the terminal is short.
	var few string
	if c.t >= 0.8 && r.Scan.Repos >= 1 && r.Scan.Repos <= 2 {
		root := clean(c.opt.Root)
		if r.Scan.Repos == 1 {
			few = fmt.Sprintf(t.FewOne, root)
		} else {
			few = fmt.Sprintf(t.FewRepos, c.num(r.Scan.Repos), root)
		}
		few = fg(c.th.Muted).Render(few)
	}
	return stack(c.h,
		center(c.w, year),
		center(c.w, sub),
		center(c.w, strings.Join(lines, "\n")),
		center(c.w, who),
		centerIf(c.w, few),
	)
}

// centerIf is center, but an empty s stays empty so stack leaves it out.
func centerIf(w int, s string) string {
	if s == "" {
		return ""
	}
	return center(w, s)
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

// heatGlyphs draw calendar levels; the shape alone tells the level, so the
// calendar still reads without colour (NO_COLOR, colour-blind users).
var heatGlyphs = [5]string{"·", "░", "▒", "▓", "█"}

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

// heatLegend spells out how many commits each shade means, using the ranges
// from internal/heat (the same ones the SVG card prints), e.g.
// "· none   ░ 1–2   ▒ 3   ▓ 4–6   █ 7–11   commits a day".
func (c canvas) heatLegend(ranges []heat.Range, unit string) string {
	muted := fg(c.th.Muted)
	parts := []string{c.heatCell(0, 1) + " " + muted.Render(c.txt.Commits.LegendNone)}
	for i, rg := range ranges {
		lv := heat.RangeLevel(i, ranges)
		label := c.num(rg.Lo)
		if rg.Hi != rg.Lo {
			label += "–" + c.num(rg.Hi)
		}
		parts = append(parts, c.heatCell(lv, 1)+" "+label)
	}
	return strings.Join(parts, "   ") + "   " + muted.Render(unit)
}

// ---------------------------------------------------------------------------
// Shared pieces of stories 3–11

// maxBlockW keeps bars and notes readable on very wide terminals.
const maxBlockW = 80

func (c canvas) blockW() int { return min(c.w, maxBlockW) }

// heading is a bold line that says what the block below is.
func (c canvas) heading(s string) string { return fg(c.th.Text).Bold(true).Render(s) }

// note is a muted, wrapped line that explains how to read what is above it.
func (c canvas) note(s string) string {
	if s == "" {
		return ""
	}
	return center(c.w, center(min(c.w, 76), fg(c.th.Muted).Render(s)))
}

// day writes an ISO date as "Mar 4"; "" when it is not a date.
func (c canvas) day(iso string) string {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s %d", c.lang.MonthsShort[t.Month()-1], t.Day())
}

// weekdayName is the long name of an ISO date's weekday; "" when not a date.
func (c canvas) weekdayName(iso string) string {
	t, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return ""
	}
	return c.lang.WeekdaysLong[(int(t.Weekday())+6)%7]
}

// pct rounds a 0–1 share to a whole percent.
func pct(share float64) int {
	return int(math.Round(100 * min(max(finite(share), 0), 1)))
}

// signedPct writes a change like "+42%", "-3.5%" or "0%": one decimal below
// 10 %, none above.
func signedPct(p float64) string {
	p = finite(p)
	a := math.Abs(p)
	var s string
	if a < 10 {
		s = fmtFloat1(a)
	} else {
		s = fmt.Sprintf("%.0f", a)
	}
	switch {
	case s == "0":
		return "0%"
	case p < 0:
		return "-" + s + "%"
	default:
		return "+" + s + "%"
	}
}

// barRow is one line of a bar chart.
type barRow struct {
	label string      // plain text (cut with "…" when too long)
	frac  float64     // 0–1: how much of the full bar to fill
	value string      // shown after the bar, may carry styles
	color color.Color // nil = the theme accent
}

// bar draws frac of width cells, in eighths of a cell so it grows smoothly as
// p goes 0 → 1. The empty part is a lighter glyph, so it reads without colour.
func (c canvas) bar(frac float64, width int, p float64, col color.Color) string {
	if col == nil {
		col = c.th.Accent
	}
	frac = min(max(finite(frac), 0), 1)
	eighths := int(math.Round(frac * p * float64(width) * 8))
	if frac > 0 && p >= 1 && eighths == 0 {
		eighths = 1 // a tiny share still shows
	}
	full, part := eighths/8, eighths%8
	fill := strings.Repeat("█", full)
	used := full
	if part > 0 {
		fill += string([]rune("▏▎▍▌▋▊▉")[part-1])
		used++
	}
	return fg(col).Render(fill) + fg(c.th.Muted).Render(strings.Repeat("░", max(0, width-used)))
}

// barRows draws "label  ████░░░░  value" lines, each growing in turn. The
// result is width columns at most.
func (c canvas) barRows(rows []barRow, width int, p float64) string {
	labelW, valueW := 0, 0
	for _, r := range rows {
		labelW = max(labelW, lipgloss.Width(r.label))
		valueW = max(valueW, lipgloss.Width(r.value))
	}
	labelW = min(labelW, max(8, width/3))
	barW := width - labelW - 2
	if valueW > 0 {
		barW -= valueW + 2
	}
	lines := make([]string, len(rows))
	for i, r := range rows {
		line := padRight(ansi.Truncate(r.label, labelW, "…"), labelW)
		if barW >= 4 {
			from := 0.5 * float64(i) / float64(len(rows))
			line += "  " + c.bar(r.frac, barW, phase(p, from, from+0.5), r.color)
		}
		if valueW > 0 {
			line += "  " + padLeft(r.value, valueW)
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n")
}

// ---------------------------------------------------------------------------
// 3 · Longest streak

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

// ---------------------------------------------------------------------------
// 4 · Rhythm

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

// ---------------------------------------------------------------------------
// 5 · Persona

func personaID(c canvas) string {
	if _, ok := c.lang.Personas[c.r.Persona.ID]; ok {
		return c.r.Persona.ID
	}
	return stats.PersonaSteadyShipper
}

// personaWhy is the sentence with the number that earned the persona. It
// uses the same strings as the SVG card (i18n.EN.PersonaWhy).
func personaWhy(c canvas) string {
	p, l := c.r.Persona, c.lang
	val := finite(p.Value)
	switch p.Metric {
	case stats.MetricNightShare, stats.MetricMorningShare, stats.MetricWeekendShare:
		return fmt.Sprintf(l.PersonaWhy[p.Metric], pct(val))
	case stats.MetricStreakDays:
		days := int(math.Round(max(0, val)))
		if days == 1 {
			return l.Card.PersonaWhyStreakOne
		}
		return fmt.Sprintf(l.PersonaWhy[stats.MetricStreakDays], fmtInt(days, c.txt.Thousands))
	case stats.MetricDeleteRatio:
		// No line added: the ratio (deleted / max(added, 1)) means nothing,
		// as in linesStory.
		if c.r.Totals.LinesAdded <= 0 {
			return fmt.Sprintf(l.Card.PersonaWhyDeleteOnly, fmtInt(max(0, c.r.Totals.LinesDeleted), c.txt.Thousands))
		}
		return fmt.Sprintf(l.PersonaWhy[stats.MetricDeleteRatio], int(math.Round(max(0, val)*100)))
	case stats.MetricCommits:
		return commitsWhy(c, int(math.Round(max(0, val))))
	default:
		return commitsWhy(c, max(0, c.r.Totals.Commits))
	}
}

func commitsWhy(c canvas, n int) string {
	switch n {
	case 0:
		return c.lang.Card.PersonaWhyCommitZero
	case 1:
		return c.lang.Card.PersonaWhyCommitOne
	}
	return fmt.Sprintf(c.lang.PersonaWhy[stats.MetricCommits], fmtInt(n, c.txt.Thousands))
}

func personaStory(c canvas) string {
	t, id := c.txt.Persona, personaID(c)
	name := []rune(strings.ToUpper(c.lang.Personas[id]))

	lead := fg(c.th.Muted).Render(t.Lead)
	if phase(c.t, 0, 0.15) == 0 {
		lead = ""
	}
	// The name is typed out letter by letter inside a fixed frame.
	shown := name[:int(phase(c.t, 0.15, 0.5)*float64(len(name))+0.999)]
	frameW := len(name) + 8
	rule := fg(c.th.Accent).Render(strings.Repeat("━", frameW))
	title := fg(c.th.Number).Bold(true).Render(string(shown))
	reveal := rule + "\n" + center(frameW, title) + "\n" + rule
	if len(shown) == 0 {
		reveal = ""
	}

	var tag, earned, how string
	if phase(c.t, 0.5, 0.7) > 0 {
		tag = fg(c.th.Text).Italic(true).Render(c.lang.PersonaTaglines[id])
	}
	if phase(c.t, 0.7, 0.9) > 0 {
		earned = fg(c.th.Muted).Render(t.Earned) + "\n" + c.hl(personaWhy(c))
	}
	if c.t >= 0.9 {
		how = t.How
		if id == stats.PersonaSteadyShipper {
			how = t.HowDefault
		}
	}
	return stack(c.h,
		center(c.w, lead),
		centerBlock(c.w, reveal),
		center(c.w, tag),
		center(c.w, earned),
		c.note(how),
	)
}

// ---------------------------------------------------------------------------
// 6 · Languages

func languagesStory(c canvas) string {
	t, r := c.txt.Languages, c.r
	shown := r.Languages[:min(len(r.Languages), max(3, c.h-7))]
	cells := make([][]string, len(shown))
	for i, l := range shown {
		lines := fmt.Sprintf(t.Lines, c.num(l.Lines))
		if l.Lines == 1 {
			lines = t.LinesOne
		}
		cells[i] = []string{fg(c.th.Number).Bold(true).Render(fmtFloat1(l.Percent) + "%"), fg(c.th.Muted).Render(lines)}
	}
	values := columns(cells)
	rows := make([]barRow, len(shown))
	for i, l := range shown {
		rows[i] = barRow{label: clean(l.Name), frac: l.Percent / 100, value: values[i]}
	}
	return stack(c.h,
		center(c.w, c.heading(t.Title)),
		centerBlock(c.w, c.barRows(rows, c.blockW(), phase(c.t, 0.05, 0.9))),
		c.note(t.Why),
	)
}

// ---------------------------------------------------------------------------
// 7 · Top projects

func projectsStory(c canvas) string {
	t, r := c.txt.Projects, c.r
	var active []stats.Project
	for _, p := range r.Projects {
		if p.Commits > 0 {
			active = append(active, p)
		}
	}
	shown := active[:min(len(active), min(5, max(3, c.h-8)))]
	cells := make([][]string, len(shown))
	for i, p := range shown {
		commits := fmt.Sprintf(t.Commits, c.num(p.Commits))
		if p.Commits == 1 {
			commits = t.CommitsOne
		}
		cells[i] = []string{fg(c.th.Number).Bold(true).Render(fmtFloat1(p.Percent) + "%"), fg(c.th.Muted).Render(commits)}
		if p.Clones > 1 {
			cells[i] = append(cells[i], fg(c.th.Muted).Render(fmt.Sprintf(t.Clones, c.num(p.Clones))))
		}
	}
	values := columns(cells)
	rows := make([]barRow, len(shown))
	for i, p := range shown {
		rows[i] = barRow{label: clean(p.Name), frac: p.Percent / 100, value: values[i]}
	}
	var more string
	if n := len(active) - len(shown); n > 0 {
		more = fg(c.th.Muted).Render(fmt.Sprintf(t.More, c.num(n)))
	}
	return stack(c.h,
		center(c.w, c.heading(t.Title)),
		centerBlock(c.w, c.barRows(rows, c.blockW(), phase(c.t, 0.05, 0.9))),
		center(c.w, more),
		c.note(t.Why),
	)
}

// ---------------------------------------------------------------------------
// 8 · Busiest day, lines and biggest commit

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

// ---------------------------------------------------------------------------
// 9 · Commit words and kinds

func hasWords(r *stats.Report) bool {
	if len(r.Words.Top) > 0 {
		return true
	}
	for _, n := range r.Words.Kinds {
		if n > 0 {
			return true
		}
	}
	return false
}

func wordsStory(c canvas) string {
	t, r := c.txt.Words, c.r
	side := c.w >= 72 // two columns when there is room, one above the other if not
	colW := c.blockW()
	maxRows := 8
	if side {
		colW = (c.blockW() - 4) / 2
	} else {
		maxRows = 4
	}
	p := phase(c.t, 0.1, 0.9)

	var top string
	if len(r.Words.Top) > 0 && c.t >= 0.3 {
		w := r.Words.Top[0]
		top = fmt.Sprintf(t.TopWord, c.hl(clean(w.Word)), c.hl(c.num(w.Count)))
		if w.Count == 1 {
			top = fmt.Sprintf(t.TopWordOne, c.hl(clean(w.Word)))
		}
	}

	var wordRows []barRow
	for i, w := range r.Words.Top {
		if i >= min(maxRows, 5) {
			break
		}
		times := fmt.Sprintf(t.Times, c.num(w.Count))
		if w.Count == 1 {
			times = t.TimesOne
		}
		wordRows = append(wordRows, barRow{
			label: clean(w.Word),
			frac:  float64(w.Count) / float64(max(r.Words.Top[0].Count, 1)),
			value: times,
		})
	}

	// Kinds: only the ones that happened, in the order stats.Kinds gives.
	total := 0
	for _, n := range r.Words.Kinds {
		total += max(n, 0)
	}
	var kinds []string
	for _, k := range stats.Kinds {
		if r.Words.Kinds[k] > 0 {
			kinds = append(kinds, k)
		}
	}
	if len(kinds) > maxRows { // keep the biggest, still in the usual order
		keep := slices.Clone(kinds)
		sort.SliceStable(keep, func(i, j int) bool { return r.Words.Kinds[keep[i]] > r.Words.Kinds[keep[j]] })
		keep = keep[:maxRows]
		kinds = slices.DeleteFunc(kinds, func(k string) bool { return !slices.Contains(keep, k) })
	}
	var kindRows []barRow
	for _, k := range kinds {
		share := float64(r.Words.Kinds[k]) / float64(max(total, 1))
		name := t.Kinds[k]
		if name == "" {
			name = k
		}
		kindRows = append(kindRows, barRow{label: name, frac: share, value: fmt.Sprintf("%d%%", pct(share))})
	}

	column := func(head, why string, rows []barRow) string {
		if len(rows) == 0 {
			return ""
		}
		why = lipgloss.NewStyle().Width(colW).Render(fg(c.th.Muted).Render(why))
		return c.heading(head) + "\n" + why + "\n" + c.barRows(rows, colW, p)
	}
	left := column(t.WordsHead, t.WordsWhy, wordRows)
	right := column(t.KindsHead, t.KindsWhy, kindRows)

	var body string
	switch {
	case side && left != "" && right != "":
		gap := strings.Repeat(" ", 4)
		body = centerBlock(c.w, lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Width(colW).Render(left), gap, lipgloss.NewStyle().Width(colW).Render(right)))
	default:
		return stack(c.h, center(c.w, top), centerBlock(c.w, left), centerBlock(c.w, right))
	}
	return stack(c.h, center(c.w, top), body)
}

// ---------------------------------------------------------------------------
// 10 · Against last year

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

// ---------------------------------------------------------------------------
// 11 · Summary and "save your card"

func summaryStory(c canvas) string {
	t, r := c.txt.Summary, c.r
	type kv struct{ k, v string }
	var rows []kv
	add := func(k, v string) { rows = append(rows, kv{k, v}) }

	add(t.Commits, c.num(r.Totals.Commits))
	add(t.ActiveDays, c.num(r.Totals.ActiveDays))
	if n := activeProjects(r); n > 0 {
		add(t.Projects, c.num(n))
	}
	if d := r.LongestStreak.Days; d > 0 {
		days := fmt.Sprintf(t.Days, c.num(d))
		if d == 1 {
			days = t.DaysOne
		}
		add(t.Streak, days)
	}
	add(t.Persona, c.lang.Personas[personaID(c)])
	if len(r.Languages) > 0 {
		add(t.TopLang, clean(r.Languages[0].Name)+" ("+fmtFloat1(r.Languages[0].Percent)+"%)")
	}
	if a, d := r.Totals.LinesAdded, r.Totals.LinesDeleted; a+d > 0 {
		add(t.Lines, "+"+c.num(a)+" / -"+c.num(d))
	}
	if hasPrevYear(r) {
		add(fmt.Sprintf(t.VsLast, r.PreviousYear.Year), signedPct(*r.PreviousYear.CommitsChangePct))
	}

	keyW := 0
	for _, row := range rows {
		keyW = max(keyW, lipgloss.Width(row.k))
	}
	shown := min(len(rows), int(phase(c.t, 0, 0.8)*float64(len(rows))+0.999))
	lines := make([]string, shown)
	for i, row := range rows[:shown] {
		lines[i] = fg(c.th.Muted).Render(padRight(row.k, keyW)) + "   " + c.hl(row.v)
	}

	var hint, status string
	if c.t >= 0.8 {
		hint = fmt.Sprintf(t.SaveHint, c.hl(t.SaveKey), c.hl(cardFile(r.Year))) + "\n" +
			fg(c.th.Muted).Render(t.Privacy)
	}
	switch {
	case c.saveErr != nil:
		status = fg(c.th.Bad).Bold(true).Render(fmt.Sprintf(t.SaveFailed, clean(c.saveErr.Error())))
	case c.saved != "":
		status = fg(c.th.Good).Bold(true).Render(fmt.Sprintf(t.Saved, clean(c.saved)))
	}
	return stack(c.h,
		center(c.w, c.heading(fmt.Sprintf(t.Title, r.Year))),
		centerBlock(c.w, strings.Join(lines, "\n")),
		center(c.w, hint),
		center(c.w, status),
	)
}

// cardFile is the name the saved card gets, like `gitstories card` does.
func cardFile(year int) string { return fmt.Sprintf("gitstories-%d.svg", year) }
