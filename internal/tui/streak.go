package tui

import (
	"fmt"
)

// 3 · Longest streak

var streakPage = story{id: "streak", render: streakStory}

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
