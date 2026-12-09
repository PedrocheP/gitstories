package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Effects, transitions and fit with
// motion; the fit and static tests now run in parallel.

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// hexTheme is an Omarchy-like theme: exact colours and a known background.
var hexTheme = Theme{
	Name:       "omarchy",
	Text:       lipgloss.Color("#cdd6f4"),
	Muted:      lipgloss.Color("#6c7086"),
	Accent:     lipgloss.Color("#89b4fa"),
	Number:     lipgloss.Color("#f5c2e7"),
	Good:       lipgloss.Color("#a6e3a1"),
	Bad:        lipgloss.Color("#f38ba8"),
	Heat:       ansiHeat,
	Background: lipgloss.Color("#1e1e2e"),
}

// fxModel is a model on a terminal that allows every effect.
func fxModel(r stats.Report, opt Options, w, h int) Model {
	if opt.Root == "" {
		opt.Root = "~/Projects"
	}
	th := hexTheme
	opt.Theme = &th
	m := New(r, opt)
	nm, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	return sized(nm.(Model), w, h)
}

// frame sends one frame dt after the last one.
func frame(m Model, at time.Time) (Model, tea.Cmd) {
	nm, cmd := m.Update(frameMsg{gen: m.gen, at: at})
	return nm.(Model), cmd
}

// cells is the screen as plain runes, one slice per line (the sample report
// has no wide characters).
func cells(s string) [][]rune {
	var out [][]rune
	for l := range strings.SplitSeq(ansi.Strip(s), "\n") {
		out = append(out, []rune(l))
	}
	return out
}

// TestEffectsNeverHideContent: with every effect on, at any clock, each
// character of the plain screen is still there, in the same place.
func TestEffectsNeverHideContent(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		plain := sized(newTest(sampleReport(), Options{Static: true}), sz[0], sz[1])
		m := fxModel(sampleReport(), Options{}, sz[0], sz[1])
		m.pos = 1
		if !m.fxOn() {
			t.Fatalf("%v: effects should be on", sz)
		}
		want := cells(plain.Render())
		drawn := 0
		for _, clock := range []float64{0, 1.3, 7.77, 61.5} {
			m.clock = clock
			got := cells(m.Render())
			if len(got) != len(want) {
				t.Fatalf("%v: %d lines, want %d", sz, len(got), len(want))
			}
			for y := range want {
				for x, r := range want[y] {
					if r == ' ' {
						continue
					}
					if x >= len(got[y]) || got[y][x] != r {
						t.Fatalf("%v clock %v: %q at %d,%d is gone:\n%s", sz, clock, r, x, y, ansi.Strip(m.Render()))
					}
				}
				drawn += len(strings.TrimSpace(string(got[y]))) - len(strings.TrimSpace(string(want[y])))
			}
		}
		if drawn <= 0 {
			t.Errorf("%v: no background drawn", sz)
		}
	}
}

// TestMotionOffAndReducedAreStatic: Motion Off is the static look, byte for
// byte, even on a terminal that could show every effect; Reduced is too,
// once a story has settled.
func TestMotionOffAndReducedAreStatic(t *testing.T) {
	t.Parallel()
	for _, sz := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		static := sized(newTest(sampleReport(), Options{Static: true}), sz[0], sz[1])
		th := testTheme
		for _, motion := range []Motion{MotionOff, MotionReduced} {
			m := New(sampleReport(), Options{Root: "~/Projects", Theme: &th, Motion: motion})
			nm, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
			nm, _ = nm.(Model).Update(tea.BackgroundColorMsg{Color: lipgloss.Color("#000000")})
			m = sized(nm.(Model), sz[0], sz[1])
			for i := range m.Len() {
				m.enter(i)
				static.enter(i)
				m.pos = 1
				m.clock = 12.5
				if got, want := m.Render(), static.Render(); got != want {
					t.Fatalf("motion %d %v story %d differs from the static look", motion, sz, i)
				}
			}
			// No transition either.
			m.enter(0)
			nm, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
			if nm.(Model).trans.active {
				t.Errorf("motion %d plays a transition", motion)
			}
		}
	}
}

