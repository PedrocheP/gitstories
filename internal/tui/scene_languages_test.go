package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Contrast, flash and fit checks of the
// languages scene (and the helpers the projects scene shares).

import (
	"fmt"
	"math"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Tests of the wave-2C scenes: 6 Languages "liquid" and 7 Projects
// "orbit". They reuse the measuring helpers of scene_test.go.

// waveCThemes are the scene test themes by name.
var waveCThemes = map[string]map[string]string{"dark": darkKV, "light": lightKV, "dim": dimKV}

// waveCVariant is one story with one report.
type waveCVariant struct {
	name string
	id   string
	r    stats.Report
}

// langReport is the sample report with other languages.
func langReport(ls ...stats.Share) stats.Report {
	r := sampleReport()
	r.Languages = ls
	return r
}

// languageVariants are the languages story's edge cases: the sample, a
// single language, every language the palette has to share out, many
// more than the report would ever hold, a corrupt one-line language,
// languages without lines or percents, and strange names.
func languageVariants() []waveCVariant {
	var many []stats.Share
	for i := range 20 {
		many = append(many, stats.Share{Name: fmt.Sprintf("Lang%d", i), Lines: 1000 - 40*i, Percent: 5})
	}
	all := []stats.Share{
		{Name: "Go", Lines: 900, Percent: 30}, {Name: "Python", Lines: 600, Percent: 20},
		{Name: "TypeScript", Lines: 500, Percent: 16.7}, {Name: "JavaScript", Lines: 400, Percent: 13.3},
		{Name: "Lua", Lines: 300, Percent: 10}, {Name: "Markdown", Lines: 200, Percent: 6.7},
		{Name: "Other", Lines: 100, Percent: 3.3},
	}
	weird := sampleReport()
	weird.Languages = []stats.Share{{Name: "Go", Lines: 1, Percent: 0.04}}
	return []waveCVariant{
		{"sample", "languages", sampleReport()},
		{"one", "languages", langReport(stats.Share{Name: "Rust", Lines: 5000, Percent: 100})},
		{"blues", "languages", langReport(all...)},
		{"many", "languages", langReport(many...)},
		{"weird", "languages", weird},
		{"empty", "languages", langReport(stats.Share{Name: "Go"}, stats.Share{Name: "C"}, stats.Share{Name: "", Percent: math.NaN()})},
		{"names", "languages", langReport(stats.Share{Name: "日本語", Lines: 3, Percent: 75}, stats.Share{Name: strings.Repeat("x", 90), Lines: 1, Percent: 25})},
	}
}

// waveCContrast measures every variant at every size, theme, entry point
// and clock, as TestScenesKeepTextReadable does (one parallel subtest per
// theme and size); it logs the lowest ratio seen for text that meets the
// rule on its own background under the label.
func waveCContrast(t *testing.T, label string, variants []waveCVariant) {
	t.Helper()
	low := newLowestSeen(t, label)
	clocks := []float64{0, 1.7, 13.3, 47.9}
	if testing.Short() {
		clocks = clocks[:2]
	}
	for name, kv := range waveCThemes {
		th := kvTheme(t, kv)
		base := fx.ToRGB(th.Background)
		for _, sz := range sceneSizes {
			w, h := sz[0], sz[1]
			sub(t, fmt.Sprintf("%s/%dx%d", name, w, h), func(t *testing.T) {
				for _, v := range variants {
					m := sceneModel(v.r, th, Options{}, w, h)
					i := storyIndex(t, m, v.id)
					m.enter(i)
					if m.sceneFor(i) == nil {
						t.Fatalf("%s %v: no scene for %s", name, sz, v.id)
					}
					for _, pos := range []float64{0.35, 1} {
						for _, clock := range clocks {
							m.pos, m.clock = pos, clock
							out := m.Render()
							plain, _ := m.layout(m.stories[i], m.canvasFor(i, pos))
							where := fmt.Sprintf("%s %v %s/%s t=%v clock %v", name, sz, v.id, v.name, pos, clock)
							low.see(checkContrast(t, where, out, plain, w, h, fx.ToRGB(th.Text), base))
						}
					}
				}
			})
		}
	}
}

// waveCFlash watches a story come in and settle at 60 fps and returns the
// most luminance swings any half cell makes in a second.
func waveCFlash(t *testing.T, v waveCVariant, th Theme, w, h int) int {
	t.Helper()
	const fps = 60.0
	secs := 2.0
	if testing.Short() {
		secs = 1.5
	}
	m := sceneModel(v.r, th, Options{}, w, h)
	m.enter(storyIndex(t, m, v.id))
	n := int(secs * fps)
	series := newFlashSeries(w, h, n)
	for f := range n {
		m.pos, m.clock = math.Min(1, float64(f)/fps/0.8), 5+float64(f)/fps
		looks := fx.Inspect(m.Render(), w, h, fx.ToRGB(th.Text), fx.ToRGB(th.Background))
		series.add(looks)
	}
	worst, _ := series.worst(fps, nil)
	return worst
}

// waveCFits renders every variant with full motion at every size, settling
// and in the middle of the transition into it: never a line too long,
// always h lines.
func waveCFits(t *testing.T, variants []waveCVariant) {
	t.Helper()
	t.Parallel()
	sizes := [][2]int{{60, 20}, {80, 24}, {100, 30}, {120, 40}, {132, 43}, {200, 60}, {300, 100}, {79, 24}, {80, 23}, {20, 5}}
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		th := kvTheme(t, kv)
		for _, sz := range sizes {
			sub(t, fmt.Sprintf("%s/%dx%d", thName, sz[0], sz[1]), func(t *testing.T) {
				for _, v := range variants {
					m := sceneModel(v.r, th, Options{}, sz[0], sz[1])
					i := storyIndex(t, m, v.id)
					for _, p := range []float64{0, 0.4, 1} {
						for _, tr := range []float64{-1, 0.5} {
							mi := m
							if tr >= 0 {
								mi.enter(i - 1)
								mi.pos = 1
								nm, _ := mi.goTo(i)
								mi = nm.(Model)
								mi.trans.elapsed = tr * mi.trans.link.Duration()
							} else {
								mi.enter(i)
							}
							mi.pos, mi.clock = p, 2.9+float64(i)
							checkFits(t, mi, v.name, sz, i, p)
						}
					}
				}
			})
		}
	}
}

