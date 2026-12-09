package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
)

// The built-in themes: a full palette (so every story's scene runs) for
// everyone without an Omarchy theme. They are Catppuccin (MIT licence,
// https://catppuccin.com): Mocha for dark, Latte for light, with the light
// text colours deepened until each reads at 4.5:1 or more on the
// background, also after a 256-colour terminal rounds them. They own the
// whole screen (Theme.Fill), so they look the same on any terminal.

// Theme choices, as --theme and GITSTORIES_THEME spell them.
const (
	ThemeAuto  = "auto"  // Omarchy, else a built-in theme, else ANSI (see PickTheme)
	ThemeANSI  = "ansi"  // the terminal's 16 colours, no scenes
	ThemeDark  = "dark"  // the built-in dark theme, always
	ThemeLight = "light" // the built-in light theme, always
)

// ThemeChoices lists the valid choices, in the order help shows them.
var ThemeChoices = []string{ThemeAuto, ThemeANSI, ThemeDark, ThemeLight}

// ParseThemeChoice reads a --theme or GITSTORIES_THEME value (any case,
// spaces around ignored); "" is auto.
func ParseThemeChoice(s string) (string, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return ThemeAuto, true
	}
	for _, c := range ThemeChoices {
		if s == c {
			return c, true
		}
	}
	return "", false
}

// PickTheme is the theme the stories start with for a choice, and, for
// auto, the light theme to switch to when the terminal says its background
// is light (Options.LightTheme; nil = never switch).
//
// auto is the Omarchy theme when there is one; else the built-in dark
// theme (light on a light terminal) when the terminal shows 256 colours or
// more (rich), NO_COLOR is unset and things move (motion is not Off); else
// the ANSI theme, exactly as before the built-in themes existed. getenv is
// os.Getenv outside tests.
func PickTheme(choice string, getenv func(string) string, motion Motion, rich bool) (Theme, *Theme) {
	switch choice {
	case ThemeANSI:
		return ANSITheme(), nil
	case ThemeDark:
		return DarkTheme(), nil
	case ThemeLight:
		return LightTheme(), nil
	}
	if th, ok := OmarchyTheme(getenv); ok {
		return th, nil
	}
	if rich && getenv("NO_COLOR") == "" && motion != MotionOff {
		light := LightTheme()
		return DarkTheme(), &light
	}
	return ANSITheme(), nil
}

// presetSpec is a built-in theme in hex.
type presetSpec struct {
	name                                       string
	bg, text, muted, accent, number, good, bad string
	heat                                       [4]string // levels 1–4; level 0 is muted
	red, orange, yellow, green, cyan, blue     string    // the palette (scenes)
	magenta, palAccent                         string
}

// darkSpec is Catppuccin Mocha: base, text, subtext0 (muted), mauve
// (accent), pink (numbers), green, red; the palette is Mocha's terminal
// colours (teal as cyan, pink as magenta) with mauve as its accent.
var darkSpec = presetSpec{
	name: ThemeDark,
	bg:   "#1e1e2e", text: "#cdd6f4", muted: "#a6adc8",
	accent: "#cba6f7", number: "#f5c2e7", good: "#a6e3a1", bad: "#f38ba8",
	// From the background to green, starting at 3:1 so the quietest day
	// still reads, in steps that look even (3, 4.6, 7.1, 11:1).
	heat: [4]string{"#56705e", "#6d9171", "#87b787", "#a6e3a1"},
	red:  "#f38ba8", orange: "#fab387", yellow: "#f9e2af", green: "#a6e3a1",
	cyan: "#94e2d5", blue: "#89b4fa", magenta: "#f5c2e7", palAccent: "#cba6f7",
}

// lightSpec is Catppuccin Latte. Its base, text, subtext1 (muted) and red
// read well as they are; mauve, pink and green are deepened for text, and
// green further for the calendar so its four shades stay apart. The
// palette keeps Latte's own bright colours: scenes are kept off the text
// by the spotlight rule.
var lightSpec = presetSpec{
	name: ThemeLight,
	bg:   "#eff1f5", text: "#4c4f69", muted: "#5c5f77",
	accent: "#872efa", number: "#bf2b97", good: "#2f6b22", bad: "#d20f39",
	// From the background to a deep green (3, 4.2, 5.8, 7.3:1).
	heat: [4]string{"#70946b", "#517e4a", "#34692b", "#1f5a14"},
	red:  "#d20f39", orange: "#fe640b", yellow: "#df8e1d", green: "#40a02b",
	cyan: "#179299", blue: "#1e66f5", magenta: "#ea76cb", palAccent: "#8839ef",
}

func (s presetSpec) theme() Theme {
	c := func(h string) color.Color { return fx.ToRGB(lipgloss.Color(h)) }
	th := Theme{
		Name:       s.name,
		Text:       c(s.text),
		Muted:      c(s.muted),
		Accent:     c(s.accent),
		Number:     c(s.number),
		Good:       c(s.good),
		Bad:        c(s.bad),
		Background: c(s.bg),
		Fill:       true,
	}
	th.Heat[0] = th.Muted
	for i, h := range s.heat {
		th.Heat[i+1] = c(h)
	}
	rgb := func(h string) fx.RGB { return fx.ToRGB(c(h)) }
	th.Palette = &fx.Palette{
		Base: rgb(s.bg), Fg: rgb(s.text),
		Red: rgb(s.red), Orange: rgb(s.orange), Yellow: rgb(s.yellow), Green: rgb(s.green),
		Cyan: rgb(s.cyan), Blue: rgb(s.blue), Magenta: rgb(s.magenta), Accent: rgb(s.palAccent),
	}
	return th
}

// DarkTheme is the built-in dark theme (Catppuccin Mocha).
func DarkTheme() Theme { return darkSpec.theme() }

// LightTheme is the built-in light theme (Catppuccin Latte, deepened).
func LightTheme() Theme { return lightSpec.theme() }

// isLight says whether a terminal background is light: relative luminance
// over 0.5.
func isLight(c color.Color) bool { return c != nil && fx.Luminance(c) > 0.5 }
