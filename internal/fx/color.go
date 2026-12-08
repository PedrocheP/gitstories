package fx

import (
	"image/color"
	"math"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// RGB is a 24-bit colour. It is a color.Color, so it works anywhere lipgloss
// takes one.
type RGB struct{ R, G, B uint8 }

// RGBA implements color.Color (always opaque).
func (c RGB) RGBA() (r, g, b, a uint32) {
	return uint32(c.R) * 0x101, uint32(c.G) * 0x101, uint32(c.B) * 0x101, 0xffff
}

// Hex is "#rrggbb".
func (c RGB) Hex() string {
	const digits = "0123456789abcdef"
	return string([]byte{'#',
		digits[c.R>>4], digits[c.R&15], digits[c.G>>4], digits[c.G&15], digits[c.B>>4], digits[c.B&15]})
}

// ToRGB converts any colour; nil is black. A palette colour (ANSI 0–15 or
// 256) becomes the xterm default for that index, which may not match the
// user's palette: see Exact.
func ToRGB(c color.Color) RGB {
	if c == nil {
		return RGB{}
	}
	if v, ok := c.(RGB); ok {
		return v
	}
	r, g, b, _ := c.RGBA()
	return RGB{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
}

// Exact says whether c is a fixed RGB colour. Palette colours (ANSI 0–15,
// 256-colour indexes, lipgloss.NoColor) look however the user's terminal
// palette says, so blending them gives colours that do not match the screen:
// effects should fall back to a solid look when a theme colour is not exact.
func Exact(c color.Color) bool {
	switch c.(type) {
	case RGB, color.RGBA, color.NRGBA, color.RGBA64, color.NRGBA64, ansi.RGBColor, ansi.TrueColor, lipgloss.RGBColor:
		return true
	}
	return false
}

// Blend goes from a (t = 0) to b (t = 1), channel by channel.
func Blend(a, b color.Color, t float64) RGB { return blend(ToRGB(a), ToRGB(b), t) }

func blend(a, b RGB, t float64) RGB {
	t = Clamp01(t)
	mix := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x) + float64(float64(int(y)-int(x))*t)))
	}
	return RGB{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B)}
}

var (
	white = RGB{255, 255, 255}
	black = RGB{}
)

// Brighten moves c towards white by amount (0…1).
func Brighten(c color.Color, amount float64) RGB { return blend(ToRGB(c), white, amount) }

// Dim moves c towards black by amount (0…1). To fade towards the screen's
// background instead, use Blend(c, background, amount).
func Dim(c color.Color, amount float64) RGB { return blend(ToRGB(c), black, amount) }

// Stops are the colours of a gradient, evenly spaced.
type Stops []color.Color

// At is the gradient at x (0 = first stop, 1 = last; clamped).
func (s Stops) At(x float64) RGB {
	switch len(s) {
	case 0:
		return RGB{}
	case 1:
		return ToRGB(s[0])
	}
	x = Clamp01(x) * float64(len(s)-1)
	i := int(x)
	if i >= len(s)-1 {
		return ToRGB(s[len(s)-1])
	}
	return blend(ToRGB(s[i]), ToRGB(s[i+1]), x-float64(i))
}

// Loop is the gradient at x, going there and back (0 → 1 → 0 every 2), so a
// phase that grows forever never jumps from the last colour to the first.
func (s Stops) Loop(x float64) RGB {
	x = math.Mod(math.Abs(x), 2)
	if x > 1 {
		x = 2 - x
	}
	return s.At(x)
}

// Gradient paints each column of text with stops, as one gradient across the
// widest line; phase shifts it (it loops, see Stops.Loop) so it can drift
// with a clock. Text may hold several lines and wide characters but no
// escape sequences. Spaces stay unpainted. Only the foreground is set.
func Gradient(text string, stops Stops, phase float64) string {
	return Shimmer(text, stops, phase, -1)
}

// Shimmer is Gradient plus a soft, slanted glint centred at sweep (0 = left
// edge of the text, 1 = right edge; outside −0.25…1.25 there is none). Drive
// sweep with Sweep(clock, …): the glint brightens each cell smoothly, never
// faster than MaxHz.
func Shimmer(text string, stops Stops, phase, sweep float64) string {
	lines := strings.Split(text, "\n")
	width := 0
	for _, l := range lines {
		width = max(width, ansi.StringWidth(l))
	}
	span := float64(max(width-1, 1))
	var b strings.Builder
	b.Grow(len(text) * 8)
	for y, l := range lines {
		if y > 0 {
			b.WriteByte('\n')
		}
		var pen RGB
		open := false
		x := 0
		for _, g := range graphemes(l) {
			if g.text == " " {
				if open {
					b.WriteString("\x1b[m")
					open = false
				}
				b.WriteByte(' ')
				x++
				continue
			}
			u := float64(x) / span
			c := stops.Loop(u*0.5 + phase)
			if sweep > -0.5 {
				// The glint leans: lower lines are reached a little later.
				d := (u - sweep + 0.04*float64(y)) / 0.15
				c = blend(c, white, 0.5*math.Exp(-d*d))
			}
			if !open || c != pen {
				b.WriteString(fgSGR(c))
				pen, open = c, true
			}
			b.WriteString(g.text)
			x += g.width
		}
		if open {
			b.WriteString("\x1b[m")
		}
	}
	return b.String()
}

// fgSGR is the escape sequence that sets c as the foreground.
func fgSGR(c RGB) string {
	var buf [24]byte
	s := append(buf[:0], "\x1b[38;2;"...)
	s = strconv.AppendUint(s, uint64(c.R), 10)
	s = append(s, ';')
	s = strconv.AppendUint(s, uint64(c.G), 10)
	s = append(s, ';')
	s = strconv.AppendUint(s, uint64(c.B), 10)
	s = append(s, 'm')
	return string(s)
}

type grapheme struct {
	text  string
	width int
}

// graphemes splits plain text (escape sequences are dropped) into cells.
func graphemes(s string) []grapheme {
	var out []grapheme
	var state byte
	for len(s) > 0 {
		seq, w, n, ns := ansi.DecodeSequence(s, state, nil)
		state = ns
		s = s[n:]
		if w > 0 {
			out = append(out, grapheme{seq, w})
		}
	}
	return out
}
