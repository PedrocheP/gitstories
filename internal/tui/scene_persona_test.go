package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Contrast, flash and fit checks of the
// persona stage and the helpers the cloud scene shares.

import (
	"fmt"
	"math"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Tests of the wave-2B scenes: Persona's "stage" and Words' "cloud". They
// reuse the helpers of scene_test.go (sceneModel, checkContrast…).

var waveBPersonas = []string{
	stats.PersonaNightOwl, stats.PersonaEarlyBird, stats.PersonaWeekendWarrior,
	stats.PersonaStreakMachine, stats.PersonaCodeSurgeon, stats.PersonaSteadyShipper,
}

// waveBWithPersona is the sample report earning persona id (with its metric).
func waveBWithPersona(id string) stats.Report {
	r := sampleReport()
	p := stats.Persona{ID: id}
	switch id {
	case stats.PersonaNightOwl:
		p.Metric, p.Value = stats.MetricNightShare, 0.42
	case stats.PersonaEarlyBird:
		p.Metric, p.Value = stats.MetricMorningShare, 0.38
		r.Rhythm.PeakHour = 6
	case stats.PersonaWeekendWarrior:
		p.Metric, p.Value = stats.MetricWeekendShare, 0.51
	case stats.PersonaStreakMachine:
		p.Metric, p.Value = stats.MetricStreakDays, 45
	case stats.PersonaCodeSurgeon:
		p.Metric, p.Value = stats.MetricDeleteRatio, 0.8
	default:
		p.Metric, p.Value = stats.MetricCommits, float64(r.Totals.Commits)
	}
	r.Persona = p
	return r
}

// waveBVariant is one story of wave 2B with one report.
type waveBVariant struct {
	id, name string
	r        stats.Report
}

func stageVariants() []waveBVariant {
	var vs []waveBVariant
	for _, id := range waveBPersonas {
		vs = append(vs, waveBVariant{"persona", id, waveBWithPersona(id)})
	}
	return vs
}

func cloudVariants() []waveBVariant {
	many := sampleReport()
	many.Words.Top = []stats.WordCount{
		{Word: "refactor", Count: 120}, {Word: "añadir", Count: 90}, {Word: "tests", Count: 70},
		{Word: "parser", Count: 44}, {Word: "x", Count: 30}, {Word: "release-notes", Count: 21},
		{Word: "日本語", Count: 12}, {Word: "ci", Count: 9}, {Word: "bump", Count: 5}, {Word: "typo", Count: 1},
	}
	one := sampleReport()
	one.Words.Top = []stats.WordCount{{Word: "init", Count: 1}}
	kinds := sampleReport()
	kinds.Words.Top = nil
	return []waveBVariant{
		{"words", "sample", sampleReport()}, {"words", "many", many},
		{"words", "one", one}, {"words", "kinds only", kinds},
	}
}

// measureContrast is TestScenesKeepTextReadable for the given variants:
// every theme, size, animation point and clock (one parallel subtest per
// theme and size); it logs the lowest ratio seen under the label.
func measureContrast(t *testing.T, label string, variants []waveBVariant) {
	t.Helper()
	themes := map[string]map[string]string{"dark": darkKV, "light": lightKV, "dim": dimKV}
	low := newLowestSeen(t, label)
	for name, kv := range themes {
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
					for _, pos := range []float64{0.05, 0.35, 0.7, 1} {
						for _, clock := range []float64{0, 1.7, 13.3, 61.9} {
							m.pos, m.clock = pos, clock
							m = m.withHold()
							out := m.Render()
							plain, _ := m.layout(m.stories[i], m.canvasFor(i, pos))
							where := fmt.Sprintf("%s %v %s %s t=%v clock %v", name, sz, v.id, v.name, pos, clock)
							low.see(checkContrast(t, where, out, plain, w, h, fx.ToRGB(th.Text), base))
						}
					}
				}
			})
		}
	}
}

// TestStageKeepsTextReadable: every persona's stage keeps every text cell
// at 4.5:1 (3:1 for block glyphs) against everything around it.
func TestStageKeepsTextReadable(t *testing.T) {
	t.Parallel()
	measureContrast(t, "stage", stageVariants())
}

