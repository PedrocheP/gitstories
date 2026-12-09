package tui

import (
	"fmt"
	"math"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/i18n"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Tests of the built-in themes (preset.go): their colours, their scenes on
// every story, the full-screen fill and the switch to light.

var presets = map[string]func() Theme{ThemeDark: DarkTheme, ThemeLight: LightTheme}

// textRoles are the colours text is written in.
func textRoles(th Theme) map[string]fx.RGB {
	return map[string]fx.RGB{
		"text": fx.ToRGB(th.Text), "muted": fx.ToRGB(th.Muted), "accent": fx.ToRGB(th.Accent),
		"number": fx.ToRGB(th.Number), "good": fx.ToRGB(th.Good), "bad": fx.ToRGB(th.Bad),
	}
}

// TestPresetColours: every text colour reads at 4.5:1 or more on the
// background, also once a 256-colour terminal has rounded both; the
// calendar ramp goes from the background to green, each step further
// (so "fuller and greener means more commits" stays true), the quietest at
// 3:1 or more; the palette colours are all different.
func TestPresetColours(t *testing.T) {
	for name, mk := range presets {
		th := mk()
		if th.Name != name || !th.Fill || th.BoldTop || th.Palette == nil || th.Background == nil {
			t.Fatalf("%s: %+v", name, th)
		}
		bg := fx.ToRGB(th.Background)
		q := func(c fx.RGB) fx.RGB { return fx.ToRGB(colorprofile.ANSI256.Convert(c)) }
		for role, c := range textRoles(th) {
			r, r256 := fx.Contrast(c, bg), fx.Contrast(q(c), q(bg))
			t.Logf("%s %-6s %s %.2f:1 (256 colours: %.2f:1)", name, role, c.Hex(), r, r256)
			if r < fx.MinContrast || r256 < fx.MinContrast {
				t.Errorf("%s: %s %s has %.2f:1 (%.2f:1 in 256 colours) on %s", name, role, c.Hex(), r, r256, bg.Hex())
			}
		}
		if th.Heat[0] != th.Muted {
			t.Errorf("%s: no-commit days are not muted", name)
		}
		green := fx.ToRGB(th.Heat[4])
		if h := fx.ToHSL(green).H; h < 90 || h > 150 {
			t.Errorf("%s: top calendar level %s is not green (hue %.0f)", name, green.Hex(), h)
		}
		prevC, prevD := 0.0, math.Inf(1)
		for lv := 1; lv <= 4; lv++ {
			c := fx.ToRGB(th.Heat[lv])
			con, d := fx.Contrast(c, bg), dist(c, green)
			t.Logf("%s heat %d %s %.2f:1", name, lv, c.Hex(), con)
			if con <= prevC || (lv > 1 && d >= prevD) || con < fx.MinContrastLarge {
				t.Errorf("%s: heat level %d %s (%.2f:1) does not step towards green", name, lv, c.Hex(), con)
			}
			prevC, prevD = con, d
		}
		p := th.Palette
		if p.Base != bg || p.Fg != fx.ToRGB(th.Text) {
			t.Errorf("%s: palette base/fg differ from the theme", name)
		}
		cols := map[string]fx.RGB{"red": p.Red, "orange": p.Orange, "yellow": p.Yellow, "green": p.Green,
			"cyan": p.Cyan, "blue": p.Blue, "magenta": p.Magenta, "accent": p.Accent}
		for a, ca := range cols {
			if fx.Contrast(ca, bg) < 1.5 {
				t.Errorf("%s: palette %s %s is too close to the background", name, a, ca.Hex())
			}
			for b, cb := range cols {
				if a < b && (dist(ca, cb) < 48 || hueGap(ca, cb) < 12) {
					t.Errorf("%s: palette %s %s and %s %s are too alike", name, a, ca.Hex(), b, cb.Hex())
				}
			}
		}
	}
	// The calendar's legend reads "fuller and greener means more commits".
	for _, s := range []string{i18n.EN.Stories.Commits.CalendarWhy, i18n.EN.Stories.Rhythm.GridWhy} {
		if !strings.Contains(s, "greener means more") {
			t.Errorf("legend wording changed, check it against the ramp: %q", s)
		}
	}
}

func dist(a, b fx.RGB) float64 {
	dr, dg, db := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

func hueGap(a, b fx.RGB) float64 {
	d := math.Abs(fx.ToHSL(a).H - fx.ToHSL(b).H)
	return min(d, 360-d)
}

// TestPickTheme: auto is Omarchy when there is one, else the built-in dark
// theme (with light to switch to) when the terminal has 256+ colours,
// NO_COLOR is unset and motion is on; else exactly the ANSI theme. A
// choice of ansi, dark or light always wins.
func TestPickTheme(t *testing.T) {
	none := t.TempDir()
	omarchy := t.TempDir()
	write(t, filepath.Join(omarchy, ".local/state/omarchy/current/theme/colors.toml"),
		"foreground = \"#cacccc\"\nbackground = \"#101315\"\ngreen = \"#a6e3a1\"\n")
	env := func(home string, kv ...string) func(string) string {
		return func(k string) string {
			if k == "HOME" {
				return home
			}
			for i := 0; i+1 < len(kv); i += 2 {
				if kv[i] == k {
					return kv[i+1]
				}
			}
			return ""
		}
	}
	for _, tc := range []struct {
		choice    string
		env       func(string) string
		motion    Motion
		rich      bool
		want      string
		withLight bool
	}{
		{ThemeAuto, env(none), MotionFull, true, "dark", true},
		{ThemeAuto, env(none), MotionReduced, true, "dark", true},
		{ThemeAuto, env(none), MotionOff, true, "ansi", false},
		{ThemeAuto, env(none), MotionFull, false, "ansi", false},
		{ThemeAuto, env(none, "NO_COLOR", "1"), MotionFull, true, "ansi", false},
		{ThemeAuto, env(omarchy), MotionFull, true, "omarchy", false},
		{ThemeAuto, env(omarchy), MotionOff, false, "omarchy", false},
		{ThemeANSI, env(omarchy), MotionFull, true, "ansi", false},
		{ThemeANSI, env(none), MotionFull, true, "ansi", false},
		{ThemeDark, env(omarchy, "NO_COLOR", "1"), MotionOff, false, "dark", false},
		{ThemeLight, env(none), MotionFull, true, "light", false},
	} {
		th, light := PickTheme(tc.choice, tc.env, tc.motion, tc.rich)
		if th.Name != tc.want || (light != nil) != tc.withLight {
			t.Errorf("%+v: %s, light %v", tc, th.Name, light != nil)
		}
		if light != nil && light.Name != ThemeLight {
			t.Errorf("%+v: switches to %s", tc, light.Name)
		}
		if tc.want == "ansi" && !reflect.DeepEqual(th, ANSITheme()) {
			t.Errorf("%+v: not exactly the ANSI theme", tc)
		}
	}
	for in, want := range map[string]string{"": "auto", " Dark ": "dark", "LIGHT": "light", "ansi": "ansi", "auto": "auto"} {
		if got, ok := ParseThemeChoice(in); !ok || got != want {
			t.Errorf("%q: %q %v", in, got, ok)
		}
	}
	for _, in := range []string{"omarchy", "catppuccin", "dark2", "-", "16"} {
		if _, ok := ParseThemeChoice(in); ok {
			t.Errorf("%q accepted", in)
		}
	}
}

// presetModel is a model with a built-in theme on a true-colour terminal.
func presetModel(r stats.Report, th Theme, opt Options, w, h int) Model {
	opt.Root = "~/Projects"
	opt.Theme = &th
	m := New(r, opt)
	nm, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	return sized(nm.(Model), w, h)
}

// presetVariant is one story drawn from one report.
type presetVariant struct {
	id, name string
	r        stats.Report
}

// presetVariants: every story of the sample report, plus every sky of the
// rhythm story, every persona's stage and one more summary card (its hues
// follow the persona too; the other cards are the same shapes).
func presetVariants(t *testing.T) []presetVariant {
	m := New(sampleReport(), Options{})
	if m.Len() != 11 {
		t.Fatalf("the sample report has %d stories, want 11", m.Len())
	}
	var vs []presetVariant
	for _, s := range m.stories {
		vs = append(vs, presetVariant{s.id, "sample", sampleReport()})
	}
	for _, h := range []int{6, 19, 23} {
		vs = append(vs, presetVariant{"rhythm", fmt.Sprintf("peak %d", h), withPeak(h)})
	}
	for _, p := range waveBPersonas[1:] {
		vs = append(vs, presetVariant{"persona", p, waveBWithPersona(p)})
	}
	vs = append(vs, presetVariant{"summary", stats.PersonaWeekendWarrior, waveBWithPersona(stats.PersonaWeekendWarrior)})
	return vs
}

// TestPresetScenesKeepTextReadable is the scenes' contrast test (see
// TestScenesKeepTextReadable) for the built-in themes, on all 11 stories:
// every text cell keeps 4.5:1 (3:1 for block glyphs) against its own cell
// and every cell around it, at three sizes, several points of the entry
// and several clocks. With these themes no text colour is below the rule,
// so none is let off.
func TestPresetScenesKeepTextReadable(t *testing.T) {
	t.Parallel()
	vs := presetVariants(t)
	for name, mk := range presets {
		for _, sz := range sceneSizes {
			t.Run(fmt.Sprintf("%s/%dx%d", name, sz[0], sz[1]), func(t *testing.T) {
				t.Parallel()
				th := mk()
				w, h := sz[0], sz[1]
				base := fx.ToRGB(th.Background)
				lowest := math.Inf(1)
				for _, v := range vs {
					m := presetModel(v.r, th, Options{}, w, h)
					i := storyIndex(t, m, v.id)
					m.enter(i)
					if m.sceneFor(i) == nil {
						t.Fatalf("no scene for %s", v.id)
					}
					for _, pos := range []float64{0.15, 0.4, 1} {
						for _, clock := range []float64{0, 1.7, 13.3, 47.9} {
							m.pos, m.clock = pos, clock
							m = m.withHold()
							out := m.Render()
							plain, _ := m.layout(m.stories[i], m.canvasFor(i, pos))
							where := fmt.Sprintf("%s %v %s/%s t=%v clock %v", name, sz, v.id, v.name, pos, clock)
							lowest = min(lowest, checkContrast(t, where, out, plain, w, h, fx.ToRGB(th.Text), base))
							for j, l := range fx.Inspect(plain, w, h, fx.ToRGB(th.Text), base) {
								if l.Solid && l.Text != " " && l.Text != "" && fx.Contrast(l.Fg, l.Bg) < fx.MinContrastLarge {
									t.Fatalf("%s: %q at %d,%d has only %.2f:1 on the plain screen", where, l.Text, j%w, j/w, fx.Contrast(l.Fg, l.Bg))
								}
							}
						}
					}
				}
				t.Logf("lowest contrast of text against any nearby cell: %.2f:1", lowest)
			})
		}
	}
}

// TestPresetScenesDoNotFlash: every story's scene, with both built-in
// themes, while it comes in and settles: no half cell swings in luminance
// more than 2·MaxHz times a second.
func TestPresetScenesDoNotFlash(t *testing.T) {
	t.Parallel()
	const fps = 60.0
	secs := 1.5
	if testing.Short() {
		secs = 1.1
	}
	for name, mk := range presets {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			th := mk()
			w, h := 80, 24
			text, base := fx.ToRGB(th.Text), fx.ToRGB(th.Background)
			ids := New(sampleReport(), Options{}).stories
			for _, st := range ids {
				m := presetModel(sampleReport(), th, Options{}, w, h)
				m.enter(storyIndex(t, m, st.id))
				n := int(secs * fps)
				series := make([][]float64, 2*w*h)
				isText := make([]bool, w*h)
				for f := range n {
					m.pos, m.clock = math.Min(1, float64(f)/fps/0.9), 3+float64(f)/fps
					m = m.withHold()
					plain, _ := m.layout(m.stories[m.idx], m.canvasFor(m.idx, m.pos))
					for i, l := range fx.Inspect(plain, w, h, text, base) {
						isText[i] = isText[i] || l.Solid
					}
					for i, l := range fx.Inspect(m.Render(), w, h, text, base) {
						top, bot := fx.Luminance(l.Bg), fx.Luminance(l.Bg)
						switch l.Text {
						case "▀":
							top = fx.Luminance(l.Fg)
						case " ", "":
						default:
							top = 0.8*top + 0.2*fx.Luminance(l.Fg)
							bot = top
						}
						series[2*i] = append(series[2*i], top)
						series[2*i+1] = append(series[2*i+1], bot)
					}
				}
				worst := 0
				for i, s := range series {
					if !isText[i/2] {
						worst = max(worst, fx.Swings(s, fps))
					}
				}
				if worst > 2*fx.MaxHz {
					t.Errorf("%s %s: %d swings in a second", name, st.id, worst)
				}
			}
		})
	}
}

