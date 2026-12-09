package tui

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Omarchy-like themes for scenes, as colors.toml would give them.
var (
	// darkKV is Tokyo-Night-like; every text colour passes 4.5:1.
	darkKV = map[string]string{
		"background": "#1a1b26", "foreground": "#c0caf5", "muted": "#9aa5ce", "accent": "#7aa2f7",
		"red": "#f7768e", "green": "#9ece6a", "yellow": "#e0af68", "blue": "#7aa2f7",
		"magenta": "#bb9af7", "cyan": "#7dcfff", "orange": "#ff9e64",
	}
	// lightKV is Rose-Pine-Dawn-like, deepened so every text colour passes.
	lightKV = map[string]string{
		"background": "#faf4ed", "foreground": "#464261", "muted": "#5f5b75", "accent": "#286983",
		"red": "#a3405a", "green": "#2a6f63", "yellow": "#c07a1a", "blue": "#286983",
		"magenta": "#7a4f9a", "cyan": "#2f7f8a",
	}
	// dimKV is the owner's kind of theme: a muted grey the theme itself
	// gives only about 2:1, which no background can fix (the scene must
	// only never make it worse).
	dimKV = map[string]string{
		"background": "#101315", "foreground": "#cacccc", "muted": "#4b4e55", "accent": "#798186",
		"red": "#f38ba8", "green": "#a6e3a1", "yellow": "#f9e2af", "blue": "#89b4fa",
		"magenta": "#f5c2e7", "cyan": "#94e2d5", "orange": "#f6b6ab",
	}
)

func kvTheme(t testing.TB, kv map[string]string) Theme {
	t.Helper()
	th, ok := themeFromOmarchy(kv)
	if !ok || th.Palette == nil {
		t.Fatal("theme without a palette")
	}
	return th
}

func sceneModel(r stats.Report, th Theme, opt Options, w, h int) Model {
	opt.Root = "~/Projects"
	opt.Theme = &th
	m := New(r, opt)
	nm, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	return sized(nm.(Model), w, h)
}

func storyIndex(t testing.TB, m Model, id string) int {
	t.Helper()
	for i, s := range m.stories {
		if s.id == id {
			return i
		}
	}
	t.Fatalf("no story %q", id)
	return -1
}

// withPeak is the sample report with its peak hour moved (dawn, day, dusk
// or night sky).
func withPeak(h int) stats.Report {
	r := sampleReport()
	r.Rhythm.PeakHour = h
	return r
}

var sceneSizes = [][2]int{{80, 24}, {120, 40}, {200, 60}}

// isBlock says whether a glyph is a big block shape (headline digits, bars,
// calendar squares), held to the large-text / graphics ratio.
func isBlock(s string) bool {
	return s != "" && strings.ContainsAny(s, "█▀▄▌▐▉▊▋▍▎▏")
}

// TestScenesKeepTextReadable measures the spotlight rule on the real
// stories: for every scene × clock × size × theme, every content cell's
// glyph colour against the composed background of its own cell and of
// every cell around it (4 columns, 2 rows) is at least 4.5:1 (3:1 for
// block glyphs). A colour the theme itself gives less than that on its
// own background (a dim muted grey, calendar shades) is held to what the
// theme gives, against its own cell and the 2 columns / 1 row around it.
func TestScenesKeepTextReadable(t *testing.T) {
	themes := map[string]map[string]string{"dark": darkKV, "light": lightKV, "dim": dimKV}
	type variant struct {
		id string
		r  stats.Report
	}
	variants := []variant{{"streak", sampleReport()}}
	for _, h := range []int{6, 12, 19, 22} {
		variants = append(variants, variant{"rhythm", withPeak(h)})
	}
	long := sampleReport()
	long.LongestStreak = stats.Streak{Days: 45, Start: "2026-03-01", End: "2026-04-14"}
	variants = append(variants, variant{"streak", long})

	minSeen := math.Inf(1)
	for name, kv := range themes {
		th := kvTheme(t, kv)
		base := fx.ToRGB(th.Background)
		if name != "dim" {
			for _, c := range []fx.RGB{fx.ToRGB(th.Text), fx.ToRGB(th.Muted), fx.ToRGB(th.Accent), fx.ToRGB(th.Number), fx.ToRGB(th.Good), fx.ToRGB(th.Bad)} {
				if r := fx.Contrast(c, base); r < fx.MinContrast {
					t.Fatalf("%s: test theme colour %v has only %.2f:1 on its background", name, c, r)
				}
			}
		}
		for _, sz := range sceneSizes {
			w, h := sz[0], sz[1]
			for _, v := range variants {
				m := sceneModel(v.r, th, Options{}, w, h)
				i := storyIndex(t, m, v.id)
				m.enter(i)
				if m.sceneFor(i) == nil {
					t.Fatalf("%s %v: no scene for %s", name, sz, v.id)
				}
				for _, pos := range []float64{0.35, 1} {
					for _, clock := range []float64{0, 1.7, 13.3} {
						m.pos, m.clock = pos, clock
						out := m.Render()
						plain, _ := m.layout(m.stories[i], m.canvasFor(i, pos))
						where := fmt.Sprintf("%s %v %s peak %d t=%v clock %v", name, sz, v.id, v.r.Rhythm.PeakHour, pos, clock)
						minSeen = min(minSeen, checkContrast(t, where, out, plain, w, h, fx.ToRGB(th.Text), base))
					}
				}
			}
		}
	}
	t.Logf("lowest contrast of rule-meeting text against any nearby cell: %.2f:1", minSeen)
}

