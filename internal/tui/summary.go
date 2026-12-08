package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// 11 · Summary and "save your card"

var summaryPage = story{id: "summary", render: summaryStory}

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
