package fx

import (
	"image/color"
	"strconv"
	"strings"
)

// Look is what one cell of a rendered screen shows: what a person sees,
// resolved from the escape sequences. Tests use it to measure contrast.
type Look struct {
	Text   string // the grapheme; " " when blank, "" for the second half of a wide one
	Fg, Bg RGB    // its colours, terminal defaults filled in, reverse video applied
	Solid  bool   // it shows something: text, or a space with a background
}

// Inspect cuts a rendered screen into exactly w×h cells (as Fit would) and
// resolves each cell's colours; fg and bg are the terminal's own colours
// (what text and cells without a colour of their own show).
func Inspect(screen string, w, h int, fg, bg color.Color) []Look {
	if w <= 0 || h <= 0 {
		return nil
	}
	f := parseFrame(screen, w, h)
	dfg, dbg := ToRGB(fg), ToRGB(bg)
	looks := make([]penLook, len(f.pens))
	done := make([]bool, len(f.pens))
	out := make([]Look, len(f.cells))
	for i := range f.cells {
		c := &f.cells[i]
		if !done[c.pen] {
			looks[c.pen], done[c.pen] = resolvePen(f.pens[c.pen]), true
		}
		pl := looks[c.pen]
		l := Look{Text: f.text(c), Fg: dfg, Bg: dbg, Solid: c.solid}
		if c.wide == -1 {
			l.Text = ""
		}
		if pl.hasFg {
			l.Fg = pl.fg
		}
		if pl.hasBg {
			l.Bg = pl.bg
		}
		if pl.reverse {
			l.Fg, l.Bg = l.Bg, l.Fg
		}
		out[i] = l
	}
	return out
}

// penLook is the colours a pen (a run of SGR sequences) sets.
type penLook struct {
	fg, bg                RGB
	hasFg, hasBg, reverse bool
}

// resolvePen reads the colours out of a pen: 24-bit, 256-colour and the 16
// ANSI colours (as xterm draws them by default), resets and reverse video.
func resolvePen(pen string) penLook {
	var p penLook
	for pen != "" {
		i := strings.Index(pen, "\x1b[")
		if i < 0 {
			break
		}
		pen = pen[i+2:]
		j := strings.IndexByte(pen, 'm')
		if j < 0 {
			break
		}
		params := pen[:j]
		pen = pen[j+1:]
		if params == "" {
			p = penLook{}
			continue
		}
		var tbuf [16]string
		toks := tbuf[:0]
		for {
			tok, rest, more := strings.Cut(params, ";")
			toks = append(toks, tok)
			if !more {
				break
			}
			params = rest
		}
		num := func(k int) int {
			if k >= len(toks) {
				return 0
			}
			main, _, _ := strings.Cut(toks[k], ":")
			n, _ := strconv.Atoi(main)
			return n
		}
		for k := 0; k < len(toks); k++ {
			main, _, _ := strings.Cut(toks[k], ":")
			n, err := strconv.Atoi(main)
			if err != nil && main != "" {
				continue
			}
			switch {
			case main == "" || n == 0:
				p = penLook{}
			case n == 7:
				p.reverse = true
			case n == 27:
				p.reverse = false
			case n == 39:
				p.hasFg = false
			case n == 49:
				p.hasBg = false
			case n >= 30 && n <= 37:
				p.fg, p.hasFg = xterm(n-30), true
			case n >= 90 && n <= 97:
				p.fg, p.hasFg = xterm(n-90+8), true
			case n >= 40 && n <= 47:
				p.bg, p.hasBg = xterm(n-40), true
			case n >= 100 && n <= 107:
				p.bg, p.hasBg = xterm(n-100+8), true
			case n == 38 || n == 48 || n == 58:
				var c RGB
				switch num(k + 1) {
				case 5:
					c = xterm(num(k + 2))
					k += 2
				case 2:
					c = RGB{uint8(num(k + 2)), uint8(num(k + 3)), uint8(num(k + 4))}
					k += 4
				default:
					continue
				}
				switch n {
				case 38:
					p.fg, p.hasFg = c, true
				case 48:
					p.bg, p.hasBg = c, true
				}
			}
		}
	}
	return p
}

// xtermBasic is how xterm draws the 16 ANSI colours by default.
var xtermBasic = [16]RGB{
	{0, 0, 0}, {205, 0, 0}, {0, 205, 0}, {205, 205, 0}, {0, 0, 238}, {205, 0, 205}, {0, 205, 205}, {229, 229, 229},
	{127, 127, 127}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0}, {92, 92, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
}

// xterm is colour n of the 256-colour palette.
func xterm(n int) RGB {
	switch {
	case n < 0 || n > 255:
		return RGB{}
	case n < 16:
		return xtermBasic[n]
	case n >= 232:
		v := uint8(8 + 10*(n-232))
		return RGB{v, v, v}
	}
	n -= 16
	level := func(v int) uint8 {
		if v == 0 {
			return 0
		}
		return uint8(55 + 40*v)
	}
	return RGB{level(n / 36), level(n / 6 % 6), level(n % 6)}
}

// FlashSwing is the smallest luminance change that counts towards a flash
// (WCAG: a change of 10 % of the relative luminance range).
const FlashSwing = 0.1

// Swings measures how often a luminance series (one point of the screen,
// sampled fps times a second) swings up or down by at least FlashSwing: it
// returns the most swings in any one second. A flash is two opposing
// swings, so at most 2·MaxHz (6) swings a second keeps the "no more than
// three flashes a second" rule.
func Swings(series []float64, fps float64) int {
	if len(series) == 0 || !(fps > 0) {
		return 0
	}
	var at []int // frame of each swing
	lo, hi := series[0], series[0]
	ext, dir := series[0], 0
	for i, v := range series {
		switch dir {
		case 0:
			lo, hi = min(lo, v), max(hi, v)
			if v-lo >= FlashSwing {
				dir, ext = 1, v
				at = append(at, i)
			} else if hi-v >= FlashSwing {
				dir, ext = -1, v
				at = append(at, i)
			}
		case 1:
			if v > ext {
				ext = v
			} else if ext-v >= FlashSwing {
				dir, ext = -1, v
				at = append(at, i)
			}
		default:
			if v < ext {
				ext = v
			} else if v-ext >= FlashSwing {
				dir, ext = 1, v
				at = append(at, i)
			}
		}
	}
	window := int(fps)
	most, j := 0, 0
	for i := range at {
		for at[i]-at[j] >= window {
			j++
		}
		most = max(most, i-j+1)
	}
	return most
}
