package tui

import (
	"fmt"
)

// 6 · Languages

var languagesPage = story{id: "languages", render: languagesStory}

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
