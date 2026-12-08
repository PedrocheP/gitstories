package tui

import (
	"fmt"
	"math"

	"github.com/PedrocheP/gitstories/internal/stats"
)

// 10 · Against last year

var vsLastPage = story{id: "vs-last-year", render: vsLastStory}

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
