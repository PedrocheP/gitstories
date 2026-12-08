// Package card renders a shareable, GitHub-safe SVG summary card from a stats.Report.
package card

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/PedrocheP/gitstories/internal/heat"
	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Options configures card rendering.
type Options struct {
	// ShowRepos includes up to the top 3 project names on the card.
	// When false, no project names, commit subjects, hashes or emails are rendered.
	ShowRepos bool
}

const (
	cardWidth          = 840
	cardHeightCompact  = 440
	cardHeightWithRepo = 516
	fontStack          = `-apple-system, "Segoe UI", Helvetica, Arial, sans-serif`
)

type themePalette struct {
	lightAccent   string
	lightAccentBg string
	darkAccent    string
	darkAccentBg  string
}

func personaPalette(id string) themePalette {
	switch id {
	case stats.PersonaNightOwl:
		return themePalette{"#6639ba", "#f5f0ff", "#a371f7", "#1e1633"}
	case stats.PersonaEarlyBird:
		return themePalette{"#bc4c00", "#fff5eb", "#f0883e", "#2b1c10"}
	case stats.PersonaWeekendWarrior:
		return themePalette{"#0969da", "#eef6ff", "#58a6ff", "#122136"}
	case stats.PersonaStreakMachine:
		return themePalette{"#9a6700", "#fff8e1", "#d29922", "#28200d"}
	case stats.PersonaCodeSurgeon:
		return themePalette{"#cf222e", "#fff0f1", "#f85149", "#2d1418"}
	default:
		return themePalette{"#1a7f37", "#eafaf0", "#3fb950", "#112819"}
	}
}

func canonicalPersonaID(id string) string {
	switch id {
	case stats.PersonaNightOwl,
		stats.PersonaEarlyBird,
		stats.PersonaWeekendWarrior,
		stats.PersonaStreakMachine,
		stats.PersonaCodeSurgeon,
		stats.PersonaSteadyShipper:
		return id
	default:
		return stats.PersonaSteadyShipper
	}
}