// TestEffectsNeedRoomAndColours: under 80×24, below 256 colours (NO_COLOR
// included) or with an unknown background, the screen is the plain one.
func TestEffectsNeedRoomAndColours(t *testing.T) {
	plain := func(w, h int) string {
		th := hexTheme
		m := New(sampleReport(), Options{Root: "~/Projects", Theme: &th, Static: true})
		return sized(m, w, h).Render()
	}
	for _, tc := range []struct {
		name string
		w, h int
		prof colorprofile.Profile
	}{
		{"narrow", 79, 30, colorprofile.TrueColor},
		{"short", 120, 23, colorprofile.TrueColor},
		{"16 colours", 120, 40, colorprofile.ANSI},
		{"NO_COLOR", 120, 40, colorprofile.ASCII},
		{"not a terminal", 120, 40, colorprofile.NoTTY},
	} {
		m := fxModel(sampleReport(), Options{}, tc.w, tc.h)
		nm, _ := m.Update(tea.ColorProfileMsg{Profile: tc.prof})
		m = nm.(Model)
		m.pos, m.clock = 1, 3.3
		if m.fxOn() {
			t.Errorf("%s: effects on", tc.name)
		}
		if got := m.Render(); got != plain(tc.w, tc.h) {
			t.Errorf("%s: not the plain look", tc.name)
		}
		if m.frameEvery() != 0 {
			t.Errorf("%s: still ticking once settled", tc.name)
		}
	}
	// The ANSI theme has no background colour: until the terminal tells
	// its own, there is no background (a guess could glare on a light one).
	m := sized(newTest(sampleReport(), Options{}), 120, 40)
	nm, _ := m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	m = nm.(Model)
	m.pos = 1
	before := m.Render()
	if strings.Contains(before, "38;2;") {
		t.Error("background drawn without knowing the terminal's background")
	}
	nm, _ = m.Update(tea.BackgroundColorMsg{Color: lipgloss.Color("#000000")})
	if nm.(Model).Render() == before {
		t.Error("no background once the terminal said its colour")
	}
}

func TestEffectsAreDeterministic(t *testing.T) {
	a := fxModel(sampleReport(), Options{}, 120, 40)
	b := fxModel(sampleReport(), Options{}, 120, 40)
	a.pos, b.pos, a.clock, b.clock = 1, 1, 4.2, 4.2
	if a.Render() != b.Render() {
		t.Fatal("same state, different frames")
	}
	b.clock = 4.25
	if a.Render() == b.Render() {
		t.Fatal("the background does not move with the clock")
	}
}

// TestFitsEverySizeWithMotion is TestFitsEverySize with every effect on,
// at several clocks and in the middle of transitions.
func TestFitsEverySizeWithMotion(t *testing.T) {
	t.Parallel()
	reports := map[string]stats.Report{
		"sample": sampleReport(), "one": oneCommit(), "wide": wideReport(), "weird": weirdReport(), "empty": {Year: 2026},
	}
	sizes := [][2]int{{60, 20}, {80, 24}, {100, 30}, {132, 43}, {300, 100}, {79, 24}, {80, 23}, {20, 5}}
	for name, r := range reports {
		for _, sz := range sizes {
			m := fxModel(r, Options{}, sz[0], sz[1])
			for i := range m.Len() {
				for _, p := range []float64{0, 1} {
					for _, tr := range []float64{-1, 0.5} {
						mi := m
						if tr >= 0 && i > 0 {
							mi.enter(i - 1)
							mi.pos = 1
							nm, _ := mi.goTo(i)
							mi = nm.(Model)
							mi.trans.elapsed = tr * fx.TransitionTime
						} else {
							mi.enter(i)
						}
						mi.pos, mi.clock = p, 3.7+float64(i)
						checkFits(t, mi, name, sz, i, p)
					}
				}
			}
		}
	}
}

func checkFits(t *testing.T, m Model, name string, sz [2]int, i int, p float64) {
	t.Helper()
	lines := strings.Split(m.Render(), "\n")
	if len(lines) != sz[1] {
		t.Fatalf("%s %v story %d t=%v: %d lines", name, sz, i, p, len(lines))
	}
	for n, l := range lines {
		if w := lipgloss.Width(l); w > sz[0] {
			t.Fatalf("%s %v story %d t=%v line %d is %d wide: %q", name, sz, i, p, n, w, ansi.Strip(l))
		}
	}
}

// TestFrameRates: 60 fps while something animates, 30 while only the
// background moves, none when nothing moves.
func TestFrameRates(t *testing.T) {
	m := fxModel(sampleReport(), Options{}, 120, 40)
	if got := m.frameEvery(); got != time.Second/fps {
		t.Errorf("animating intro: %v", got)
	}
	m.pos = 1
	if got := m.frameEvery(); got != time.Second/ambientFPS {
		t.Errorf("settled intro with a background: %v", got)
	}
	m.enter(1)
	m.pos = 1
	if got := m.frameEvery(); got != 0 {
		t.Errorf("settled commits story without a background: %v", got)
	}
	off := fxModel(sampleReport(), Options{Motion: MotionOff}, 120, 40)
	if off.pos != 1 || off.frameEvery() != 0 {
		t.Errorf("motion off: pos %v, every %v", off.pos, off.frameEvery())
	}
	red := fxModel(sampleReport(), Options{Motion: MotionReduced}, 120, 40)
	if red.pos != 0 || red.frameEvery() != time.Second/fps {
		t.Error("reduced motion must still animate the story")
	}
	red.pos = 1
	if red.frameEvery() != 0 {
		t.Error("reduced motion must stop once the story settled")
	}
}