// checkContrast measures one frame; it returns the lowest ratio seen for
// text that meets the rule on the plain background.
func checkContrast(t *testing.T, where, out, plain string, w, h int, text, base fx.RGB) float64 {
	t.Helper()
	got := fx.Inspect(out, w, h, text, base)
	want := fx.Inspect(plain, w, h, text, base)
	if ansi.Strip(out) == ansi.Strip(plain) {
		t.Fatalf("%s: no scene drawn", where)
	}
	lowest := math.Inf(1)
	painted := 0
	for i, l := range want {
		if !l.Solid {
			if got[i].Bg != base {
				painted++
			}
			continue
		}
		g := got[i]
		if g.Text != l.Text || g.Fg != l.Fg || g.Bg != l.Bg {
			t.Fatalf("%s: content cell %d,%d changed: %+v → %+v", where, i%w, i/w, l, g)
		}
		if l.Text == "" || l.Text == " " {
			continue
		}
		rule := fx.MinContrast
		if isBlock(l.Text) {
			rule = fx.MinContrastLarge
		}
		need, rx, ry := rule, 4, 2
		if own := fx.Contrast(l.Fg, l.Bg); own < rule {
			need, rx, ry = own, 2, 1 // the theme's own: never worse
		}
		x, y := i%w, i/w
		for dy := -ry; dy <= ry; dy++ {
			for dx := -rx; dx <= rx; dx++ {
				xx, yy := x+dx, y+dy
				if xx < 0 || yy < 0 || xx >= w || yy >= h {
					continue
				}
				j := yy*w + xx
				n := got[j]
				cols := []fx.RGB{n.Bg}
				if !want[j].Solid && n.Text != " " && n.Text != "" {
					cols = append(cols, n.Fg) // a half block or a mark: its glyph shows
				}
				if dx == 0 && dy == 0 {
					cols = []fx.RGB{n.Bg}
				}
				for _, c := range cols {
					r := fx.Contrast(l.Fg, c)
					if r < need-0.01 {
						t.Fatalf("%s: %q at %d,%d (%v) has %.2f:1 against %v at %d,%d, needs %.2f",
							where, l.Text, x, y, l.Fg, r, c, xx, yy, need)
					}
					if need == rule {
						lowest = min(lowest, r)
					}
				}
			}
		}
	}
	if painted < w*h/10 {
		t.Errorf("%s: only %d scene cells: too timid", where, painted)
	}
	return lowest
}

// TestScenesOffAndReducedAreStatic: with a scene theme, Motion Off and a
// settled Reduced story are the static look, byte for byte.
func TestScenesOffAndReducedAreStatic(t *testing.T) {
	th := kvTheme(t, darkKV)
	for _, sz := range sceneSizes {
		static := sceneModel(sampleReport(), th, Options{Static: true}, sz[0], sz[1])
		red := sceneModel(sampleReport(), th, Options{Motion: MotionReduced}, sz[0], sz[1])
		full := sceneModel(sampleReport(), th, Options{}, sz[0], sz[1])
		for i := range static.Len() {
			static.enter(i)
			red.enter(i)
			red.pos, red.clock = 1, 9.1
			if red.Render() != static.Render() {
				t.Fatalf("%v story %d: reduced differs from static", sz, i)
			}
			if red.sceneFor(i) != nil || static.sceneFor(i) != nil {
				t.Fatalf("%v: scenes on without full motion", sz)
			}
			full.enter(i)
			full.pos = 1
			if full.stories[i].scene != nil && full.Render() == static.Render() {
				t.Fatalf("%v story %d: full motion shows no scene", sz, i)
			}
		}
	}
}

