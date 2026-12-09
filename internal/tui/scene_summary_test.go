package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Contrast, flash and fit checks of the
// summary scene, every persona.

import (
	"errors"
	"fmt"
	"testing"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// withPersona is the sample report with another persona.
func withPersona(id string) stats.Report {
	r := sampleReport()
	r.Persona.ID = id
	return r
}

var allPersonas = []string{
	stats.PersonaNightOwl, stats.PersonaEarlyBird, stats.PersonaWeekendWarrior,
	stats.PersonaStreakMachine, stats.PersonaCodeSurgeon, stats.PersonaSteadyShipper,
}

func TestSummarySceneKeepsTextReadable(t *testing.T) {
	t.Parallel()
	vs := []sceneVariant{
		{"saved", "summary", sampleReport(), func(m *Model) { m.saved = "/home/me/gitstories-2026.svg" }},
		{"failed", "summary", sampleReport(), func(m *Model) { m.saveErr = errors.New("permission denied") }},
		{"one", "summary", oneCommit(), nil},
	}
	for _, p := range allPersonas {
		vs = append(vs, sceneVariant{p, "summary", withPersona(p), nil})
	}
	checkSceneContrast(t, "summary", vs)
}

func TestSummarySceneDoesNotFlash(t *testing.T) {
	t.Parallel()
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		for _, sz := range [][2]int{{80, 24}, {120, 40}} {
			for _, p := range []string{stats.PersonaNightOwl, stats.PersonaEarlyBird} {
				sub(t, fmt.Sprintf("%s/%dx%d/%s", thName, sz[0], sz[1], p), func(t *testing.T) {
					worst := checkSceneFlash(t, sceneVariant{p, "summary", withPersona(p), nil}, kv, sz[0], sz[1], 7)
					t.Logf("summary %s %v: worst %d swings/s", p, sz, worst)
				})
			}
		}
	}
}

func TestSummarySceneFitsEverySize(t *testing.T) { checkSceneFits(t, "summary") }
func TestSummarySceneStatic(t *testing.T)        { checkSceneStatic(t, "summary", sampleReport()) }
func TestSummarySceneDeterministic(t *testing.T) { checkSceneDeterministic(t, "summary") }

// TestSummaryHuesFollowPersona: the foil is in the persona's own hues, all
// from the theme's palette, and two personas never share a foil.
func TestSummaryHuesFollowPersona(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	p := th.Palette
	first := map[string]fx.RGB{
		stats.PersonaNightOwl: p.Blue, stats.PersonaEarlyBird: p.Orange, stats.PersonaWeekendWarrior: p.Magenta,
		stats.PersonaStreakMachine: p.Red, stats.PersonaCodeSurgeon: p.Cyan, stats.PersonaSteadyShipper: p.Green,
	}
	seen := map[[4]fx.RGB]string{}
	for _, id := range append(allPersonas, "someone_new") {
		m := sceneModel(withPersona(id), th, Options{}, 120, 40)
		i := storyIndex(t, m, "summary")
		c := m.canvasFor(i, 1)
		h := holoHues(c)
		want, ok := first[id]
		if !ok {
			want = p.Green // an unknown persona is shown as a steady shipper
		}
		if h[0] != want {
			t.Errorf("%s: foil starts with %v, want %v", id, h[0], want)
		}
		if other, dup := seen[h]; dup && ok {
			t.Errorf("%s and %s share a foil", id, other)
		}
		seen[h] = id
		if mo := holoMotif(c, 120, 40, holoColors(c)); mo.Color != want {
			t.Errorf("%s: motif colour %v", id, mo.Color)
		}
	}
}

// TestSummaryConfettiOnce: the confetti bursts as the card comes in and
// then rests: the settled card shows it at any clock, in the margins.
func TestSummaryConfettiOnce(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 120, 40)
	i := storyIndex(t, m, "summary")
	m.enter(i)
	marks := func(pos, clock float64) int {
		c := m.canvasFor(i, pos)
		c.clock = clock
		cv := fx.NewCanvas(120, 40, m.base())
		paintHolo(c, cv, holoColors(c))
		n := 0
		for y := range 40 {
			for x := range 120 {
				if mk := cv.MarkAt(x, y); mk.Rune != 0 && mk.Alpha > 0.2 {
					n++
				}
			}
		}
		return n
	}
	if n := marks(0, 0); n != 0 {
		t.Errorf("confetti before the card comes in: %d", n)
	}
	for _, clock := range []float64{0, 9.5, 300} {
		if n := marks(1, clock); n < 20 {
			t.Errorf("clock %v: only %d pieces of confetti on the settled card", clock, n)
		}
	}
}

func BenchmarkSceneSummary(b *testing.B)         { benchScene(b, "summary", 1) }
func BenchmarkSceneSummaryConfetti(b *testing.B) { benchScene(b, "summary", 0.5) }
