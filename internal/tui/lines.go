package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/stats"
)

// 8 · Busiest day, lines and biggest commit

var linesPage = story{id: "lines", render: linesStory}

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
