package tui

import (
	"image/color"
	"math"
	"strconv"
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/fx"
)

// fit cuts s to at most w columns and h lines and pads it to exactly h lines,
// so nothing a story draws can wrap or scroll the terminal.
func fit(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for i, l := range lines {
		if fx.Width(l) > w {
			lines[i] = ansi.Truncate(l, w, "")
		}
	}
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
		if fx.Width(l) > w {
			lines[i] = ansi.Truncate(l, w, "")
		}
	}
	return strings.Join(lines, "\n")
}

// spaces is n spaces (none for n <= 0).
func spaces(n int) string {
	if n <= 0 {
		return ""
	}
	return strings.Repeat(" ", n)
}

// placeHorizontal is lipgloss.PlaceHorizontal(width, lipgloss.Center, str)
// (spaces around each line, the remainder on the left), measuring with
// fx.Width.
func placeHorizontal(width int, str string) string {
	text := str
	if strings.ContainsAny(text, "\t\r") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\t", "    "), "\r\n", "\n")
	}
	lines := strings.Split(text, "\n")
	widths := make([]int, len(lines))
	widest := 0
	for i, l := range lines {
		widths[i] = fx.Width(l)
		widest = max(widest, widths[i])
	}
	gap := width - widest
	if gap <= 0 {
		return str
	}
	var b strings.Builder
	b.Grow(len(text) + len(lines)*(gap+1))
	for i, l := range lines {
		total := gap + max(0, widest-widths[i])
		split := int(math.Round(float64(total) * 0.5))
		left := total - split
		right := total - left
		b.WriteString(spaces(left))
		b.WriteString(l)
		b.WriteString(spaces(right))
		if i < len(lines)-1 {
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// place is lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center,
// str), measuring with fx.Width.
func place(width, height int, str string) string {
	str = placeHorizontal(width, str)
	gap := height - (strings.Count(str, "\n") + 1)
	if gap <= 0 {
		return str
	}
	text := str
	if strings.ContainsAny(text, "\t\r") {
		text = strings.ReplaceAll(strings.ReplaceAll(text, "\t", "    "), "\r\n", "\n")
	}
	empty := spaces(fx.Width(text))
	split := int(math.Round(float64(gap) * 0.5))
	top := gap - split
	bottom := gap - top
	var b strings.Builder
	b.Grow(len(str) + (gap+1)*(len(empty)+1))
	for range top {
		b.WriteString(empty)
		b.WriteByte('\n')
	}
	b.WriteString(str)
	for range bottom {
		b.WriteByte('\n')
		b.WriteString(empty)
	}
	return b.String()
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
	if out, ok := centerFast(w, s); ok {
		return out
	}
	return lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(s)
}

// styleOpen says whether line ends with a style still in effect (an SGR
// sequence after the last reset). lipgloss closes such a style when it
// wraps the line, so only lines that close their own are measured here.
func styleOpen(line string) bool {
	open := false
	for i := 0; i+1 < len(line); i++ {
		if line[i] != 0x1b || line[i+1] != '[' {
			continue
		}
		j := i + 2
		for j < len(line) && line[j] >= 0x30 && line[j] <= 0x3f {
			j++
		}
		if j < len(line) && line[j] >= 0x40 && line[j] <= 0x7e {
			if line[j] == 'm' {
				p := line[i+2 : j]
				open = !(p == "" || p == "0")
			}
			i = j
		}
	}
	return open
}

// centerFast is center for text that needs no wrapping (no tabs or
// carriage returns, every line at most w columns): each line gets spaces
// on both sides, the odd one on the right. ok is false for anything else.
func centerFast(w int, s string) (out string, ok bool) {
	if w <= 0 || strings.ContainsAny(s, "\t\r") {
		return "", false
	}
	lines := strings.Split(s, "\n")
	widths := make([]int, len(lines))
	for i, l := range lines {
		if widths[i] = fx.Width(l); widths[i] > w || styleOpen(l) {
			return "", false
		}
	}
	var b strings.Builder
	b.Grow(len(s) + len(lines)*(w+1))
	for i, l := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		gap := w - widths[i]
		left := gap / 2
		b.WriteString(spaces(left))
		b.WriteString(l)
		b.WriteString(spaces(left + gap%2))
	}
	return b.String(), true
}

// padBlock is lipgloss.NewStyle().Width(fx.Width(s)).Render(s) for text
// without tabs or carriage returns: every line padded on the right to the
// widest.
func padBlock(s string) (out string, ok bool) {
	if strings.ContainsAny(s, "\t\r") {
		return "", false
	}
	lines := strings.Split(s, "\n")
	widths := make([]int, len(lines))
	widest := 0
	for i, l := range lines {
		if widths[i] = fx.Width(l); styleOpen(l) {
			return "", false
		}
		widest = max(widest, widths[i])
	}
	var b strings.Builder
	b.Grow(len(s) + len(lines)*widest)
	for i, l := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(l)
		b.WriteString(spaces(widest - widths[i]))
	}
	return b.String(), true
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
	'+': {" ▄ ", "▀█▀", " ▀ "},
	'-': {"   ", "▀▀▀", "   "},
	'.': {" ", " ", "▄"},
	'%': {"█ ▄▀", " ▄▀ ", "▄▀ █"},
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

// clean makes text that came from a repository safe to print: control
// characters (an escape sequence in a commit subject could move the cursor
// or rewrite the screen) become spaces.
func clean(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
}

// centerBlock centres a multi-line block as one unit: its lines are padded
// to the same width first, so the left edges stay aligned.
func centerBlock(w int, s string) string {
	if s == "" {
		return ""
	}
	if out, ok := padBlock(s); ok {
		return center(w, out)
	}
	return center(w, lipgloss.NewStyle().Width(fx.Width(s)).Render(s))
}

// padLeft right-aligns s in w columns.
func padLeft(s string, w int) string {
	if n := w - fx.Width(s); n > 0 {
		return strings.Repeat(" ", n) + s
	}
	return s
}

// padRight left-aligns s in w columns.
func padRight(s string, w int) string {
	if n := w - fx.Width(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

// finite maps NaN and ±Inf (a hand-made JSON report) to 0.
func finite(x float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	return x
}

// columns right-aligns each column of cells (which may carry styles) and
// joins a row's cells with two spaces. Rows may have fewer cells.
func columns(rows [][]string) []string {
	var widths []int
	for _, row := range rows {
		for i, cell := range row {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], fx.Width(cell))
		}
	}
	out := make([]string, len(rows))
	for r, row := range rows {
		var b strings.Builder
		for i, w := range widths {
			if i > 0 {
				b.WriteString("  ")
			}
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			b.WriteString(padLeft(cell, w))
		}
		out[r] = b.String()
	}
	return out
}