// TestPresetScenesFit: both built-in themes, every story, from too small
// to huge, settling and settled, alone and in the middle of the transition
// into it: the screen, and what View shows, is exactly w×h.
func TestPresetScenesFit(t *testing.T) {
	t.Parallel()
	sizes := [][2]int{{60, 20}, {80, 24}, {79, 24}, {200, 60}, {20, 5}}
	reports := map[string]stats.Report{"sample": sampleReport(), "wide": wideReport()}
	for name, mk := range presets {
		for rname, r := range reports {
			t.Run(name+"/"+rname, func(t *testing.T) {
				t.Parallel()
				presetFits(t, mk(), r, sizes)
			})
		}
	}
}

func presetFits(t *testing.T, th Theme, r stats.Report, sizes [][2]int) {
	t.Helper()
	name := th.Name
	for _, sz := range sizes {
		m := presetModel(r, th, Options{}, sz[0], sz[1])
		for i := range m.Len() {
			for _, p := range []float64{0, 1} {
				for _, tr := range []float64{-1, 0.5} {
					mi := m
					if tr >= 0 && i > 0 {
						mi.enter(i - 1)
						mi.pos = 1
						nm, _ := mi.goTo(i)
						mi = nm.(Model)
						mi.trans.elapsed = tr * mi.trans.link.Duration()
					} else {
						mi.enter(i)
					}
					mi.pos, mi.clock = p, 2.9+float64(i)
					checkFits(t, mi, name, sz, i, p)
					lines := strings.Split(mi.shown(), "\n")
					if len(lines) != sz[1] {
						t.Fatalf("%s %v story %d: shown has %d lines", name, sz, i, len(lines))
					}
					for n, l := range lines {
						if lw := lipgloss.Width(l); lw != sz[0] {
							t.Fatalf("%s %v story %d line %d: shown is %d wide", name, sz, i, n, lw)
						}
					}
				}
			}
		}
	}
}

