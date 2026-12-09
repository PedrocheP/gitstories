package tui

import (
	"bufio"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
)

// Theme is the handful of colours the stories use. Every field is set.
type Theme struct {
	Name    string // "omarchy", "ansi", "dark" or "light", for tests and debugging
	Text    color.Color
	Muted   color.Color // hints, labels, empty calendar days
	Accent  color.Color // progress bar, highlights
	Number  color.Color // big numbers
	Good    color.Color
	Bad     color.Color
	Heat    [5]color.Color // calendar levels: 0 = no commits … 4 = most
	BoldTop bool           // ANSI has too few shades: make the top level bold

	// Background is the theme's background colour, which living backgrounds
	// fade into. nil = unknown (the ANSI theme): the terminal is asked.
	Background color.Color

	// Palette is the theme's own colours (red, green, yellow, blue…), the
	// raw material of the stories' bold scenes. nil = the theme has none
	// (the ANSI theme): no scenes, only the subtle backgrounds.
	Palette *fx.Palette

	// Fill says the theme owns the whole screen: every cell gets
	// Background (and Text where it sets no colour), so the stories look
	// the same whatever the terminal's own colours are. The built-in
	// themes (preset.go) do; Omarchy and ANSI follow the terminal.
	Fill bool
}

// ansiHeat is the calendar ramp of the ANSI theme: no commits is the terminal's
// grey, then four greens that get stronger. With only the 16 ANSI colours,
// levels 1 to 3 had the same green and just the glyph changed, which looked
// flat (and rough on Windows fonts). Fixed RGB greens are downsampled by
// lipgloss when the terminal has fewer colours.
var ansiHeat = [5]color.Color{
	lipgloss.Color("8"),
	lipgloss.Color("#1b7a34"),
	lipgloss.Color("#2ea043"),
	lipgloss.Color("#3fb950"),
	lipgloss.Color("#56d364"),
}

// ANSITheme uses the 16 terminal colours, so it follows whatever palette the
// terminal has (which on most setups already is the user's theme).
func ANSITheme() Theme {
	green := lipgloss.Color("2")
	return Theme{
		Name:    "ansi",
		Text:    lipgloss.NoColor{},
		Muted:   lipgloss.Color("8"),
		Accent:  lipgloss.Color("4"),
		Number:  lipgloss.Color("5"),
		Good:    green,
		Bad:     lipgloss.Color("1"),
		Heat:    ansiHeat,
		BoldTop: true,
	}
}

// LoadTheme returns the current Omarchy theme when there is one, else the
// ANSI theme. getenv is os.Getenv outside tests.
func LoadTheme(getenv func(string) string) Theme {
	if th, ok := OmarchyTheme(getenv); ok {
		return th
	}
	return ANSITheme()
}

// OmarchyTheme is the current Omarchy theme, if there is one.
func OmarchyTheme(getenv func(string) string) (Theme, bool) {
	for _, path := range omarchyThemeFiles(getenv) {
		if kv, err := readFlatTOML(path); err == nil {
			if th, ok := themeFromOmarchy(kv); ok {
				return th, true
			}
		}
	}
	return Theme{}, false
}

// omarchyThemeFiles lists where Omarchy keeps the active theme's colours:
// recent releases under $XDG_STATE_HOME, older ones under ~/.config. Older
// themes have no colors.toml, only alacritty.toml.
func omarchyThemeFiles(getenv func(string) string) []string {
	home := getenv("HOME")
	if home == "" {
		return nil
	}
	state := getenv("XDG_STATE_HOME")
	if state == "" {
		state = filepath.Join(home, ".local", "state")
	}
	config := getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	var out []string
	for _, dir := range []string{
		filepath.Join(state, "omarchy", "current", "theme"),
		filepath.Join(config, "omarchy", "current", "theme"),
	} {
		out = append(out, filepath.Join(dir, "colors.toml"), filepath.Join(dir, "alacritty.toml"))
	}
	return out
}

// readFlatTOML reads `key = "value"` lines, prefixing keys with the current
// [section] ("colors.normal.red"). Enough for theme files; no dependency.
func readFlatTOML(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	kv := map[string]string{}
	section := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(stripTOMLComment(sc.Text()))
		if line == "" {
			continue
		}
		if line[0] == '[' {
			section = strings.Trim(line, "[] ")
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		if section != "" {
			k = section + "." + k
		}
		kv[k] = v
	}
	return kv, sc.Err()
}

