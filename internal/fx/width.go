package fx

import (
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// Width is the width of s in terminal cells: the widest of its lines, as
// lipgloss.Width counts it (ansi.StringWidth per line). It reads plain
// ASCII, one-column characters that never combine (see narrow) and CSI
// styles directly, which is what screens are made of; a line with anything
// else is measured by ansi.StringWidth.
func Width(s string) int {
	widest := 0
	start := 0
	for start <= len(s) {
		end := start
		for end < len(s) && s[end] != '\n' {
			end++
		}
		if w := lineWidth(s[start:end]); w > widest {
			widest = w
		}
		start = end + 1
	}
	return widest
}

// lineWidth is ansi.StringWidth of one line.
func lineWidth(line string) int {
	n := 0
	for i := 0; i < len(line); {
		b := line[i]
		switch {
		case b >= 0x20 && b < 0x7f:
			if i+1 < len(line) && !alone(line, i+1) {
				return ansi.StringWidth(line)
			}
			n++
			i++
		case b >= 0xc2 && b < 0xf0:
			r, size := utf8.DecodeRuneInString(line[i:])
			if !narrow(r) || !alone(line, i+size) {
				return ansi.StringWidth(line)
			}
			n++
			i += size
		case b == 0x1b && i+1 < len(line) && line[i+1] == '[':
			j := i + 2
			for j < len(line) && line[j] >= 0x30 && line[j] <= 0x3f {
				j++
			}
			if j >= len(line) || line[j] < 0x40 || line[j] > 0x7e {
				return ansi.StringWidth(line)
			}
			i = j + 1
		default:
			return ansi.StringWidth(line)
		}
	}
	return n
}