// TestPresetFillsEveryCell: what View shows with a built-in theme sets
// the background (and a foreground) of every cell itself, so two terminals
// with opposite colours show the same screen; and every cell shows what
// the composed screen shows on the theme's own background: same glyph,
// same colours. Also mid-transition and on the "too small" screen.
func TestPresetFillsEveryCell(t *testing.T) {
	t.Parallel()
	for name, mk := range presets {
		th := mk()
		text, base := fx.ToRGB(th.Text), fx.ToRGB(th.Background)
		check := func(m Model, where string) {
			t.Helper()
			w, h := m.w, m.h
			shown := m.shown()
			want := fx.Inspect(m.Render(), w, h, text, base)
			black := fx.Inspect(shown, w, h, fx.RGB{}, fx.RGB{})
			white := fx.Inspect(shown, w, h, fx.RGB{R: 255, G: 255, B: 255}, fx.RGB{R: 255, G: 255, B: 255})
			for i := range want {
				if black[i] != white[i] {
					t.Fatalf("%s %s: cell %d,%d follows the terminal: %+v / %+v", name, where, i%w, i/w, black[i], white[i])
				}
				if g := black[i]; g.Text != want[i].Text || g.Fg != want[i].Fg || g.Bg != want[i].Bg {
					t.Fatalf("%s %s: cell %d,%d %+v, want %+v", name, where, i%w, i/w, g, want[i])
				}
			}
		}
		for _, sz := range [][2]int{{80, 24}, {120, 40}} {
			m := presetModel(sampleReport(), th, Options{}, sz[0], sz[1])
			for i := range m.Len() {
				m.enter(i)
				m.pos, m.clock = 1, 3.3
				check(m, fmt.Sprintf("%v %s", sz, m.stories[i].id))
				m.pos = 0.4
				check(m.withHold(), fmt.Sprintf("%v %s entering", sz, m.stories[i].id))
			}
			m.enter(2)
			m.pos = 1
			nm, _ := m.goTo(3)
			m = nm.(Model)
			m.trans.elapsed = m.trans.link.Duration() / 2
			check(m, fmt.Sprintf("%v transition", sz))
		}
		// Static (--no-motion with a forced theme) and too small.
		check(presetModel(sampleReport(), th, Options{Static: true}, 100, 30), "static")
		check(presetModel(sampleReport(), th, Options{}, 40, 10), "too small")
	}
}