// TestScenesNeedPaletteAndRoom: no palette (ANSI, a theme missing a
// colour), under 80×24 or under 256 colours: no scene.
func TestScenesNeedPaletteAndRoom(t *testing.T) {
	kv := map[string]string{}
	for k, v := range darkKV {
		kv[k] = v
	}
	delete(kv, "cyan")
	if th, ok := themeFromOmarchy(kv); !ok || th.Palette != nil {
		t.Fatal("a theme without cyan must load, without a palette")
	}
	th := kvTheme(t, darkKV)
	if p := th.Palette; p.Orange != fx.ToRGB(lipglossHex("#ff9e64")) || p.Cyan != fx.ToRGB(lipglossHex("#7dcfff")) {
		t.Errorf("palette %+v", p)
	}
	for _, sz := range [][2]int{{79, 30}, {120, 23}} {
		m := sceneModel(sampleReport(), th, Options{}, sz[0], sz[1])
		if m.scenesOn() {
			t.Errorf("%v: scenes on", sz)
		}
	}
	m := sceneModel(sampleReport(), th, Options{}, 120, 40)
	nm, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	if nm.(Model).scenesOn() {
		t.Error("scenes with 16 colours")
	}
}

func lipglossHex(s string) fx.RGB {
	var r, g, b uint8
	fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b)
	return fx.RGB{R: r, G: g, B: b}
}

func TestScenesAreDeterministic(t *testing.T) {
	th := kvTheme(t, darkKV)
	for _, id := range []string{"streak", "rhythm"} {
		a := sceneModel(sampleReport(), th, Options{}, 120, 40)
		b := sceneModel(sampleReport(), th, Options{}, 120, 40)
		i := storyIndex(t, a, id)
		a.enter(i)
		b.enter(i)
		a.pos, b.pos, a.clock, b.clock = 1, 1, 4.2, 4.2
		if a.Render() != b.Render() {
			t.Fatalf("%s: same state, different frames", id)
		}
		b.clock = 4.7
		if a.Render() == b.Render() {
			t.Fatalf("%s: the scene does not move with the clock", id)
		}
		if a.frameEvery() != time.Second/ambientFPS {
			t.Errorf("%s: a settled scene must keep ticking at %d fps", id, ambientFPS)
		}
	}
}

// TestScenesFitEverySize: the two scenes with full motion, every report,
// every size (from too small to huge), several clocks, settling and in the
// middle of their transitions: never a line too long, always h lines.
func TestScenesFitEverySize(t *testing.T) {
	reports := map[string]stats.Report{
		"sample": sampleReport(), "one": oneCommit(), "wide": wideReport(), "weird": weirdReport(),
		"night": withPeak(23), "dawn": withPeak(5),
	}
	sizes := [][2]int{{60, 20}, {80, 24}, {100, 30}, {120, 40}, {132, 43}, {200, 60}, {300, 100}, {79, 24}, {80, 23}, {20, 5}}
	for _, kv := range []map[string]string{darkKV, lightKV} {
		th := kvTheme(t, kv)
		for name, r := range reports {
			for _, sz := range sizes {
				m := sceneModel(r, th, Options{}, sz[0], sz[1])
				for i := range m.Len() {
					if id := m.stories[i].id; id != "streak" && id != "rhythm" {
						continue
					}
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
						}
					}
				}
			}
		}
	}
}

