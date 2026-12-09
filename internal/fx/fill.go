package fx

import (
	"image/color"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// Fill makes a rendered screen own every one of its w×h cells: a cell that
// sets no background gets bg, a cell that sets no foreground gets fg, and
// short or missing lines are padded with spaces in those colours. So the
// screen looks the same whatever the terminal's own colours are (a black
// Windows Terminal, a white PowerShell).
//
// It is one pass over the text, run last on a finished frame (after Stage,
// Compose and transitions, which still see blank cells as blank). Every
// cell's grapheme and every colour the screen sets are kept byte for byte:
// Fill only adds sequences in front of cells and resets at the ends of
// lines. Stage's rule that blank cells are exactly the theme's background
// still holds as long as bg is that background (Base).
//
// Each line starts with no style, as Inspect reads it: a style is never
// carried from one line to the next. Like Inspect, it cuts the screen to w
// columns and h lines.
func Fill(s string, w, h int, fg, bg color.Color) string {
	if w <= 0 || h <= 0 {
		return s
	}
	f, b := ToRGB(fg), ToRGB(bg)
	fill := fillPen{
		fg:   "\x1b[" + sgrRGB(38, f) + "m",
		bg:   "\x1b[" + sgrRGB(48, b) + "m",
		both: "\x1b[" + sgrRGB(38, f) + ";" + sgrRGB(48, b) + "m",
	}
	var out strings.Builder
	// Room for the input, some added colours and padding: one allocation
	// for nearly every frame.
	out.Grow(len(s) + len(s)/16 + h*(w+2*len(fill.both)+16) + 256)
	base := 0
	for y := range h {
		if y > 0 {
			out.WriteByte('\n')
		}
		line := ""
		if base <= len(s) {
			end := strings.IndexByte(s[base:], '\n')
			if end < 0 {
				end = len(s) - base
			}
			line = strings.TrimSuffix(s[base:base+end], "\r")
			base += end + 1
		}
		fillLine(&out, line, w, &fill)
	}
	return out.String()
}

// fillPen is the escape sequences Fill writes.
type fillPen struct{ fg, bg, both string }

func sgrRGB(code int, c RGB) string {
	b := make([]byte, 0, 20)
	b = strconv.AppendInt(b, int64(code), 10)
	b = append(b, ";2;"...)
	b = strconv.AppendUint(b, uint64(c.R), 10)
	b = append(b, ';')
	b = strconv.AppendUint(b, uint64(c.G), 10)
	b = append(b, ';')
	b = strconv.AppendUint(b, uint64(c.B), 10)
	return string(b)
}

// fillState is what the style in effect sets, as far as Fill cares.
type fillState struct {
	hasFg, hasBg bool
	dirty        bool // a style is in effect: reset it before the line ends
}

// fillLine writes one line, cut at w columns and padded to w. Bytes are
// copied in runs (line[from:i] is still to be written), so a frame that
// already sets every colour costs one copy.
func fillLine(out *strings.Builder, line string, w int, p *fillPen) {
	var (
		st    fillState
		x     int
		state byte
		from  int
	)
	// cell is called before a cell is written at i: it adds the colours
	// the style in effect lacks.
	cell := func(i int) {
		if st.hasFg && st.hasBg {
			return
		}
		out.WriteString(line[from:i])
		from = i
		switch {
		case st.hasFg:
			out.WriteString(p.bg)
		case st.hasBg:
			out.WriteString(p.fg)
		default:
			out.WriteString(p.both)
		}
		st.hasFg, st.hasBg, st.dirty = true, true, true
	}
	i := 0
	for i < len(line) && x < w {
		c := line[i]
		// A run of printable ASCII not followed by a combining mark: one
		// column each (as scanLine counts them).
		if c >= 0x20 && c < 0x7f && alone(line, i+1) {
			cell(i)
			j := i + 1
			for j < len(line) && x+(j-i) < w && line[j] >= 0x20 && line[j] < 0x7f && alone(line, j+1) {
				j++
			}
			x += j - i
			i = j
			continue
		}
		// A CSI sequence: styles, which change the state.
		if c == 0x1b && i+1 < len(line) && line[i+1] == '[' {
			if end, ok := st.sgr(line, i+2); ok {
				i = end
				continue
			}
			j := i + 2
			for j < len(line) && line[j] >= 0x20 && line[j] <= 0x3f {
				j++
			}
			if j < len(line) && line[j] >= 0x40 && line[j] <= 0x7e {
				if line[j] == 'm' {
					st.apply(line[i+2 : j])
				}
				i = j + 1
				continue
			}
		}
		// A one-column character on its own (box drawing, blocks…).
		if c >= 0xc2 && c < 0xf0 {
			r, size := utf8.DecodeRuneInString(line[i:])
			if narrow(r) && alone(line, i+size) {
				cell(i)
				x++
				i += size
				continue
			}
		}
		seq, width, n, ns := ansi.DecodeSequence(line[i:], state, nil)
		state = ns
		if n <= 0 {
			break
		}
		if width == 0 {
			if isSGR(seq) {
				st.apply(seq[2 : len(seq)-1])
			}
			if len(seq) == 0 || seq[0] != 0x1b {
				// A control character: dropped, as Inspect drops it.
				out.WriteString(line[from:i])
				from = i + n
			}
			i += n
			continue
		}
		if x+width > w {
			break
		}
		cell(i)
		x += width
		i += n
	}
	out.WriteString(line[from:i])
	if st.dirty {
		out.WriteString("\x1b[m")
	}
	if x < w {
		out.WriteString(p.both)
		for ; x < w; x++ {
			out.WriteByte(' ')
		}
		out.WriteString("\x1b[m")
	}
}

// alone says whether what starts at line[k] cannot join the grapheme
// before it: the end, ASCII (an escape sequence, a space…), or a character
// that never combines (narrow: a run of half blocks, say).
func alone(line string, k int) bool {
	if k >= len(line) || line[k] < 0x80 {
		return true
	}
	if line[k] < 0xc2 || line[k] >= 0xf0 {
		return false
	}
	r, _ := utf8.DecodeRuneInString(line[k:])
	return narrow(r)
}

// sgr reads an SGR sequence whose parameters start at p (just after
// "ESC ["), when they are only plain numbers and ';' (what lipgloss and
// Stage write: a reset or 24-bit colours in almost every cell of a scene).
// The arguments of a colour (38;2;r;g;b) are skipped, not read. It returns
// the index just after the final 'm'; ok is false for anything else,
// which the general path reads.
func (st *fillState) sgr(line string, p int) (end int, ok bool) {
	i := p
	for {
		n, j, next := sgrNum(line, i)
		i = j
		if next == 0 {
			return 0, false
		}
		switch {
		case n == 0:
			*st = fillState{}
		case n == 39:
			st.hasFg, st.dirty = false, true
		case n == 49:
			st.hasBg, st.dirty = false, true
		case n >= 30 && n <= 38, n >= 90 && n <= 97:
			st.hasFg, st.dirty = true, true
		case n >= 40 && n <= 48, n >= 100 && n <= 107:
			st.hasBg, st.dirty = true, true
		default:
			st.dirty = true
		}
		if (n == 38 || n == 48 || n == 58) && next == ';' {
			mode := 0
			if mode, i, next = sgrNum(line, i); next == 0 {
				return 0, false
			}
			args := 0
			switch mode {
			case 5:
				args = 1
			case 2:
				args = 3
			}
			for ; args > 0 && next == ';'; args-- {
				// An argument: digits up to the next ';' or 'm', not read.
				for i < len(line) && line[i]-'0' <= 9 {
					i++
				}
				if i >= len(line) || (line[i] != ';' && line[i] != 'm') {
					return 0, false
				}
				next = line[i]
				i++
			}
		}
		if next == 'm' {
			return i, true
		}
	}
}

// sgrNum reads one plain SGR parameter at i: its value, the index after
// the byte that ends it, and that byte (';' or 'm'; 0 = not a plain one).
func sgrNum(line string, i int) (n, j int, next byte) {
	start := i
	for i < len(line) && line[i]-'0' <= 9 {
		n = n*10 + int(line[i]-'0')
		i++
	}
	if i >= len(line) || i-start > 4 || (line[i] != ';' && line[i] != 'm') {
		return 0, i, 0
	}
	return n, i + 1, line[i]
}

// apply updates the state with the parameters of any SGR sequence, byte
// by byte, without allocating.
func (st *fillState) apply(params string) {
	skip := 0 // parameters still to skip: the arguments of 38;5;n / 38;2;r;g;b
	ext := 0  // the parameter after 38/48/58 (5 or 2) is next
	for i := 0; i <= len(params); {
		// One parameter: a number (or nothing), maybe with :sub-parameters.
		n, digits, bad, sub := 0, 0, false, false
		for i < len(params) && params[i] != ';' {
			c := params[i]
			switch {
			case c == ':':
				sub = true
			case sub:
			case c >= '0' && c <= '9':
				if digits < 4 {
					n = n*10 + int(c-'0')
				}
				digits++
			default:
				bad = true
			}
			i++
		}
		i++ // past the ';' (or the end)
		switch {
		case ext != 0:
			switch n {
			case 5:
				skip = 1
			case 2:
				skip = 3
			}
			ext = 0
			continue
		case skip > 0:
			skip--
			continue
		case bad:
			st.dirty = true
			continue
		case n == 0:
			*st = fillState{}
			continue
		}
		st.dirty = true
		switch {
		case n == 39:
			st.hasFg = false
		case n == 49:
			st.hasBg = false
		case n >= 30 && n <= 37, n >= 90 && n <= 97:
			st.hasFg = true
		case n >= 40 && n <= 47, n >= 100 && n <= 107:
			st.hasBg = true
		case n == 38 || n == 48 || n == 58:
			if n == 38 {
				st.hasFg = true
			} else if n == 48 {
				st.hasBg = true
			}
			if !sub { // 38;5;n or 38;2;r;g;b: the arguments follow
				ext = n
			}
		}
	}
}
