package fx

import (
	"math"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// A frame is a rendered screen (text with ANSI styles) cut into cells, so
// screens can be composed cell by cell and written back out.

// pcell is one cell of a parsed frame. It holds no pointers (its text is an
// offset into the frame's source), so a frame is cheap for the GC.
type pcell struct {
	off    int32  // where its grapheme starts in frame.srcs[src]
	n      uint16 // the grapheme's length in bytes; 0 = a blank (a space)
	pen    uint16 // index into frame.pens: the SGR state in effect (0 = none)
	pre    uint16 // index into frame.pens: other zero-width sequences just before it (0 = none)
	wide   int8   // 1 normal, 2 first column of a wide grapheme, -1 its second column
	solid  bool   // content: anything but a space with nothing drawn on it
	opaque bool   // the pen paints spaces (background, reverse, underline…)
	src    uint8  // which source text (a transition mixes two)
	sx     int16  // the column it had in its source
}

type frame struct {
	w, h  int
	cells []pcell
	pens  []string // pens[0] = ""
	srcs  []string
}

func (f *frame) at(x, y int) *pcell { return &f.cells[y*f.w+x] }

// text is the grapheme of c.
func (f *frame) text(c *pcell) string {
	if c.n == 0 {
		return " "
	}
	return f.srcs[c.src][c.off : c.off+int32(c.n)]
}

var blank = pcell{wide: 1}

// scanLine walks one line of styled text cell by cell, calling emit for
// each grapheme that fits in w columns. off is where the grapheme starts in
// line; pen is the SGR state, pre the other escape sequences seen since the
// previous grapheme.
func scanLine(line string, w int, emit func(x, width, off, n int, pen string, st sgrState, pre string)) {
	var (
		state byte
		pen   string
		st    sgrState
		pre   string
		x     int
	)
	for i := 0; i < len(line) && x < w; {
		b := line[i]
		// Fast path: printable ASCII not followed by a combining mark is a
		// one-column grapheme on its own (most cells of a screen).
		if b >= 0x20 && b < 0x7f && (i+1 == len(line) || line[i+1] < 0x80) {
			emit(x, 1, i, 1, pen, st, pre)
			pre = ""
			x++
			i++
			continue
		}
		seq, width, n, ns := ansi.DecodeSequence(line[i:], state, nil)
		state = ns
		if n <= 0 {
			break
		}
		if width == 0 {
			switch {
			case isSGR(seq):
				pen = st.apply(pen, seq)
			case len(seq) > 0 && seq[0] == 0x1b:
				pre += seq
			}
			i += n
			continue
		}
		if x+width > w {
			break
		}
		emit(x, width, i, n, pen, st, pre)
		pre = ""
		x += width
		i += n
	}
}

// parseFrame cuts s into exactly w×h cells: longer lines and extra lines are
// cut, missing ones are blank.
func parseFrame(s string, w, h int) frame {
	f := frame{w: w, h: h, cells: make([]pcell, w*h), pens: []string{""}, srcs: []string{s}}
	penIdx := map[string]uint16{"": 0}
	intern := func(s string) uint16 {
		if i, ok := penIdx[s]; ok {
			return i
		}
		if len(f.pens) == 1<<16-1 {
			return 0 // absurdly many styles: degrade to plain
		}
		i := uint16(len(f.pens))
		f.pens = append(f.pens, s)
		penIdx[s] = i
		return i
	}
	for i := range f.cells {
		f.cells[i] = blank
	}
	var (
		row     []pcell
		base    int
		lastPen string
		penI    uint16
	)
	emit := func(x, width, off, n int, pen string, st sgrState, pre string) {
		if pen != lastPen {
			lastPen, penI = pen, intern(pen)
		}
		c := pcell{off: int32(base + off), n: uint16(n), pen: penI, wide: 1, opaque: st.opaque(), sx: int16(x)}
		if n == 1 && s[base+off] == ' ' {
			c.n = 0
		}
		c.solid = c.n != 0 || c.opaque
		if pre != "" {
			c.pre = intern(pre)
		}
		if width == 2 {
			c.wide = 2
			row[x] = c
			c.n, c.wide, c.pre, c.sx = 0, -1, 0, int16(x+1)
			row[x+1] = c
			return
		}
		row[x] = c
	}
	for y := 0; y < h && base <= len(s); y++ {
		end := strings.IndexByte(s[base:], '\n')
		if end < 0 {
			end = len(s) - base
		}
		line := strings.TrimSuffix(s[base:base+end], "\r")
		row = f.cells[y*w : (y+1)*w]
		lastPen, penI = "", 0
		scanLine(line, w, emit)
		base += end + 1
	}
	return f
}

// isSGR says whether seq is "ESC [ … m".
func isSGR(seq string) bool {
	return len(seq) >= 3 && seq[0] == 0x1b && seq[1] == '[' && seq[len(seq)-1] == 'm'
}

// sgrState tracks just enough of the SGR attributes to know whether a space
// in that style shows anything.
type sgrState struct{ bg, reverse, underline, strike, overline bool }

func (s sgrState) opaque() bool { return s.bg || s.reverse || s.underline || s.strike || s.overline }

// apply updates the state with one SGR sequence and returns the new pen: the
// sequences to replay, after a reset, to get the same style.
func (s *sgrState) apply(pen, seq string) string {
	params := seq[2 : len(seq)-1]
	if params == "" {
		*s = sgrState{}
		return ""
	}
	toks := strings.Split(params, ";")
	reset := false
	for i := 0; i < len(toks); i++ {
		tok := toks[i]
		main, sub, _ := strings.Cut(tok, ":")
		switch main {
		case "", "0":
			*s = sgrState{}
			reset = true
		case "4":
			s.underline = sub != "0"
		case "24":
			s.underline = false
		case "7":
			s.reverse = true
		case "27":
			s.reverse = false
		case "9":
			s.strike = true
		case "29":
			s.strike = false
		case "53":
			s.overline = true
		case "55":
			s.overline = false
		case "49":
			s.bg = false
		case "38", "48", "58":
			if main == "48" {
				s.bg = true
			}
			if sub == "" && i+1 < len(toks) { // 38;5;n or 38;2;r;g;b
				switch toks[i+1] {
				case "5":
					i += 2
				case "2":
					i += 4
				}
			}
		default:
			if len(main) == 2 && main[0] == '4' && main[1] >= '0' && main[1] <= '7' ||
				len(main) == 3 && main[:2] == "10" && main[2] >= '0' && main[2] <= '7' {
				s.bg = true
			}
		}
	}
	if reset {
		return seq
	}
	return pen + seq
}

// overlay is what Compose draws in one transparent cell (Rune 0 = nothing).
type overlay struct {
	r rune
	c RGB
}

// bgPen marks "a background colour is set"; no real pen starts with NUL.
const bgPen = "\x00bg"

// render writes the frame back out: exactly h lines of exactly w cells. Where
// over (nil, or w×h) has a rune and the frame's cell is not solid, that rune
// is drawn instead of the blank.
func (f *frame) render(over []overlay) string {
	var b strings.Builder
	b.Grow(f.w*f.h*2 + 64)
	for y := range f.h {
		if y > 0 {
			b.WriteByte('\n')
		}
		cur, curOpaque, curBg := "", false, RGB{}
		set := func(pen string, opaque bool) {
			if pen == cur {
				return
			}
			if cur != "" {
				b.WriteString("\x1b[m")
			}
			b.WriteString(pen)
			cur, curOpaque = pen, opaque
		}
		row := f.cells[y*f.w : (y+1)*f.w]
		for x := 0; x < len(row); x++ {
			c := &row[x]
			ok := c.solid
			switch {
			case c.wide == 2:
				// Keep a wide grapheme only when both of its halves are here.
				ok = ok && x+1 < len(row) && row[x+1].wide == -1 && row[x+1].src == c.src && row[x+1].sx == c.sx+1
				if ok {
					if c.pre != 0 {
						b.WriteString(f.pens[c.pre])
					}
					set(f.pens[c.pen], c.opaque)
					b.WriteString(f.text(c))
					x++ // its second half is written with it
					continue
				}
			case c.wide == -1:
				ok = false // an orphaned second half
			}
			if ok {
				if c.pre != 0 {
					b.WriteString(f.pens[c.pre])
				}
				set(f.pens[c.pen], c.opaque)
				b.WriteString(f.text(c))
				continue
			}
			if over != nil {
				if o := over[y*f.w+x]; o.r != 0 {
					if cur != bgPen || o.c != curBg {
						if cur != "" {
							b.WriteString("\x1b[m")
						}
						b.WriteString(fgSGR(o.c))
						cur, curOpaque, curBg = bgPen, false, o.c
					}
					b.WriteRune(o.r)
					continue
				}
			}
			if curOpaque {
				set("", false)
			}
			b.WriteByte(' ')
		}
		if cur != "" {
			b.WriteString("\x1b[m")
		}
	}
	return b.String()
}

// Rect is an area of the screen in cells.
type Rect struct{ X, Y, W, H int }

// Empty says whether r covers no cell.
func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

// Offset moves r by dx, dy.
func (r Rect) Offset(dx, dy int) Rect { return Rect{r.X + dx, r.Y + dy, r.W, r.H} }

// Bounds is the smallest Rect around every cell of s that shows something
// (text, or a styled space with a background). Empty s gives an empty Rect.
func Bounds(s string) Rect {
	x0, y0, x1, y1 := math.MaxInt, math.MaxInt, -1, -1
	y := 0
	for l := range strings.SplitSeq(s, "\n") {
		scanLine(strings.TrimSuffix(l, "\r"), math.MaxInt, func(x, width, off, n int, _ string, st sgrState, _ string) {
			if (n == 1 && l[off] == ' ') && !st.opaque() {
				return
			}
			x0, x1 = min(x0, x), max(x1, x+width-1)
			y0, y1 = min(y0, y), max(y1, y)
		})
		y++
	}
	if x1 < 0 {
		return Rect{}
	}
	return Rect{x0, y0, x1 - x0 + 1, y1 - y0 + 1}
}

func (f *frame) bounds() Rect {
	x0, y0, x1, y1 := f.w, f.h, -1, -1
	for y := range f.h {
		for x := range f.w {
			if f.cells[y*f.w+x].solid {
				x0, x1 = min(x0, x), max(x1, x)
				y0, y1 = min(y0, y), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return Rect{}
	}
	return Rect{x0, y0, x1 - x0 + 1, y1 - y0 + 1}
}
