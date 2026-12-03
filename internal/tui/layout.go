package tui

import (
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// fit cuts s to at most w columns and h lines and pads it to exactly h lines,
// so nothing a story draws can wrap or scroll the terminal.
func fit(s string, w, h int) string {
	lines := strings.Split(clip(s, w, h), "\n")
	for len(lines) < h {
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

// clip cuts s to at most w columns and h lines, without padding.
func clip(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for i, l := range lines {
		if lipgloss.Width(l) > w {
			lines[i] = ansi.Truncate(l, w, "")
		}
	}
	return strings.Join(lines, "\n")
}

// stack joins blocks top to bottom with a blank line between them when they
// fit in h lines, without blank lines when that is what it takes, and drops
// blocks from the end when even that is too tall. Empty blocks are skipped.
func stack(h int, blocks ...string) string {
	var bs []string
	for _, b := range blocks {
		if b != "" {
			bs = append(bs, b)
		}
	}
	height := func(bs []string, sep int) int {
		n := 0
		for _, b := range bs {
			n += strings.Count(b, "\n") + 1
		}
		if len(bs) > 1 {
			n += sep * (len(bs) - 1)
		}
		return n
	}
	for len(bs) > 0 {
		if height(bs, 1) <= h {
			return strings.Join(bs, "\n\n")
		}
		if height(bs, 0) <= h {
			return strings.Join(bs, "\n")
		}
		bs = bs[:len(bs)-1]
	}
	return ""
}

// center renders text wrapped to w columns, each line centred.
func center(w int, s string) string {
	return lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(s)
}

func fg(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

// phase maps the story's animation progress t (0→1) to the progress of one
// element that animates between from and to, so elements can come in turn.
func phase(t, from, to float64) float64 {
	switch {
	case t >= to:
		return 1
	case t <= from:
		return 0
	default:
		return (t - from) / (to - from)
	}
}

// count is n scaled by an animation progress, for counters that roll up.
func count(n int, p float64) int {
	if p >= 1 {
		return n
	}
	return int(float64(n) * p)
}

// fmtInt writes n with a thousands separator: 12345 → "12,345".
func fmtInt(n int, sep string) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(c)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// fmtFloat1 writes x with one decimal and no trailing ".0".
func fmtFloat1(x float64) string {
	s := strconv.FormatFloat(x, 'f', 1, 64)
	return strings.TrimSuffix(s, ".0")
}

// bigDigits is a 3-line block font for headline numbers.
var bigDigits = map[rune][3]string{
	'0': {"█▀█", "█ █", "▀▀▀"},
	'1': {"▀█ ", " █ ", "▀▀▀"},
	'2': {"▀▀█", "█▀▀", "▀▀▀"},
	'3': {"▀▀█", " ▀█", "▀▀▀"},
	'4': {"█ █", "▀▀█", "  ▀"},
	'5': {"█▀▀", "▀▀█", "▀▀▀"},
	'6': {"█▀▀", "█▀█", "▀▀▀"},
	'7': {"▀▀█", "  █", "  ▀"},
	'8': {"█▀█", "█▀█", "▀▀▀"},
	'9': {"█▀█", "▀▀█", "▀▀▀"},
}

// bigNumber draws s (digits and separators) in the block font. Characters
// the font lacks become a narrow gap, so "12,345" reads as 12 345.
func bigNumber(s string) string {
	var rows [3]strings.Builder
	for i, c := range s {
		if i > 0 {
			for r := range rows {
				rows[r].WriteByte(' ')
			}
		}
		g, ok := bigDigits[c]
		if !ok {
			g = [3]string{" ", " ", " "}
		}
		for r := range rows {
			rows[r].WriteString(g[r])
		}
	}
	return rows[0].String() + "\n" + rows[1].String() + "\n" + rows[2].String()
}
