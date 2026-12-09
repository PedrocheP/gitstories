package fx

import (
	"image/color"
	"math"
)

// Palette is a theme's own colours: the raw material of scenes. Every field
// is an exact colour. Scenes pick 4–6 colours from it (and blends or hue
// shifts of them), so each story gets its own hue family that still looks
// native to the theme.
type Palette struct {
	Base, Fg                                        RGB // the screen's background and text
	Red, Orange, Yellow, Green, Cyan, Blue, Magenta RGB
	Accent                                          RGB
}

// Dark says whether the theme is dark (its background darker than its text).
func (p Palette) Dark() bool { return Luminance(p.Base) < Luminance(p.Fg) }

// linear is the sRGB transfer curve as a table: 8-bit channel → linear light.
var linear = func() (t [256]float64) {
	for i := range t {
		v := float64(i) / 255
		if v <= 0.04045 {
			t[i] = v / 12.92
		} else {
			t[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return t
}()

// Luminance is the WCAG relative luminance of c (0 = black, 1 = white).
func Luminance(c color.Color) float64 { return lum(ToRGB(c)) }

func lum(c RGB) float64 {
	return 0.2126*linear[c.R] + 0.7152*linear[c.G] + 0.0722*linear[c.B]
}

// LuminanceRGB is Luminance for an RGB, without boxing it in an interface.
func LuminanceRGB(c RGB) float64 { return lum(c) }

// ContrastRGB is Contrast for two RGB colours, without boxing them.
func ContrastRGB(a, b RGB) float64 { return contrastL(lum(a), lum(b)) }

// ContrastLum is the contrast ratio of two relative luminances (as
// Luminance gives them).
func ContrastLum(la, lb float64) float64 { return contrastL(la, lb) }

// Contrast is the WCAG contrast ratio of two colours, 1 (none) … 21.
func Contrast(a, b color.Color) float64 { return contrastL(Luminance(a), Luminance(b)) }

func contrastL(la, lb float64) float64 {
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// HSL is hue (degrees, 0…360), saturation and lightness (0…1).
type HSL struct{ H, S, L float64 }

// ToHSL converts a colour to HSL.
func ToHSL(c color.Color) HSL {
	v := ToRGB(c)
	r, g, b := float64(v.R)/255, float64(v.G)/255, float64(v.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	l := (hi + lo) / 2
	if hi == lo {
		return HSL{0, 0, l}
	}
	d := hi - lo
	s := d / (1 - math.Abs(2*l-1))
	var h float64
	switch hi {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return HSL{h, Clamp01(s), l}
}

// RGB converts back.
func (c HSL) RGB() RGB {
	h := math.Mod(c.H, 360)
	if h < 0 {
		h += 360
	}
	s, l := Clamp01(c.S), Clamp01(c.L)
	ch := (1 - math.Abs(2*l-1)) * s
	x := ch * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - ch/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g = ch, x
	case h < 120:
		r, g = x, ch
	case h < 180:
		g, b = ch, x
	case h < 240:
		g, b = x, ch
	case h < 300:
		r, b = x, ch
	default:
		r, b = ch, x
	}
	to8 := func(v float64) uint8 { return uint8(math.Round(Clamp01(v+m) * 255)) }
	return RGB{to8(r), to8(g), to8(b)}
}

// Shift turns c's hue by deg degrees, keeping its saturation and lightness:
// a theme's blue shifted by −30° is an indigo in the same "voice".
func Shift(c color.Color, deg float64) RGB {
	h := ToHSL(c)
	h.H += deg
	return h.RGB()
}

// Tone moves c's lightness by dl (−1…1) and scales its saturation by sat
// (1 = keep): Tone(c, -0.3, 1.1) is a deeper, richer c.
func Tone(c color.Color, dl, sat float64) RGB {
	h := ToHSL(c)
	h.L = Clamp01(h.L + dl)
	h.S = Clamp01(h.S * sat)
	return h.RGB()
}
