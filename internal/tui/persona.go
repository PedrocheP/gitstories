package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/PedrocheP/gitstories/internal/stats"
)

// 5 · Persona

var personaPage = story{id: "persona", render: personaStory}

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