// waveCStatic: Motion Off and a settled Reduced story are the static look,
// byte for byte, for every variant; Full shows the scene.
func waveCStatic(t *testing.T, variants []waveCVariant) {
	t.Helper()
	t.Parallel()
	th := kvTheme(t, darkKV)
	for _, v := range variants {
		for _, sz := range sceneSizes {
			static := sceneModel(v.r, th, Options{Static: true}, sz[0], sz[1])
			red := sceneModel(v.r, th, Options{Motion: MotionReduced}, sz[0], sz[1])
			full := sceneModel(v.r, th, Options{}, sz[0], sz[1])
			i := storyIndex(t, static, v.id)
			static.enter(i)
			red.enter(i)
			red.pos, red.clock = 1, 9.1
			if red.Render() != static.Render() {
				t.Fatalf("%s %v: reduced differs from static", v.name, sz)
			}
			if red.sceneFor(i) != nil || static.sceneFor(i) != nil {
				t.Fatalf("%s %v: a scene without full motion", v.name, sz)
			}
			full.enter(i)
			full.pos, full.clock = 1, 9.1
			if full.Render() == static.Render() {
				t.Fatalf("%s %v: full motion shows no scene", v.name, sz)
			}
			// The words and numbers are the static ones.
			plain, _ := full.layout(full.stories[i], full.canvasFor(i, 1))
			if plain != static.Render() {
				t.Fatalf("%s %v: the story's own text changed with motion", v.name, sz)
			}
		}
	}
}

// waveCDeterministic: the same state draws the same frame; the clock moves
// the scene.
func waveCDeterministic(t *testing.T, variants []waveCVariant) {
	t.Helper()
	t.Parallel()
	th := kvTheme(t, darkKV)
	for _, v := range variants {
		a := sceneModel(v.r, th, Options{}, 120, 40)
		b := sceneModel(v.r, th, Options{}, 120, 40)
		i := storyIndex(t, a, v.id)
		a.enter(i)
		b.enter(i)
		a.pos, b.pos, a.clock, b.clock = 1, 1, 4.2, 4.2
		if a.Render() != b.Render() {
			t.Fatalf("%s/%s: same state, different frames", v.id, v.name)
		}
		b.clock = 5.2
		if a.Render() == b.Render() {
			t.Fatalf("%s/%s: the scene does not move with the clock", v.id, v.name)
		}
	}
}

func TestLanguagesSceneKeepsTextReadable(t *testing.T) {
	t.Parallel()
	waveCContrast(t, "liquid", languageVariants())
}

func TestLanguagesSceneDoesNotFlash(t *testing.T) {
	t.Parallel()
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		th := kvTheme(t, kv)
		for _, v := range languageVariants()[:3] {
			for _, sz := range [][2]int{{80, 24}, {120, 40}} {
				sub(t, fmt.Sprintf("%s/%s/%dx%d", thName, v.name, sz[0], sz[1]), func(t *testing.T) {
					worst := waveCFlash(t, v, th, sz[0], sz[1])
					t.Logf("liquid %s %v: worst %d swings/s", v.name, sz, worst)
					if worst > 2*fx.MaxHz {
						t.Errorf("liquid %s %v: %d swings in a second", v.name, sz, worst)
					}
				})
			}
		}
	}
}