// TestClockKeepsRunning: after the story settles, the ambient clock still
// moves the intro's background.
func TestClockKeepsRunning(t *testing.T) {
	m := fxModel(sampleReport(), Options{}, 120, 40)
	at := time.Unix(100, 0)
	var cmd tea.Cmd
	for i := range 4 * fps {
		m, cmd = frame(m, at.Add(time.Duration(i)*time.Second/fps))
	}
	if m.pos != 1 {
		t.Fatalf("story did not settle: %v", m.pos)
	}
	if cmd == nil {
		t.Fatal("frames stopped although the background moves")
	}
	if m.clock < 3.9 || m.clock > 4 {
		t.Errorf("clock = %v after 4 s", m.clock)
	}
	// A frame that comes very late moves the clock by 0.1 s at most.
	c := m.clock
	m, _ = frame(m, at.Add(time.Hour))
	if m.clock-c > 0.1+1e-9 {
		t.Errorf("late frame jumped the clock by %v", m.clock-c)
	}
}

// TestTransitions: moving between stories plays a ~350 ms transition that a
// key press cuts short, and ends on the new story's own screen.
func TestTransitions(t *testing.T) {
	m := fxModel(sampleReport(), Options{}, 120, 40)
	m.pos = 1
	nm, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m = nm.(Model)
	if !m.trans.active || m.trans.dir != fx.Forward || m.Index() != 1 || cmd == nil {
		t.Fatalf("no transition: %+v index %d", m.trans.active, m.Index())
	}
	from := m.trans.from
	at := time.Unix(0, 0)
	m, _ = frame(m, at) // the first frame only starts the clock
	if got := m.Render(); got == from {
		t.Error("transition at its start should already show the new progress bar")
	}
	frames := 0
	for m.trans.active {
		frames++
		m, _ = frame(m, at.Add(time.Duration(frames)*time.Second/fps))
		if frames > fps {
			t.Fatal("transition never ends")
		}
	}
	if frames < 18 || frames > 24 {
		t.Errorf("transition took %d frames, want about 21 (350 ms)", frames)
	}
	// Back, and a key in the middle jumps to the end.
	nm, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
	m = nm.(Model)
	if !m.trans.active || m.trans.dir != fx.Back {
		t.Fatal("no transition back")
	}
	m, _ = frame(m, at)
	m, _ = frame(m, at.Add(100*time.Millisecond))
	mid := m.Render()
	nm, _ = m.Update(tea.KeyPressMsg{Code: 'x', Text: "x"})
	m = nm.(Model)
	if m.trans.active || m.Render() == mid || m.Index() != 0 {
		t.Error("a key press should end the transition")
	}
	if got, want := m.Render(), m.screen(); got != want {
		t.Error("after the transition the screen is not the story's own")
	}
}

func TestAutoplayWithTransitions(t *testing.T) {
	m := fxModel(sampleReport(), Options{Autoplay: true, AutoplayEvery: 50 * time.Millisecond}, 120, 40)
	at := time.Unix(0, 0)
	for i := range 20 * fps {
		var cmd tea.Cmd
		m, cmd = frame(m, at.Add(time.Duration(i)*time.Second/fps))
		if m.quitting {
			if m.Index() != m.Len()-1 {
				t.Fatalf("quit on story %d", m.Index())
			}
			return
		}
		if cmd == nil {
			t.Fatal("autoplay stopped ticking")
		}
	}
	t.Fatal("autoplay never ended")
}

// BenchmarkFrame is one full 200×60 frame with every effect at once: the
// intro with its background and shimmer, in the middle of a transition.
func BenchmarkFrame(b *testing.B) {
	m := fxModel(sampleReport(), Options{}, 200, 60)
	m.enter(1)
	m.pos = 1
	nm, _ := m.goTo(0)
	m = nm.(Model)
	m.pos, m.clock, m.trans.elapsed = 1, 5.5, fx.TransitionTime/2
	if !m.trans.active {
		b.Fatal("no transition")
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}

// BenchmarkFrameAmbient is the steady state: the settled intro with its
// living background (what runs at 30 fps).
func BenchmarkFrameAmbient(b *testing.B) {
	m := fxModel(sampleReport(), Options{}, 200, 60)
	m.pos, m.clock = 1, 5.5
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}
