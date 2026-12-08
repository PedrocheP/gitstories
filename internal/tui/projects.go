package tui

import (
	"fmt"

	"github.com/PedrocheP/gitstories/internal/stats"
)

// 7 · Top projects

var projectsPage = story{id: "projects", render: projectsStory}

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
