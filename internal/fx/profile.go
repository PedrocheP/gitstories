package fx

import (
	"github.com/charmbracelet/colorprofile"
)

// Profile is how many colours the terminal shows. Bubble Tea reports it once
// at start (tea.ColorProfileMsg); convert it with FromColorProfile. NO_COLOR
// makes it NoColor.
type Profile int

const (
	NoColor   Profile = iota // no colour at all (NO_COLOR, dumb terminal, unknown)
	ANSI16                   // the 16 palette colours
	ANSI256                  // the 256-colour palette
	TrueColor                // 24-bit colour
)

// FromColorProfile converts what lipgloss / Bubble Tea detect. Unknown and
// "not a terminal" become NoColor, so effects stay off until a real answer.
func FromColorProfile(p colorprofile.Profile) Profile {
	switch p {
	case colorprofile.TrueColor:
		return TrueColor
	case colorprofile.ANSI256:
		return ANSI256
	case colorprofile.ANSI:
		return ANSI16
	default:
		return NoColor
	}
}

// Rich says whether there are enough colours (256 or more) for gradients,
// shimmer and backgrounds. Below that, effects use their solid fallback.
func (p Profile) Rich() bool { return p >= ANSI256 }

// String is for tests and debugging.
func (p Profile) String() string {
	switch p {
	case TrueColor:
		return "truecolor"
	case ANSI256:
		return "256"
	case ANSI16:
		return "16"
	default:
		return "none"
	}
}

// Gradient is the package Gradient when the profile is Rich; with 16 colours
// it paints text in the first stop only (a per-column ramp would jump between
// unrelated palette colours) and with no colour it returns text unchanged.
func (p Profile) Gradient(text string, stops Stops, phase float64) string {
	return p.Shimmer(text, stops, phase, -1)
}

// Shimmer is the package Shimmer with the same fallbacks as Gradient: no
// glint below 256 colours.
func (p Profile) Shimmer(text string, stops Stops, phase, sweep float64) string {
	switch {
	case p.Rich():
		return Shimmer(text, stops, phase, sweep)
	case p == ANSI16 && len(stops) > 0:
		return Shimmer(text, stops[:1], 0, -1)
	default:
		return text
	}
}