// TestNoPresetLeavesScreensAlone: without a built-in theme (ANSI, nil, an
// Omarchy-like theme) View shows Render byte for byte, the theme is set
// from the start and the background is asked exactly as before.
func TestNoPresetLeavesScreensAlone(t *testing.T) {
	for _, opt := range []Options{{}, {Static: true}, {Motion: MotionReduced}} {
		m := sized(New(sampleReport(), opt), 120, 40)
		if !m.themeSet || m.shown() != m.Render() || m.View().Content != m.Render() {
			t.Fatalf("%+v: view differs from the screen", opt)
		}
		if got, want := m.Init() != nil, opt.Motion == MotionFull && !opt.Static; got != want {
			t.Errorf("%+v: asks for the background: %v", opt, got)
		}
	}
	th := kvTheme(t, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 120, 40)
	if m.shown() != m.Render() || m.Init() != nil {
		t.Fatal("an Omarchy theme must not be filled nor ask for the background")
	}
}

// autoModel is the model for --theme auto on a rich terminal: dark, with
// light to switch to.
func autoModel(w, h int) Model {
	dark, light := DarkTheme(), LightTheme()
	m := New(sampleReport(), Options{Root: "~/Projects", Theme: &dark, LightTheme: &light})
	nm, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	return sized(nm.(Model), w, h)
}

