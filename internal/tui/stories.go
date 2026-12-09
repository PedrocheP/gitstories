package tui

import (
	"fmt"
	"image/color"
	"math"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/fx"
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

	// Effects (internal/fx). effects is false with reduced or no motion, in
	// terminals under 80×24 or with fewer than 256 colours: then a story
	// must draw its plain look, exactly as without effects.
	effects bool
	prof    fx.Profile // the terminal's colours (for prof.Gradient, prof.Shimmer)
	clock   float64    // ambient seconds; keeps running after t reaches 1
	seed    uint64     // fixed per story: the same pattern every time
	// pal is the theme's palette while scenes are on (see Scene), else nil.
	pal *fx.Palette
}

// hl highlights a number inside a sentence.
func (c canvas) hl(s string) string { return fg(c.th.Accent).Bold(true).Render(s) }

func (c canvas) num(n int) string { return fmtInt(n, c.txt.Thousands) }

// story is one full-screen page. Each one is declared in its own file
// (introPage in intro.go…), so a story can change without touching others.
type story struct {
	id     string
	render func(c canvas) string // the content: text with styles, at most c.w×c.h

	// background, if set, draws a living background into l (the whole
	// screen) when c.effects is on. It goes under the content through
	// fx.Compose, which keeps the attention rule (see internal/fx).
	background func(c canvas, l *fx.Layer)
	// live says the story keeps moving with c.clock after it settles (a
	// background, a shimmer), so frames keep coming at ambientFPS.
	live bool
	// scene, if set, is the story's bold background (see Scene). With a
	// theme palette it replaces background; it always counts as live.
	scene *Scene
}

// buildStories returns the stories for a report, in docs/SCOPE.md order.
// A story with nothing to say for this report (no languages, no previous
// year…) is left out, so the progress bar only counts real pages.
func buildStories(r *stats.Report) []story {
	ss := []story{introPage, commitsPage}
	add := func(ok bool, s story) {
		if ok {
			ss = append(ss, s)
		}
	}
	add(r.LongestStreak.Days > 0, streakPage)
	add(hasRhythm(r), rhythmPage)
	add(true, personaPage)
	add(len(r.Languages) > 0, languagesPage)
	add(activeProjects(r) > 0, projectsPage)
	add(hasLines(r), linesPage)
	add(hasWords(r), wordsPage)
	add(hasPrevYear(r), vsLastPage)
	add(true, summaryPage)
	return ss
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