func TestLanguagesSceneFitsEverySize(t *testing.T) { waveCFits(t, languageVariants()) }

func TestLanguagesSceneOffAndReducedAreStatic(t *testing.T) { waveCStatic(t, languageVariants()) }

func TestLanguagesSceneIsDeterministic(t *testing.T) { waveCDeterministic(t, languageVariants()) }

// TestLiquidBlobs: one blob per language (at most liquidMaxBlobs), bigger
// for a bigger share, in distinct colours from the theme, moving slowly.
func TestLiquidBlobs(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	for _, v := range languageVariants() {
		m := sceneModel(v.r, th, Options{}, 200, 60)
		c := m.canvasFor(storyIndex(t, m, "languages"), 1)
		c.clock = 10
		bs := liquidBlobs(c, 200, 120)
		if want := min(len(v.r.Languages), liquidMaxBlobs); len(bs) != want {
			t.Fatalf("%s: %d blobs, want %d", v.name, len(bs), want)
		}
		cols := liquidLangColors(c)
		for i := range bs {
			if math.IsNaN(bs[i].x) || math.IsNaN(bs[i].y) || !(bs[i].r > 0) {
				t.Fatalf("%s: blob %d is %+v", v.name, i, bs[i])
			}
			for j := range i {
				if !liquidDistinct(cols[i], cols[j]) && v.name != "many" {
					t.Errorf("%s: blobs %d and %d look the same: %v %v", v.name, i, j, cols[i], cols[j])
				}
			}
			if i > 0 && v.r.Languages[i].Lines < v.r.Languages[i-1].Lines && bs[i].r > bs[i-1].r {
				t.Errorf("%s: a smaller share has a bigger blob", v.name)
			}
		}
		// The slowest drift: no centre moves more than a few pixels a second.
		c2 := c
		c2.clock += 0.5
		for i, b := range liquidBlobs(c2, 200, 120) {
			if d := math.Hypot(b.x-bs[i].x, b.y-bs[i].y); d > 2 {
				t.Errorf("%s: blob %d moved %.1f px in half a second", v.name, i, d)
			}
		}
	}
	// The same language is the same colour family in every theme: Go is the
	// theme's cyan.
	for _, kv := range waveCThemes {
		th := kvTheme(t, kv)
		m := sceneModel(langReport(stats.Share{Name: "Go", Lines: 1, Percent: 100}), th, Options{}, 120, 40)
		c := m.canvasFor(storyIndex(t, m, "languages"), 1)
		if got := liquidLangColors(c)[0]; got != th.Palette.Cyan {
			t.Errorf("Go is %v, want the theme's cyan %v", got, th.Palette.Cyan)
		}
	}
}

// TestLanguagesToProjectsMorph: the biggest blob swells into the sun.
func TestLanguagesToProjectsMorph(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 120, 40)
	m.enter(storyIndex(t, m, "languages"))
	m.pos, m.clock = 1, 3
	from := m.canvasFor(m.idx, 1)
	big := liquidColors(from)[3]
	nm, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m = nm.(Model)
	l := m.trans.link
	if !m.trans.active || l.Kind != fx.KindMorph || m.stories[m.idx].id != "projects" {
		t.Fatalf("transition %v to %s", l.Kind, m.stories[m.idx].id)
	}
	if l.From.Color != big || l.To.Color != th.Palette.Yellow {
		t.Errorf("morph from %v to %v, want the biggest blob %v to the sun %v", l.From.Color, l.To.Color, big, th.Palette.Yellow)
	}
	if d := l.Duration(); d < fx.MinLinkTime || d > fx.MaxLinkTime {
		t.Errorf("duration %v", d)
	}
}

// BenchmarkSceneLiquid is a settled languages story at 200×60.
func BenchmarkSceneLiquid(b *testing.B) {
	waveCBench(b, sampleReport(), "languages")
}

// BenchmarkSceneLiquidMany is the most blobs there can be.
func BenchmarkSceneLiquidMany(b *testing.B) {
	waveCBench(b, languageVariants()[3].r, "languages")
}

func waveCBench(b *testing.B, r stats.Report, id string) {
	th := kvTheme(b, darkKV)
	m := sceneModel(r, th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, id))
	m.pos, m.clock = 1, 5.5
	if m.sceneFor(m.idx) == nil {
		b.Fatal("no scene")
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}
