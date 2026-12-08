package tui

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/PedrocheP/gitstories/internal/stats"
)

// 9 · Commit words and kinds

var wordsPage = story{id: "words", render: wordsStory}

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