// TestPresetSwitchesToLight: with auto, the terminal is asked for its
// background; nothing is shown or animated until it answers; a light
// answer switches to the light theme, a dark one keeps dark, and the
// story, its progress and the clock carry on through a switch.
func TestPresetSwitchesToLight(t *testing.T) {
	m := autoModel(120, 40)
	if m.Init() == nil {
		t.Fatal("auto must ask the terminal for its background")
	}
	at := time.Unix(100, 0)
	m, _ = frame(m, at)
	m, _ = frame(m, at.Add(50*time.Millisecond))
	if m.shown() != "" || m.View().Content != "" {
		t.Fatal("drew before the theme was known")
	}
	if m.clock != 0 || m.pos != 0 || m.frameEvery() == 0 {
		t.Fatalf("moved while waiting: clock %v pos %v", m.clock, m.pos)
	}
	nm, _ := m.Update(tea.BackgroundColorMsg{Color: lipgloss.Color("#ffffff")})
	m = nm.(Model)
	if m.th.Name != ThemeLight || !m.themeSet {
		t.Fatalf("white terminal: %s", m.th.Name)
	}
	if looks := fx.Inspect(m.shown(), 120, 40, fx.RGB{}, fx.RGB{}); looks[0].Bg != fx.ToRGB(LightTheme().Background) {
		t.Fatalf("not drawn in the light theme: %+v", looks[0])
	}
	// The intro plays from its start, once.
	m, _ = frame(m, at.Add(60*time.Millisecond))
	m, _ = frame(m, at.Add(80*time.Millisecond))
	if m.idx != 0 || m.clock <= 0 || m.clock > 0.05 || m.pos <= 0 {
		t.Fatalf("intro did not start cleanly: idx %d clock %v pos %v", m.idx, m.clock, m.pos)
	}
	// A later answer (a terminal that follows the system theme) switches
	// back, without restarting anything.
	idx, pos, clock := m.idx, m.pos, m.clock
	m = m.withHold()
	nm, _ = m.Update(tea.BackgroundColorMsg{Color: lipgloss.Color("#101010")})
	m = nm.(Model)
	if m.th.Name != ThemeDark || m.idx != idx || m.pos != pos || m.clock != clock {
		t.Fatalf("switch back: %s idx %d pos %v clock %v", m.th.Name, m.idx, m.pos, m.clock)
	}
	if want, _ := m.layout(m.stories[m.idx], m.canvasFor(m.idx, 1)); m.hold.s == "" || m.hold.s != want {
		t.Fatal("the held screen (the scene's card) keeps the light theme")
	}

	// Dark terminal: stays dark.
	m = autoModel(120, 40)
	nm, _ = m.Update(tea.BackgroundColorMsg{Color: lipgloss.Color("#1e1e2e")})
	if m = nm.(Model); m.th.Name != ThemeDark || !m.themeSet {
		t.Fatalf("dark terminal: %s", m.th.Name)
	}

	// No answer: dark after themeWait, and the clock starts from there.
	m = autoModel(120, 40)
	m, _ = frame(m, at)
	m, _ = frame(m, at.Add(themeWait-time.Millisecond))
	if m.themeSet {
		t.Fatal("stopped waiting too early")
	}
	m, _ = frame(m, at.Add(themeWait))
	if !m.themeSet || m.th.Name != ThemeDark || m.shown() == "" || m.clock != 0 {
		t.Fatalf("after the wait: set %v %s clock %v", m.themeSet, m.th.Name, m.clock)
	}
	m, _ = frame(m, at.Add(themeWait+20*time.Millisecond))
	if m.clock <= 0 || m.clock > 0.03 {
		t.Fatalf("clock jumped: %v", m.clock)
	}

	// q works while waiting.
	m = autoModel(120, 40)
	if _, cmd := m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"}); cmd == nil {
		t.Fatal("q does nothing while waiting")
	}
}