// flashCheck is TestScenesDoNotFlash for the given variants.
func flashCheck(t *testing.T, variants []waveBVariant) {
	t.Helper()
	t.Parallel()
	const fps = 60.0
	secs := 2.0
	if testing.Short() {
		secs = 1.5
	}
	th := kvTheme(t, darkKV)
	for _, v := range variants {
		for _, sz := range [][2]int{{80, 24}, {120, 40}} {
			w, h := sz[0], sz[1]
			sub(t, fmt.Sprintf("%s/%dx%d", v.name, w, h), func(t *testing.T) {
				m := sceneModel(v.r, th, Options{}, w, h)
				m.enter(storyIndex(t, m, v.id))
				n := int(secs * fps)
				series := newFlashSeries(w, h, n)
				for f := range n {
					// The entry (curtain, lights, confetti) counts too.
					m.pos, m.clock = math.Min(1, float64(f)/fps/0.8), 5+float64(f)/fps
					m = m.withHold()
					looks := fx.Inspect(m.Render(), w, h, fx.ToRGB(th.Text), fx.ToRGB(th.Background))
					series.add(looks)
				}
				worst, at := series.worst(fps, nil)
				t.Logf("%s %s %v: worst %d swings/s (half cell %d,%d)", v.id, v.name, sz, worst, (at/2)%w, at/2/w)
				if worst > 2*fx.MaxHz {
					t.Errorf("%s %s %v: %d swings in a second", v.id, v.name, sz, worst)
				}
			})
		}
	}
}

func TestStageDoesNotFlash(t *testing.T) { flashCheck(t, stageVariants()) }

// fitCheck is TestScenesFitEverySize for story id with these reports:
// every size, settling and settled, alone and in the middle of the
// transition into it.
func fitCheck(t *testing.T, id string, reports map[string]stats.Report) {
	t.Helper()
	t.Parallel()
	sizes := [][2]int{{60, 20}, {80, 24}, {100, 30}, {120, 40}, {132, 43}, {200, 60}, {300, 100}, {79, 24}, {80, 23}, {20, 5}}
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		th := kvTheme(t, kv)
		for _, sz := range sizes {
			sub(t, fmt.Sprintf("%s/%dx%d", thName, sz[0], sz[1]), func(t *testing.T) {
				for name, r := range reports {
					m := sceneModel(r, th, Options{}, sz[0], sz[1])
					i := storyIndex(t, m, id)
					for _, p := range []float64{0, 0.4, 1} {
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
			})
		}
	}
}

func TestStageFitsEverySize(t *testing.T) {
	reports := map[string]stats.Report{"one": oneCommit(), "wide": wideReport(), "weird": weirdReport()}
	for _, v := range stageVariants() {
		reports[v.name] = v.r
	}
	fitCheck(t, "persona", reports)
}

// deterministicCheck: the same state draws the same frame, the clock moves
// it, and a settled scene keeps ticking.
func deterministicCheck(t *testing.T, variants []waveBVariant) {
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
			t.Fatalf("%s %s: same state, different frames", v.id, v.name)
		}
		b.clock = 5.2
		if a.Render() == b.Render() {
			t.Fatalf("%s %s: the scene does not move with the clock", v.id, v.name)
		}
		if a.frameEvery() != time.Second/ambientFPS {
			t.Errorf("%s %s: a settled scene must keep ticking at %d fps", v.id, v.name, ambientFPS)
		}
	}
}

func TestStageIsDeterministic(t *testing.T) { deterministicCheck(t, stageVariants()) }

// staticCheck: Motion Off and a settled Reduced story are the static look,
// byte for byte, with no scene; full motion shows one.
func staticCheck(t *testing.T, variants []waveBVariant) {
	t.Helper()
	t.Parallel()
	th := kvTheme(t, darkKV)
	for _, v := range variants {
		for _, sz := range sceneSizes {
			static := sceneModel(v.r, th, Options{Static: true}, sz[0], sz[1])
			off := sceneModel(v.r, th, Options{Motion: MotionOff}, sz[0], sz[1])
			red := sceneModel(v.r, th, Options{Motion: MotionReduced}, sz[0], sz[1])
			full := sceneModel(v.r, th, Options{}, sz[0], sz[1])
			i := storyIndex(t, static, v.id)
			static.enter(i)
			off.enter(i)
			red.enter(i)
			full.enter(i)
			red.pos, red.clock = 1, 9.1
			off.clock = 9.1
			want := static.Render()
			if red.Render() != want || off.Render() != want {
				t.Fatalf("%s %s %v: reduced or off differs from static", v.id, v.name, sz)
			}
			if red.sceneFor(i) != nil || off.sceneFor(i) != nil || static.sceneFor(i) != nil {
				t.Fatalf("%s %v: a scene without full motion", v.id, sz)
			}
			full.pos = 1
			if full.Render() == want {
				t.Fatalf("%s %s %v: full motion shows no scene", v.id, v.name, sz)
			}
		}
	}
}