// TestStreakToRhythmMorph: the fire hands over to the sky with a morph
// from the fire's heart (orange, low in the middle) to the sun, that lasts
// 350–500 ms, can be cut short by any key and ends on exactly the rhythm
// story's own screen. Going back plays it the other way round.
func TestStreakToRhythmMorph(t *testing.T) {
	th := kvTheme(t, darkKV)
	for _, peak := range []int{6, 12, 19, 22} {
		m := sceneModel(withPeak(peak), th, Options{}, 120, 40)
		si := storyIndex(t, m, "streak")
		m.enter(si)
		m.pos, m.clock = 1, 3
		nm, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
		m = nm.(Model)
		l := m.trans.link
		if !m.trans.active || l.Kind != fx.KindMorph || m.stories[m.idx].id != "rhythm" {
			t.Fatalf("peak %d: transition %v to %s", peak, l.Kind, m.stories[m.idx].id)
		}
		if l.From.Color != th.Palette.Orange || l.From.X != 60 || l.From.Y < 40 {
			t.Errorf("peak %d: the morph does not start at the fire: %+v", peak, l.From)
		}
		c := m.canvasFor(m.idx, 1)
		if want := skyColors(c)[3]; l.To.Color != want {
			t.Errorf("peak %d: the morph does not end on the sun's colour: %v, want %v", peak, l.To.Color, want)
		}
		if d := l.Duration(); d < 0.35 || d > 0.5 {
			t.Errorf("duration %v", d)
		}
		at := time.Unix(0, 0)
		m, _ = frame(m, at)
		frames := 0
		var mid string
		for m.trans.active {
			frames++
			m, _ = frame(m, at.Add(time.Duration(frames)*time.Second/fps))
			if frames == 12 {
				mid = m.Render()
			}
			if frames > 2*fps {
				t.Fatal("never ends")
			}
		}
		if frames < 24 || frames > 30 {
			t.Errorf("took %d frames, want about 27 (450 ms)", frames)
		}
		if mid == m.Render() {
			t.Error("no in-between frame")
		}
		if got, want := m.Render(), m.screen(); got != want {
			t.Error("did not end on the incoming screen")
		}
		// Back, cut short by a key.
		nm, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
		m = nm.(Model)
		if m.trans.link.Kind != fx.KindMorph || m.trans.link.To.Color != th.Palette.Orange {
			t.Errorf("back: %+v", m.trans.link)
		}
		m, _ = frame(m, at)
		m, _ = frame(m, at.Add(150*time.Millisecond))
		nm, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
		m = nm.(Model)
		if m.trans.active || m.Render() != m.screen() || m.stories[m.idx].id != "streak" {
			t.Error("a key must end the transition on the incoming screen")
		}
	}
}

// TestScenesDoNotFlash samples what the user sees of each scene at 60 fps
// and counts, per half cell, luminance swings of 10 % or more: at most
// 2·MaxHz in any second (no more than three flashes a second).
func TestScenesDoNotFlash(t *testing.T) {
	const fps = 60.0
	secs := 2.0
	if testing.Short() {
		secs = 1.5
	}
	th := kvTheme(t, darkKV)
	for _, v := range []struct {
		id   string
		peak int
	}{{"streak", 22}, {"rhythm", 12}, {"rhythm", 23}, {"rhythm", 19}} {
		for _, sz := range [][2]int{{80, 24}, {120, 40}} {
			w, h := sz[0], sz[1]
			m := sceneModel(withPeak(v.peak), th, Options{}, w, h)
			m.enter(storyIndex(t, m, v.id))
			n := int(secs * fps)
			series := make([][]float64, 2*w*h)
			for f := range n {
				// The story settles while we watch: its entry animation
				// counts too.
				m.pos, m.clock = math.Min(1, float64(f)/fps/0.8), 5+float64(f)/fps
				looks := fx.Inspect(m.Render(), w, h, fx.ToRGB(th.Text), fx.ToRGB(th.Background))
				for i, l := range looks {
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
			for _, s := range series {
				worst = max(worst, fx.Swings(s, fps))
			}
			t.Logf("%s peak %d %v: worst %d swings/s", v.id, v.peak, sz, worst)
			if worst > 2*fx.MaxHz {
				t.Errorf("%s peak %d %v: %d swings in a second", v.id, v.peak, sz, worst)
			}
		}
	}
}

// BenchmarkSceneFrame is one full 200×60 frame with the most work at once:
// the rhythm sky coming in through the morph from the fire, mid-way.
func BenchmarkSceneFrame(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "streak"))
	m.pos, m.clock = 1, 5.5
	nm, _ := m.goTo(m.idx + 1)
	m = nm.(Model)
	m.pos, m.trans.elapsed = 0.5, m.trans.link.Duration()/2
	m = m.withHold() // as Update does on every frame (once per story)
	if !m.trans.active || m.trans.link.Kind != fx.KindMorph || m.hold.s == "" {
		b.Fatal("no morph")
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}

// BenchmarkSceneAmbient is a settled scene (the fire) at 200×60: what runs
// at 30 fps while the user reads.
func BenchmarkSceneAmbient(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "streak"))
	m.pos, m.clock = 1, 5.5
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}