// presetBench is the heaviest frame (the morph from the fire into the sky,
// mid-way) at 200×60 with the dark built-in theme.
func presetBench(b *testing.B, shown bool) {
	m := presetModel(sampleReport(), DarkTheme(), Options{}, 200, 60)
	m.enter(storyIndex(b, m, "streak"))
	m.pos, m.clock = 1, 5.5
	nm, _ := m.goTo(m.idx + 1)
	m = nm.(Model)
	m.pos, m.trans.elapsed = 0.5, m.trans.link.Duration()/2
	m = m.withHold()
	b.ReportAllocs()
	for b.Loop() {
		if shown {
			_ = m.shown()
		} else {
			_ = m.Render()
		}
	}
}

// BenchmarkPresetFrame is the frame without the fill pass; compare with
// BenchmarkPresetFrameShown for what the fill costs.
func BenchmarkPresetFrame(b *testing.B)      { presetBench(b, false) }
func BenchmarkPresetFrameShown(b *testing.B) { presetBench(b, true) }

// BenchmarkPresetAmbient(Shown): a settled scene (the fire) at 200×60.
func BenchmarkPresetAmbient(b *testing.B)      { presetAmbient(b, false) }
func BenchmarkPresetAmbientShown(b *testing.B) { presetAmbient(b, true) }

// BenchmarkPresetFillPass is the fill pass alone, on the settled fire and
// on the morph mid-way, at 200×60.
func BenchmarkPresetFillPass(b *testing.B) {
	th := DarkTheme()
	m := presetModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "streak"))
	m.pos, m.clock = 1, 5.5
	fire := m.Render()
	nm, _ := m.goTo(m.idx + 1)
	m = nm.(Model)
	m.pos, m.trans.elapsed = 0.5, m.trans.link.Duration()/2
	morph := m.withHold().Render()
	for name, s := range map[string]string{"fire": fire, "morph": morph} {
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(s)))
			b.ReportAllocs()
			for b.Loop() {
				_ = fx.Fill(s, 200, 60, th.Text, th.Background)
			}
		})
	}
}

func presetAmbient(b *testing.B, shown bool) {
	m := presetModel(sampleReport(), DarkTheme(), Options{}, 200, 60)
	m.enter(storyIndex(b, m, "streak"))
	m.pos, m.clock = 1, 5.5
	b.ReportAllocs()
	for b.Loop() {
		if shown {
			_ = m.shown()
		} else {
			_ = m.Render()
		}
	}
}