func TestStageOffAndReducedAreStatic(t *testing.T) { staticCheck(t, stageVariants()) }

// TestStageWorldsAreDistinct: every persona has its own colours, and none
// is the fire's or the sky's.
func TestStageWorldsAreDistinct(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	seen := map[fx.RGB]string{}
	for _, id := range waveBPersonas {
		r := waveBWithPersona(id)
		m := sceneModel(r, th, Options{}, 120, 40)
		c := m.canvasFor(storyIndex(t, m, "persona"), 1)
		col := stageColors(c)
		if len(col) != 6 {
			t.Fatalf("%s: %d colours", id, len(col))
		}
		if other, ok := seen[col[0]]; ok {
			t.Errorf("%s has the same backdrop as %s", id, other)
		}
		seen[col[0]] = id
	}
}

// TestRhythmToPersonaMorph: the sun or moon of the sky travels and turns
// into the spotlight on the persona's name, then opens onto the stage;
// the pair with Languages is a morph too (its other half is the
// languages scene's own motif).
func TestRhythmToPersonaMorph(t *testing.T) {
	t.Parallel()
	for _, pair := range [][2]string{{"rhythm", "persona"}, {"persona", "languages"}} {
		if s, ok := sceneLink(pair[0], pair[1]); !ok || s.kind != fx.KindMorph || s.time < fx.MinLinkTime || s.time > fx.MaxLinkTime {
			t.Errorf("%v: %+v %v", pair, s, ok)
		}
	}
	th := kvTheme(t, darkKV)
	for _, peak := range []int{6, 12, 19, 22} {
		r := waveBWithPersona(stats.PersonaNightOwl)
		r.Rhythm.PeakHour = peak
		m := sceneModel(r, th, Options{}, 120, 40)
		m.enter(storyIndex(t, m, "rhythm"))
		m.pos, m.clock = 1, 3
		nm, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
		m = nm.(Model)
		l := m.trans.link
		if !m.trans.active || l.Kind != fx.KindMorph || m.stories[m.idx].id != "persona" {
			t.Fatalf("peak %d: transition %v to %s", peak, l.Kind, m.stories[m.idx].id)
		}
		if want := skyColors(m.canvasFor(storyIndex(t, m, "rhythm"), 1))[3]; l.From.Color != want {
			t.Errorf("peak %d: the morph does not start at the sun or moon: %v, want %v", peak, l.From.Color, want)
		}
		c := m.canvasFor(m.idx, 1)
		if want := stageColors(c)[2]; l.To.Color != want {
			t.Errorf("peak %d: the morph does not end in the spotlight's colour: %v, want %v", peak, l.To.Color, want)
		}
		if l.To.X < 40 || l.To.X > 80 || l.To.Y < 10 || l.To.Y > 70 {
			t.Errorf("peak %d: the spotlight is not on the name: %+v", peak, l.To)
		}
		at := time.Unix(0, 0)
		m, _ = frame(m, at)
		for f := 1; m.trans.active; f++ {
			m, _ = frame(m, at.Add(time.Duration(f)*time.Second/fps))
			if f > 2*fps {
				t.Fatal("never ends")
			}
		}
		if got, want := m.Render(), m.screen(); got != want {
			t.Error("did not end on the incoming screen")
		}
	}
}

// BenchmarkScenePersona is a settled stage at 200×60 (the busiest world,
// neon, with confetti): what runs at 30 fps while the user reads.
func BenchmarkScenePersona(b *testing.B) {
	for _, id := range []string{stats.PersonaWeekendWarrior, stats.PersonaEarlyBird} {
		b.Run(id, func(b *testing.B) {
			th := kvTheme(b, darkKV)
			m := sceneModel(waveBWithPersona(id), th, Options{}, 200, 60)
			m.enter(storyIndex(b, m, "persona"))
			m.pos, m.clock = 1, 5.5
			b.ReportAllocs()
			for b.Loop() {
				_ = m.Render()
			}
		})
	}
}

// BenchmarkScenePersonaEntry is the stage at 200×60 coming in through the
// morph from the sky, mid-way, curtain still rising.
func BenchmarkScenePersonaEntry(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(waveBWithPersona(stats.PersonaNightOwl), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "rhythm"))
	m.pos, m.clock = 1, 5.5
	nm, _ := m.goTo(m.idx + 1)
	m = nm.(Model)
	m.pos, m.trans.elapsed = 0.3, m.trans.link.Duration()/2
	m = m.withHold()
	if !m.trans.active || m.trans.link.Kind != fx.KindMorph {
		b.Fatal("no morph")
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}