// stripTOMLComment removes a trailing `# comment` from one TOML line. A `#`
// only starts a comment outside a quoted string, so "#a6e3a1" keeps its hash.
// Basic strings ("...") honour backslash escapes; literal strings ('...') do
// not. Trailing whitespace before the comment is dropped too.
func stripTOMLComment(s string) string {
	var quote byte // 0 outside a string, else the opening quote
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == 0 && c == '#':
			return strings.TrimRight(s[:i], " \t\r")
		case quote == 0 && (c == '"' || c == '\''):
			quote = c
		case quote == '"' && c == '\\':
			i++ // skip the escaped character
		case quote != 0 && c == quote:
			quote = 0
		}
	}
	return strings.TrimRight(s, " \t\r")
}

// themeFromOmarchy maps colors.toml keys (or alacritty.toml's) to a Theme.
func themeFromOmarchy(kv map[string]string) (Theme, bool) {
	get := func(keys ...string) (color.Color, bool) {
		for _, k := range keys {
			if v, ok := kv[k]; ok && isHex(v) {
				return lipgloss.Color(normHex(v)), true
			}
		}
		return nil, false
	}
	fg, ok1 := get("foreground", "colors.primary.foreground")
	bg, ok2 := get("background", "colors.primary.background")
	green, ok3 := get("green", "colors.normal.green")
	if !ok1 || !ok2 || !ok3 {
		return Theme{}, false
	}
	or := func(fallback color.Color, keys ...string) color.Color {
		if c, ok := get(keys...); ok {
			return c
		}
		return fallback
	}
	blue := or(fg, "blue", "colors.normal.blue")
	magenta := or(fg, "magenta", "colors.normal.magenta")
	muted := or(lipgloss.Color("8"), "muted", "dark_foreground", "colors.bright.black")
	heat := lipgloss.Blend1D(5, bg, green)
	// Level 0 is "no commits": readable on the background, not invisible.
	th := Theme{
		Name:   "omarchy",
		Text:   fg,
		Muted:  muted,
		Accent: blue,
		Number: magenta,
		Good:   green,
		Bad:    or(fg, "red", "colors.normal.red"),
		Heat:   [5]color.Color{muted, heat[1], heat[2], heat[3], heat[4]},

		Background: bg,
	}
	// A theme's accent is often a quiet grey; only use it when it has colour.
	if a, ok := get("accent"); ok && saturated(a) {
		th.Accent = a
	}
	th.Palette = omarchyPalette(get, th)
	return th, true
}

// omarchyPalette is the theme's terminal colours for scenes, or nil when
// it lacks one of them (then the stories keep their subtle backgrounds).
// Orange is optional: without it, a blend of red and yellow.
func omarchyPalette(get func(keys ...string) (color.Color, bool), th Theme) *fx.Palette {
	var cs [5]color.Color
	for i, name := range []string{"red", "yellow", "cyan", "blue", "magenta"} {
		c, ok := get(name, "colors.normal."+name)
		if !ok {
			return nil
		}
		cs[i] = c
	}
	p := &fx.Palette{
		Base:    fx.ToRGB(th.Background),
		Fg:      fx.ToRGB(th.Text),
		Red:     fx.ToRGB(cs[0]),
		Yellow:  fx.ToRGB(cs[1]),
		Green:   fx.ToRGB(th.Good),
		Cyan:    fx.ToRGB(cs[2]),
		Blue:    fx.ToRGB(cs[3]),
		Magenta: fx.ToRGB(cs[4]),
		Accent:  fx.ToRGB(th.Accent),
	}
	p.Orange = fx.Blend(p.Red, p.Yellow, 0.5)
	if o, ok := get("orange"); ok {
		p.Orange = fx.ToRGB(o)
	}
	return p
}

func normHex(v string) string {
	if strings.HasPrefix(v, "0x") {
		return "#" + v[2:]
	}
	return v
}

func isHex(v string) bool {
	v = normHex(v)
	if len(v) != 7 || v[0] != '#' {
		return false
	}
	for _, c := range v[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", c) {
			return false
		}
	}
	return true
}

func saturated(c color.Color) bool {
	r, g, b, _ := c.RGBA()
	hi, lo := max(r, g, b), min(r, g, b)
	return hi > 0 && float64(hi-lo)/float64(hi) > 0.25
}