// Render writes a deterministic, self-contained SVG card for r into w.
func Render(w io.Writer, r stats.Report, opt Options) error {
	txt := i18n.CardEN
	height := cardHeightCompact
	if opt.ShowRepos {
		height = cardHeightWithRepo
	}

	personaID := canonicalPersonaID(r.Persona.ID)
	pal := personaPalette(personaID)

	var b bytes.Buffer
	b.Grow(16 * 1024)

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="%s">`+"\n",
		cardWidth, height, cardWidth, height, esc(fmt.Sprintf(txt.Title, r.Year)))

	writeStyle(&b, pal)

	// Outer rounded card surface.
	fmt.Fprintf(&b, `  <rect class="card-bg" x="0.5" y="0.5" width="%d" height="%d" rx="12"/>`+"\n",
		cardWidth-1, height-1)

	writeHeader(&b, r, txt)
	writePersonaBanner(&b, r, personaID, txt)
	writeKPIRow(&b, r, txt)
	writeCalendar(&b, r, txt)
	writeLanguages(&b, r, txt)
	writeMonths(&b, r, txt)
	if opt.ShowRepos {
		writeProjects(&b, r, txt)
	}
	writeFooter(&b, r, height, txt)

	b.WriteString("</svg>\n")

	_, err := w.Write(b.Bytes())
	return err
}

func writeStyle(b *bytes.Buffer, pal themePalette) {
	b.WriteString("  <style>\n")
	fmt.Fprintf(b, `    :root {
      --bg: #ffffff;
      --border: #d0d7de;
      --panel: #f6f8fa;
      --panel-border: #e5e9ee;
      --fg: #1f2328;
      --muted: #59636e;
      --subtle: #818b98;
      --pos: #1a7f37;
      --neg: #cf222e;
      --track: #eaeef2;
      --cal-0: #ebedf0;
      --cal-0-stroke: #dfe3e8;
      --cal-1: #9be9a8;
      --cal-2: #40c463;
      --cal-3: #30a14e;
      --cal-4: #216e39;
      --accent: %s;
      --accent-bg: %s;
    }
    @media (prefers-color-scheme: dark) {
      :root {
        --bg: #0d1117;
        --border: #30363d;
        --panel: #161b22;
        --panel-border: #262c36;
        --fg: #e6edf3;
        --muted: #8b949e;
        --subtle: #6e7681;
        --pos: #3fb950;
        --neg: #f85149;
        --track: #21262d;
        --cal-0: #161b22;
        --cal-0-stroke: #21262d;
        --cal-1: #0e4429;
        --cal-2: #006d32;
        --cal-3: #26a641;
        --cal-4: #39d353;
        --accent: %s;
        --accent-bg: %s;
      }
    }
`, pal.lightAccent, pal.lightAccentBg, pal.darkAccent, pal.darkAccentBg)

	fmt.Fprintf(b, `    text { font-family: %s; fill: var(--fg); }
    .card-bg { fill: var(--bg); stroke: var(--border); stroke-width: 1; }
    .panel { fill: var(--panel); stroke: var(--panel-border); stroke-width: 1; }
    .hero-bg { fill: var(--accent-bg); stroke: var(--panel-border); stroke-width: 1; }
    .hero-pill { fill: var(--accent); }
    .title { font-size: 20px; font-weight: 700; letter-spacing: -0.3px; }
    .scan { font-size: 12px; fill: var(--muted); }
    .hero-name { font-size: 18px; font-weight: 700; fill: var(--accent); }
    .hero-why { font-size: 13px; font-weight: 500; fill: var(--fg); }
    .hero-tag { font-size: 12px; fill: var(--muted); }
    .kpi-label { font-size: 10px; font-weight: 600; letter-spacing: 0.7px; fill: var(--muted); }
    .kpi-val { font-size: 21px; font-weight: 700; fill: var(--fg); }
    .kpi-val-sm { font-size: 17px; font-weight: 700; fill: var(--fg); }
    .kpi-sub { font-size: 11px; fill: var(--muted); }
    .pos { fill: var(--pos); }
    .neg { fill: var(--neg); }
    .sec-title { font-size: 10px; font-weight: 600; letter-spacing: 0.7px; fill: var(--muted); }
    .cal-lbl { font-size: 10px; fill: var(--muted); }
    .cal-0 { fill: var(--cal-0); stroke: var(--cal-0-stroke); stroke-width: 0.6; }
    .cal-1 { fill: var(--cal-1); }
    .cal-2 { fill: var(--cal-2); }
    .cal-3 { fill: var(--cal-3); }
    .cal-4 { fill: var(--cal-4); }
    .track { fill: var(--track); }
    .legend-txt { font-size: 11px; fill: var(--fg); }
    .legend-pct { font-size: 11px; fill: var(--muted); }
    .bar-active { fill: var(--cal-2); }
    .bar-peak { fill: var(--accent); }
    .bar-zero { fill: var(--track); }
    .proj-name { font-size: 12px; font-weight: 600; fill: var(--fg); }
    .proj-stat { font-size: 11px; fill: var(--muted); }
    .proj-bar { fill: var(--accent); }
    .divider { stroke: var(--panel-border); stroke-width: 1; }
    .footer { font-size: 11px; fill: var(--subtle); }
  </style>
`, fontStack)
}

func writeHeader(b *bytes.Buffer, r stats.Report, txt i18n.Card) {
	title := fmt.Sprintf(txt.Title, r.Year)
	scan := formatScanSummary(r.Scan, txt)
	fmt.Fprintf(b, `  <text class="title" x="28" y="38">%s</text>`+"\n", esc(title))
	fmt.Fprintf(b, `  <text class="scan" x="812" y="37" text-anchor="end">%s</text>`+"\n", esc(scan))
}

func formatScanSummary(s stats.Scan, txt i18n.Card) string {
	if s.Repos <= 0 && s.Projects <= 0 {
		return txt.NoRepos
	}
	proj := txt.ProjectOne
	if s.Projects != 1 {
		proj = fmt.Sprintf(txt.ProjectMany, formatInt(max(0, s.Projects)))
	}
	repo := txt.RepoOne
	if s.Repos != 1 {
		repo = fmt.Sprintf(txt.RepoMany, formatInt(max(0, s.Repos)))
	}
	return fmt.Sprintf(txt.ScanSummary, proj, repo)
}

func writePersonaBanner(b *bytes.Buffer, r stats.Report, personaID string, txt i18n.Card) {
	b.WriteString(`  <rect class="hero-bg" x="28" y="52" width="784" height="58" rx="10"/>` + "\n")
	b.WriteString(`  <rect class="hero-pill" x="34" y="62" width="4" height="38" rx="2"/>` + "\n")
	b.WriteString("  " + personaIconSVG(personaID, 48, 67) + "\n")

	name := txt.PersonaNames[personaID]
	if name == "" {
		name = txt.PersonaNames[stats.PersonaSteadyShipper]
	}
	why := formatPersonaWhy(r, txt)
	tag := txt.PersonaTaglines[personaID]

	fmt.Fprintf(b, `  <text class="hero-name" x="88" y="77">%s</text>`+"\n", esc(name))
	fmt.Fprintf(b, `  <text class="hero-why" x="88" y="97">%s</text>`+"\n", esc(why))
	if tag != "" {
		fmt.Fprintf(b, `  <text class="hero-tag" x="796" y="85" text-anchor="end">%s</text>`+"\n", esc(tag))
	}
}

func formatPersonaWhy(r stats.Report, txt i18n.Card) string {
	val := safeFloat(r.Persona.Value)
	switch r.Persona.Metric {
	case stats.MetricNightShare, stats.MetricMorningShare, stats.MetricWeekendShare:
		pct := int(math.Round(clampFloat(val, 0, 1) * 100))
		return fmt.Sprintf(txt.PersonaWhy[r.Persona.Metric], pct)
	case stats.MetricStreakDays:
		days := int(math.Round(max(0, val)))
		if days == 1 {
			return txt.PersonaWhyStreakOne
		}
		return fmt.Sprintf(txt.PersonaWhy[stats.MetricStreakDays], formatInt(days))
	case stats.MetricDeleteRatio:
		// No line added: the ratio (deleted / max(added, 1)) means nothing.
		if r.Totals.LinesAdded <= 0 {
			return fmt.Sprintf(txt.PersonaWhyDeleteOnly, formatInt(max(0, r.Totals.LinesDeleted)))
		}
		per100 := int(math.Round(max(0, val) * 100))
		return fmt.Sprintf(txt.PersonaWhy[stats.MetricDeleteRatio], per100)
	case stats.MetricCommits:
		commits := int(math.Round(max(0, val)))
		return formatCommitsWhy(commits, txt)
	default:
		return formatCommitsWhy(max(0, r.Totals.Commits), txt)
	}
}

func formatCommitsWhy(n int, txt i18n.Card) string {
	switch n {
	case 0:
		return txt.PersonaWhyCommitZero
	case 1:
		return txt.PersonaWhyCommitOne
	default:
		return fmt.Sprintf(txt.PersonaWhy[stats.MetricCommits], formatInt(n))
	}
}

func writeKPIRow(b *bytes.Buffer, r stats.Report, txt i18n.Card) {
	xs := [4]int{28, 227, 426, 625}
	const w, y, h = 187, 120, 64

	for _, x := range xs {
		fmt.Fprintf(b, `  <rect class="panel" x="%d" y="%d" width="%d" height="%d" rx="8"/>`+"\n", x, y, w, h)
	}

	// 1. Commits + YoY delta
	fmt.Fprintf(b, `  <text class="kpi-label" x="%d" y="136">%s</text>`+"\n", xs[0]+14, esc(txt.CommitsLabel))
	fmt.Fprintf(b, `  <text class="kpi-val" x="%d" y="160">%s</text>`+"\n", xs[0]+14, esc(formatInt(max(0, r.Totals.Commits))))
	if r.PreviousYear.CommitsChangePct == nil {
		fmt.Fprintf(b, `  <text class="kpi-sub" x="%d" y="176">%s</text>`+"\n", xs[0]+14, esc(txt.FirstYear))
	} else {
		pct := safeFloat(*r.PreviousYear.CommitsChangePct)
		cls := "kpi-sub"
		if pct > 0 {
			cls = "kpi-sub pos"
		} else if pct < 0 {
			cls = "kpi-sub neg"
		}
		deltaStr := fmt.Sprintf(txt.VsPrev, formatDeltaPct(pct), r.PreviousYear.Year)
		fmt.Fprintf(b, `  <text class="%s" x="%d" y="176">%s</text>`+"\n", cls, xs[0]+14, esc(deltaStr))
	}

	// 2. Active days + % of year
	totalDays := daysInYear(r.Year)
	active := max(0, r.Totals.ActiveDays)
	pctYear := 0
	if totalDays > 0 && active > 0 {
		pctYear = int(math.Round(100 * float64(active) / float64(totalDays)))
		if pctYear > 100 {
			pctYear = 100
		}
	}
	fmt.Fprintf(b, `  <text class="kpi-label" x="%d" y="136">%s</text>`+"\n", xs[1]+14, esc(txt.ActiveDaysLabel))
	fmt.Fprintf(b, `  <text class="kpi-val" x="%d" y="160">%s</text>`+"\n", xs[1]+14, esc(formatInt(active)))
	fmt.Fprintf(b, `  <text class="kpi-sub" x="%d" y="176">%s</text>`+"\n", xs[1]+14, esc(fmt.Sprintf(txt.PctOfYear, pctYear, r.Year)))

	// 3. Longest streak + date range
	streakDays := max(0, r.LongestStreak.Days)
	streakVal := fmt.Sprintf(txt.StreakDays, formatInt(streakDays))
	if streakDays == 1 {
		streakVal = txt.StreakDayOne
	}
	streakRange := txt.Dash
	if streakDays > 0 {
		s := formatDateShort(r.LongestStreak.Start, txt.MonthShort)
		e := formatDateShort(r.LongestStreak.End, txt.MonthShort)
		switch {
		case s != "" && e != "" && s != e:
			streakRange = s + " – " + e
		case s != "":
			streakRange = s
		case e != "":
			streakRange = e
		}
	}
	fmt.Fprintf(b, `  <text class="kpi-label" x="%d" y="136">%s</text>`+"\n", xs[2]+14, esc(txt.StreakLabel))
	fmt.Fprintf(b, `  <text class="kpi-val" x="%d" y="160">%s</text>`+"\n", xs[2]+14, esc(streakVal))
	fmt.Fprintf(b, `  <text class="kpi-sub" x="%d" y="176">%s</text>`+"\n", xs[2]+14, esc(streakRange))

	// 4. Lines +/- + files touched
	added := max(0, r.Totals.LinesAdded)
	deleted := max(0, r.Totals.LinesDeleted)
	files := max(0, r.Totals.FilesTouched)
	filesSub := txt.FilesTouchedOne
	if files != 1 {
		filesSub = fmt.Sprintf(txt.FilesTouchedMany, formatInt(files))
	}
	fmt.Fprintf(b, `  <text class="kpi-label" x="%d" y="136">%s</text>`+"\n", xs[3]+14, esc(txt.LinesLabel))
	fmt.Fprintf(b, `  <text class="kpi-val-sm" x="%d" y="159"><tspan class="pos">+%s</tspan><tspan class="kpi-sub"> / </tspan><tspan class="neg">-%s</tspan></text>`+"\n",
		xs[3]+14, esc(formatCompact(added)), esc(formatCompact(deleted)))
	fmt.Fprintf(b, `  <text class="kpi-sub" x="%d" y="176">%s</text>`+"\n", xs[3]+14, esc(filesSub))
}

func writeCalendar(b *bytes.Buffer, r stats.Report, txt i18n.Card) {
	const (
		gridX = 58
		gridY = 226
		cell  = 11
		pitch = 14
	)

	fmt.Fprintf(b, `  <text class="sec-title" x="28" y="206">%s</text>`+"\n", esc(txt.ActivityLabel))

	days := daysInYear(r.Year)
	cal := r.Calendar
	if len(cal) > days {
		cal = cal[:days]
	}
	ranges := heat.Ranges(cal)
	writeCalendarLegend(b, ranges, txt)

	offset := jan1WeekdayMondayFirst(r.Year)

	// Month labels positioned at the week column of the 1st of each month.
	for m := 1; m <= 12; m++ {
		dayIdx := 0
		if r.Year >= 1 {
			dayIdx = time.Date(r.Year, time.Month(m), 1, 0, 0, 0, 0, time.UTC).YearDay() - 1
		} else {
			dayIdx = (m - 1) * 30
		}
		col := (offset + dayIdx) / 7
		mx := gridX + col*pitch
		fmt.Fprintf(b, `  <text class="cal-lbl" x="%d" y="220">%s</text>`+"\n", mx, esc(txt.MonthShort[m-1]))
	}

	// Weekday labels on Mon (0), Wed (2), Fri (4).
	for _, row := range [3]int{0, 2, 4} {
		wy := gridY + row*pitch + 9
		fmt.Fprintf(b, `  <text class="cal-lbl" x="28" y="%d">%s</text>`+"\n", wy, esc(txt.WeekdayShort[row]))
	}

	// Render day cells.
	b.WriteString("  <g>\n")
	for d := 0; d < days; d++ {
		count := 0
		if d < len(r.Calendar) && r.Calendar[d] > 0 {
			count = r.Calendar[d]
		}
		lvl := heat.Level(count, ranges)
		pos := offset + d
		col := pos / 7
		row := pos % 7
		cx := gridX + col*pitch
		cy := gridY + row*pitch
		fmt.Fprintf(b, `    <rect class="cal-%d" x="%d" y="%d" width="%d" height="%d" rx="2"/>`+"\n",
			lvl, cx, cy, cell, cell)
	}
	b.WriteString("  </g>\n")
}

// writeCalendarLegend says, right-aligned above the calendar, how many
// commits a day each shade means: "0 · 1–2 · 3 · 4–6 · 7–11 commits a day".
func writeCalendarLegend(b *bytes.Buffer, ranges []heat.Range, txt i18n.Card) {
	type item struct {
		level int
		label string
	}
	items := []item{{0, "0"}}
	for i, rg := range ranges {
		label := formatInt(rg.Lo)
		if rg.Hi != rg.Lo {
			label += "–" + formatInt(rg.Hi)
		}
		items = append(items, item{heat.RangeLevel(i, ranges), label})
	}
	// Lay out right to left from the card's inner edge. Width estimate for
	// 10px text: 6px per rune is generous for digits and dashes.
	x := 812 - textWidth(txt.CalendarUnit)
	fmt.Fprintf(b, `  <text class="cal-lbl" x="%d" y="206">%s</text>`+"\n", x, esc(txt.CalendarUnit))
	for i := len(items) - 1; i >= 0; i-- {
		it := items[i]
		x -= 8 + 13 + textWidth(it.label) // gap, swatch + space, label
		fmt.Fprintf(b, `  <rect class="cal-%d" x="%d" y="197" width="10" height="10" rx="2"/>`+"\n", it.level, x)
		fmt.Fprintf(b, `  <text class="cal-lbl" x="%d" y="206">%s</text>`+"\n", x+13, esc(it.label))
	}
}

// textWidth estimates the width in px of a 10px label.
func textWidth(s string) int { return 6 * len([]rune(s)) }

func writeLanguages(b *bytes.Buffer, r stats.Report, txt i18n.Card) {
	const (
		x0   = 28
		barY = 353
		barW = 440
		barH = 11
	)
	fmt.Fprintf(b, `  <text class="sec-title" x="%d" y="344">%s</text>`+"\n", x0, esc(txt.LanguagesLabel))

	type langSeg struct {
		name  string
		pct   float64
		lines int
		color string
	}
	var segs []langSeg
	var totalWeight float64
	useLines := false
	for _, l := range r.Languages {
		p := clampFloat(l.Percent, 0, 100)
		ln := max(0, l.Lines)
		if p > 0 || ln > 0 {
			segs = append(segs, langSeg{
				name:  l.Name,
				pct:   p,
				lines: ln,
				color: langColor(l.Name),
			})
			totalWeight += p
			if ln > 0 {
				useLines = true
			}
		}
	}

	if len(segs) == 0 {
		fmt.Fprintf(b, `  <rect class="track" x="%d" y="%d" width="%d" height="%d" rx="5.5"/>`+"\n", x0, barY, barW, barH)
		fmt.Fprintf(b, `  <text class="kpi-sub" x="%d" y="384">%s</text>`+"\n", x0, esc(txt.NoLanguages))
		return
	}

	if totalWeight == 0 && useLines {
		var sumLines int
		for _, s := range segs {
			sumLines += s.lines
		}
		if sumLines > 0 {
			for i := range segs {
				segs[i].pct = 100 * float64(segs[i].lines) / float64(sumLines)
			}
			totalWeight = 100
		}
	}
	if totalWeight <= 0 {
		fmt.Fprintf(b, `  <rect class="track" x="%d" y="%d" width="%d" height="%d" rx="5.5"/>`+"\n", x0, barY, barW, barH)
		fmt.Fprintf(b, `  <text class="kpi-sub" x="%d" y="384">%s</text>`+"\n", x0, esc(txt.NoLanguages))
		return
	}

	// Stacked horizontal bar inside a rounded clipPath.
	b.WriteString("  <defs>\n")
	fmt.Fprintf(b, `    <clipPath id="lang-clip"><rect x="%d" y="%d" width="%d" height="%d" rx="5.5"/></clipPath>`+"\n",
		x0, barY, barW, barH)
	b.WriteString("  </defs>\n")
	b.WriteString(`  <g clip-path="url(#lang-clip)">` + "\n")
	fmt.Fprintf(b, `    <rect class="track" x="%d" y="%d" width="%d" height="%d"/>`+"\n", x0, barY, barW, barH)

	curX := float64(x0)
	endX := float64(x0 + barW)
	for i, s := range segs {
		w := float64(barW) * s.pct / totalWeight
		if i == len(segs)-1 {
			w = endX - curX
		}
		if w < 0 {
			w = 0
		}
		fmt.Fprintf(b, `    <rect x="%.2f" y="%d" width="%.2f" height="%d" fill="%s"/>`+"\n",
			curX, barY, w, barH, s.color)
		curX += w
	}
	b.WriteString("  </g>\n")

	// Legend: up to 8 items in 2 rows x 4 columns.
	maxLegend := min(len(segs), 8)
	for i := 0; i < maxLegend; i++ {
		s := segs[i]
		col := i % 4
		row := i / 4
		lx := x0 + col*110
		ly := 383 + row*20
		name := truncateRunes(s.name, 10)
		pct := formatPct(s.pct)
		fmt.Fprintf(b, `  <circle cx="%d" cy="%d" r="4" fill="%s"/>`+"\n", lx+4, ly-4, s.color)
		fmt.Fprintf(b, `  <text class="legend-txt" x="%d" y="%d">%s <tspan class="legend-pct">%s</tspan></text>`+"\n",
			lx+12, ly, esc(name), esc(pct))
	}
}

func writeMonths(b *bytes.Buffer, r stats.Report, txt i18n.Card) {
	const (
		x0        = 488
		barStartX = 492
		barW      = 18
		barPitch  = 27
		baseY     = 396
		maxH      = 42
	)
	fmt.Fprintf(b, `  <text class="sec-title" x="%d" y="344">%s</text>`+"\n", x0, esc(txt.ByMonthLabel))

	maxMonth := 0
	peakIdx := -1
	for i, n := range r.Months {
		if n > maxMonth {
			maxMonth = n
			peakIdx = i
		}
	}
	if maxMonth > 0 && peakIdx >= 0 {
		peakLabel := fmt.Sprintf(txt.PeakMonth, txt.MonthShort[peakIdx], formatInt(maxMonth))
		fmt.Fprintf(b, `  <text class="kpi-sub" x="812" y="344" text-anchor="end">%s</text>`+"\n", esc(peakLabel))
	}

	for i, n := range r.Months {
		bx := barStartX + i*barPitch
		if n <= 0 || maxMonth <= 0 {
			fmt.Fprintf(b, `  <rect class="bar-zero" x="%d" y="%d" width="%d" height="2" rx="1"/>`+"\n",
				bx, baseY-2, barW)
		} else {
			h := int(math.Round(float64(maxH) * float64(n) / float64(maxMonth)))
			if h < 4 {
				h = 4
			}
			cls := "bar-active"
			if i == peakIdx {
				cls = "bar-peak"
			}
			fmt.Fprintf(b, `  <rect class="%s" x="%d" y="%d" width="%d" height="%d" rx="3"/>`+"\n",
				cls, bx, baseY-h, barW, h)
		}
		fmt.Fprintf(b, `  <text class="cal-lbl" x="%d" y="409" text-anchor="middle">%s</text>`+"\n",
			bx+barW/2, esc(txt.MonthInitials[i]))
	}
}

func writeProjects(b *bytes.Buffer, r stats.Report, txt i18n.Card) {
	b.WriteString(`  <line class="divider" x1="28" y1="422" x2="812" y2="422"/>` + "\n")
	fmt.Fprintf(b, `  <text class="sec-title" x="28" y="437">%s</text>`+"\n", esc(txt.TopProjectsLabel))

	n := min(3, len(r.Projects))
	if n == 0 {
		fmt.Fprintf(b, `  <text class="kpi-sub" x="28" y="462">%s</text>`+"\n", esc(txt.NoProjects))
		return
	}

	xs := [3]int{28, 293, 558}
	const cardW, cardY, cardH = 254, 445, 44
	const barW = 230

	for i := 0; i < n; i++ {
		p := r.Projects[i]
		px := xs[i]
		name := truncateRunes(p.Name, 16)
		if name == "" {
			name = txt.Dash
		}
		pct := clampFloat(p.Percent, 0, 100)
		stat := fmt.Sprintf("%s · %s", formatInt(max(0, p.Commits)), formatPct(pct))

		fmt.Fprintf(b, `  <rect class="panel" x="%d" y="%d" width="%d" height="%d" rx="7"/>`+"\n",
			px, cardY, cardW, cardH)
		fmt.Fprintf(b, `  <text class="proj-name" x="%d" y="%d">%s</text>`+"\n",
			px+12, cardY+19, esc(name))
		fmt.Fprintf(b, `  <text class="proj-stat" x="%d" y="%d" text-anchor="end">%s</text>`+"\n",
			px+cardW-12, cardY+19, esc(stat))

		fmt.Fprintf(b, `  <rect class="track" x="%d" y="%d" width="%d" height="5" rx="2.5"/>`+"\n",
			px+12, cardY+29, barW)
		fillW := float64(barW) * pct / 100.0
		if p.Commits > 0 && fillW < 4 {
			fillW = 4
		}
		if fillW > float64(barW) {
			fillW = float64(barW)
		}
		if fillW > 0 {
			fmt.Fprintf(b, `  <rect class="proj-bar" x="%d" y="%d" width="%.2f" height="5" rx="2.5"/>`+"\n",
				px+12, cardY+29, fillW)
		}
	}
}

func writeFooter(b *bytes.Buffer, r stats.Report, height int, txt i18n.Card) {
	fy := height - 11
	fmt.Fprintf(b, `  <text class="footer" x="28" y="%d">%s</text>`+"\n", fy, esc(txt.FooterBrand))

	if r.BusiestDay.Commits > 0 {
		if d := formatDateShort(r.BusiestDay.Date, txt.MonthShort); d != "" {
			commits := txt.CommitOne
			if r.BusiestDay.Commits != 1 {
				commits = fmt.Sprintf(txt.CommitMany, formatInt(r.BusiestDay.Commits))
			}
			line := fmt.Sprintf(txt.BusiestDay, d, commits)
			fmt.Fprintf(b, `  <text class="footer" x="812" y="%d" text-anchor="end">%s</text>`+"\n", fy, esc(line))
		}
	}
}

func langColor(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "go":
		return "#00ADD8"
	case "python":
		return "#3572A5"
	case "javascript":
		return "#f1e05a"
	case "typescript":
		return "#3178c6"
	case "rust":
		return "#dea584"
	case "c":
		return "#555555"
	case "c++":
		return "#f34b7d"
	case "c#":
		return "#178600"
	case "java":
		return "#b07219"
	case "kotlin":
		return "#A97BFF"
	case "scala":
		return "#c22d40"
	case "swift":
		return "#F05138"
	case "ruby":
		return "#701516"
	case "php":
		return "#4F5D95"
	case "shell":
		return "#89e051"
	case "html":
		return "#e34c26"
	case "css":
		return "#563d7c"
	case "vue":
		return "#41b883"
	case "svelte":
		return "#ff3e00"
	case "sql":
		return "#e38c00"
	case "markdown":
		return "#083fa1"
	case "yaml":
		return "#cb171e"
	case "json":
		return "#292929"
	case "toml":
		return "#9c4221"
	case "nix":
		return "#7e7eff"
	case "zig":
		return "#ec915c"
	case "lua":
		return "#000080"
	case "dart":
		return "#00B4AB"
	case "elixir":
		return "#6e4a7e"
	case "haskell":
		return "#5e5086"
	case "dockerfile":
		return "#384d54"
	case "makefile":
		return "#427819"
	case "other":
		return "#8b949e"
	default:
		palette := [8]string{"#3178c6", "#f0883e", "#3fb950", "#a371f7", "#f778ba", "#79c0ff", "#d29922", "#56d364"}
		var h uint32 = 2166136261
		for i := 0; i < len(name); i++ {
			h ^= uint32(name[i])
			h *= 16777619
		}
		return palette[h%uint32(len(palette))]
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
