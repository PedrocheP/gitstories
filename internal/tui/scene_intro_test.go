package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Contrast, flash and fit checks of the
// intro, commits and summary scenes: every size, dark/light/dim theme, entry
// point and clock.

import (
	"fmt"
	"math"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Tests of the intro ("scan"), commits ("growth") and summary ("collector
// card") scenes. The shared helpers for the three live here; each story's
// own tests are in scene_<story>_test.go.

// sceneVariant is one story drawn from one report; prep, if set, changes
// the model after the story is entered (a saved card, say).
type sceneVariant struct {
	name string
	id   string
	r    stats.Report
	prep func(m *Model)
}

var sceneThemes = map[string]map[string]string{"dark": darkKV, "light": lightKV, "dim": dimKV}

// checkSceneContrast is TestScenesKeepTextReadable for the given variants:
// every size, the dark, light and dim themes, several points of the
// story's entry and several clocks (one parallel subtest per theme and
// size). It logs the lowest contrast seen under the label.
func checkSceneContrast(t *testing.T, label string, vs []sceneVariant) {
	t.Helper()
	low := newLowestSeen(t, label)
	for name, kv := range sceneThemes {
		th := kvTheme(t, kv)
		base := fx.ToRGB(th.Background)
		for _, sz := range sceneSizes {
			w, h := sz[0], sz[1]
			sub(t, fmt.Sprintf("%s/%dx%d", name, w, h), func(t *testing.T) {
				for _, v := range vs {
					m := sceneModel(v.r, th, Options{}, w, h)
					i := storyIndex(t, m, v.id)
					m.enter(i)
					if v.prep != nil {
						v.prep(&m)
					}
					if m.sceneFor(i) == nil {
						t.Fatalf("%s %v: no scene for %s", name, sz, v.id)
					}
					for _, pos := range []float64{0.15, 0.35, 0.6, 1} {
						for _, clock := range []float64{0, 1.7, 6.4, 13.3, 47.9} {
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

// checkSceneFlash samples what the user sees of a story at 60 fps while
// it comes in and settles, and fails if any half cell swings in luminance
// more than 2·MaxHz times in a second. It returns the worst it saw.
func checkSceneFlash(t *testing.T, v sceneVariant, kv map[string]string, w, h int, start float64) int {
	t.Helper()
	const fps = 60.0
	secs := 2.5
	if testing.Short() {
		secs = 1.5
	}
	th := kvTheme(t, kv)
	m := sceneModel(v.r, th, Options{}, w, h)
	m.enter(storyIndex(t, m, v.id))
	if v.prep != nil {
		v.prep(&m)
	}
	n := int(secs * fps)
	series := newFlashSeries(w, h, n)
	// Cells that are ever text: the story's own counters roll up there
	// (a digit every frame), which is the story, not its scene.
	text := newTextCells(w, h)
	for f := range n {
		// The entry, as the spring plays it: settled after about a second.
		m.pos, m.clock = math.Min(1, float64(f)/fps/0.9), start+float64(f)/fps
		plain, _ := m.layout(m.stories[m.idx], m.canvasFor(m.idx, m.pos))
		text.add(plain, th)
		looks := fx.Inspect(m.Render(), w, h, fx.ToRGB(th.Text), fx.ToRGB(th.Background))
		series.add(looks)
	}
	worst, _ := series.worst(fps, text.mask)
	if worst > 2*fx.MaxHz {
		t.Errorf("%s/%s %v: %d swings in a second", v.id, v.name, [2]int{w, h}, worst)
	}
	return worst
}

// checkSceneFits: the story with full motion, every report, every size,
// settling and settled, alone and in the middle of the transitions into
// it and out of it: never a line too long, always h lines.
func checkSceneFits(t *testing.T, id string) {
	t.Helper()
	t.Parallel()
	reports := map[string]stats.Report{
		"sample": sampleReport(), "one": oneCommit(), "wide": wideReport(), "weird": weirdReport(),
		"empty": {Year: 2026},
	}
	sizes := [][2]int{{60, 20}, {80, 24}, {100, 30}, {120, 40}, {132, 43}, {200, 60}, {300, 100}, {79, 24}, {80, 23}, {20, 5}}
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		th := kvTheme(t, kv)
		for _, sz := range sizes {
			sub(t, fmt.Sprintf("%s/%dx%d", thName, sz[0], sz[1]), func(t *testing.T) {
				for name, r := range reports {
					m := sceneModel(r, th, Options{}, sz[0], sz[1])
					i := storyIndex(t, m, id)
					for _, p := range []float64{0, 0.4, 1} {
						for _, tr := range []int{0, -1, 1} { // alone, coming from before, going on
							mi := m
							j := i + tr
							switch {
							case tr == 0 || j < 0 || j >= m.Len():
								mi.enter(i)
							case tr < 0: // from j into i
								mi.enter(j)
								mi.pos = 1
								nm, _ := mi.goTo(i)
								mi = nm.(Model)
								mi.trans.elapsed = 0.5 * mi.trans.link.Duration()
							default: // from i on to j
								mi.enter(i)
								mi.pos = 1
								nm, _ := mi.goTo(j)
								mi = nm.(Model)
								mi.trans.elapsed = 0.5 * mi.trans.link.Duration()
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

// checkSceneStatic: Motion Off and a settled Reduced story are the static
// look, byte for byte, at any clock; full motion shows the scene.
func checkSceneStatic(t *testing.T, id string, r stats.Report) {
	t.Helper()
	t.Parallel()
	for _, kv := range []map[string]string{darkKV, lightKV} {
		th := kvTheme(t, kv)
		for _, sz := range sceneSizes {
			static := sceneModel(r, th, Options{Static: true}, sz[0], sz[1])
			off := sceneModel(r, th, Options{Motion: MotionOff}, sz[0], sz[1])
			red := sceneModel(r, th, Options{Motion: MotionReduced}, sz[0], sz[1])
			full := sceneModel(r, th, Options{}, sz[0], sz[1])
			i := storyIndex(t, static, id)
			static.enter(i)
			want := static.Render()
			for _, m := range []Model{off, red, full} {
				m.enter(i)
				for _, clock := range []float64{0, 3.3, 71.2} {
					m.pos, m.clock = 1, clock
					got := m.Render()
					if m.opt.Motion != MotionFull && got != want {
						t.Fatalf("%s %v motion %d clock %v: differs from the static look", id, sz, m.opt.Motion, clock)
					}
					if m.opt.Motion == MotionFull && got == want {
						t.Fatalf("%s %v: full motion shows no scene", id, sz)
					}
				}
			}
		}
	}
}

// checkSceneDeterministic: the same state draws the same frame; the clock
// moves the scene; a settled scene keeps ticking.
func checkSceneDeterministic(t *testing.T, id string) {
	t.Helper()
	t.Parallel()
	th := kvTheme(t, darkKV)
	a := sceneModel(sampleReport(), th, Options{}, 120, 40)
	b := sceneModel(sampleReport(), th, Options{}, 120, 40)
	i := storyIndex(t, a, id)
	a.enter(i)
	b.enter(i)
	for _, pos := range []float64{0.3, 1} {
		a.pos, b.pos, a.clock, b.clock = pos, pos, 4.2, 4.2
		if a.Render() != b.Render() {
			t.Fatalf("%s t=%v: same state, different frames", id, pos)
		}
	}
	b.clock = 5.2
	if a.Render() == b.Render() {
		t.Fatalf("%s: the scene does not move with the clock", id)
	}
	if a.frameEvery() != time.Second/ambientFPS {
		t.Errorf("%s: a settled scene must keep ticking at %d fps", id, ambientFPS)
	}
}

// playLink goes from story `from` (settled) to the next one and plays the
// transition to its end at 60 fps; it returns the link, how many frames it
// took and whether it ended on the incoming screen.
func playLink(t *testing.T, m Model, from string, dir int) (fx.Link, int, bool) {
	t.Helper()
	m.enter(storyIndex(t, m, from))
	m.pos, m.clock = 1, 3
	key := tea.KeyRight
	if dir < 0 {
		key = tea.KeyLeft
	}
	nm, _ := m.Update(tea.KeyPressMsg{Code: key})
	m = nm.(Model)
	l := m.trans.link
	if !m.trans.active {
		t.Fatalf("no transition from %s", from)
	}
	at := time.Unix(0, 0)
	m, _ = frame(m, at)
	frames := 0
	for m.trans.active {
		frames++
		m, _ = frame(m, at.Add(time.Duration(frames)*time.Second/fps))
		if frames > 2*fps {
			t.Fatal("never ends")
		}
	}
	return l, frames, m.Render() == m.screen()
}

func TestIntroSceneKeepsTextReadable(t *testing.T) {
	t.Parallel()
	few := sampleReport()
	few.Scan = stats.Scan{Repos: 2, ReposWithCommits: 1, Projects: 2}
	checkSceneContrast(t, "intro", []sceneVariant{
		{"sample", "intro", sampleReport(), nil},
		{"few repos", "intro", few, nil},
		{"one", "intro", oneCommit(), nil},
	})
}

func TestIntroSceneDoesNotFlash(t *testing.T) {
	t.Parallel()
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		for _, sz := range [][2]int{{80, 24}, {120, 40}} {
			sub(t, fmt.Sprintf("%s/%dx%d", thName, sz[0], sz[1]), func(t *testing.T) {
				worst := checkSceneFlash(t, sceneVariant{"sample", "intro", sampleReport(), nil}, kv, sz[0], sz[1], 0)
				t.Logf("intro %v: worst %d swings/s", sz, worst)
			})
		}
	}
}

func TestIntroSceneFitsEverySize(t *testing.T) { checkSceneFits(t, "intro") }
func TestIntroSceneStatic(t *testing.T)        { checkSceneStatic(t, "intro", sampleReport()) }
func TestIntroSceneDeterministic(t *testing.T) { checkSceneDeterministic(t, "intro") }

// TestIntroSceneWithoutPalette: a theme without a palette keeps the old
// hex rain (the ambient layer), not the scene.
func TestIntroSceneWithoutPalette(t *testing.T) {
	t.Parallel()
	m := fxModel(sampleReport(), Options{}, 120, 40)
	if m.sceneFor(0) != nil {
		t.Fatal("a scene without a palette")
	}
	m.pos, m.clock = 1, 5
	if !m.fxOn() || m.stories[0].background == nil {
		t.Fatal("the intro lost its hex rain")
	}
}

// TestIntroToCommitsMorph: the year (in the accent) swells, travels to the
// busiest month's bar and turns its green; the way back is the same
// morph the other way round. Both last 350–500 ms and end on the incoming
// screen itself.
func TestIntroToCommitsMorph(t *testing.T) {
	t.Parallel()
	for _, kv := range []map[string]string{darkKV, lightKV} {
		th := kvTheme(t, kv)
		for _, sz := range sceneSizes {
			m := sceneModel(sampleReport(), th, Options{}, sz[0], sz[1])
			l, frames, ends := playLink(t, m, "intro", 1)
			if l.Kind != fx.KindMorph {
				t.Fatalf("%v: intro → commits is %v", sz, l.Kind)
			}
			if l.From.Color != th.Palette.Accent || l.To.Color != th.Palette.Green {
				t.Errorf("%v: morph colours %v → %v", sz, l.From.Color, l.To.Color)
			}
			// It starts at the year: the middle of the screen, in the
			// upper half of the story (the year is the first block).
			if l.From.X != float64(sz[0])/2 || l.From.Y <= 0 || l.From.Y >= float64(sz[1]) {
				t.Errorf("%v: the morph does not start at the year: %+v", sz, l.From)
			}
			// It ends on the busiest month's bar, below the year.
			mon, _ := busiestMonth(&m.r)
			wantX := float64(sz[0])*0.02 + (float64(mon)+0.5)*float64(sz[0])*0.96/12
			if math.Abs(l.To.X-wantX) > 0.01 || l.To.Y < 0.8*float64(sz[1]) {
				t.Errorf("%v: the morph does not end on the busiest bar (%d): %+v", sz, mon, l.To)
			}
			if d := l.Duration(); d < fx.MinLinkTime || d > fx.MaxLinkTime {
				t.Errorf("duration %v", d)
			}
			if frames < 20 || frames > 31 || !ends {
				t.Errorf("%v: %d frames, ends on the incoming screen: %v", sz, frames, ends)
			}
			back, _, ends := playLink(t, m, "commits", -1)
			if back.Kind != fx.KindMorph || back.To.Color != th.Palette.Accent || !ends {
				t.Errorf("%v: back: %+v ends %v", sz, back, ends)
			}
		}
	}
}

// TestIntroYearSpot: the scene knows where the year is, so its halo, its
// dots and its motif sit behind it.
func TestIntroYearSpot(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	for _, sz := range sceneSizes {
		m := sceneModel(sampleReport(), th, Options{Static: true}, sz[0], sz[1])
		m.enter(0)
		lines := cells(m.Render())
		row := -1
		for y, l := range lines {
			for _, r := range l {
				if r == '█' || r == '▀' || r == '▄' {
					row = y
					break
				}
			}
			if row >= 0 {
				break
			}
		}
		_, y, half := scanYear(m.canvasFor(0, 1), sz[0], sz[1])
		if row < 0 || math.Abs(y/2-(float64(row)+1.5)) > 0.51 || half < 4 {
			t.Errorf("%v: year at row %d, scene thinks %.1f (half width %.1f)", sz, row, y/2, half)
		}
	}
}

func BenchmarkSceneIntro(b *testing.B) { benchScene(b, "intro", 1) }

// BenchmarkSceneIntroToCommits is the morph from the year to the skyline,
// mid-way, with the skyline still growing: the most work at once.
func BenchmarkSceneIntroToCommits(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(0)
	m.pos, m.clock = 1, 5.5
	nm, _ := m.goTo(1)
	m = nm.(Model)
	m.pos, m.trans.elapsed = 0.5, m.trans.link.Duration()/2
	m = m.withHold()
	if !m.trans.active || m.trans.link.Kind != fx.KindMorph {
		b.Fatal("no morph")
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}

// benchScene is one 200×60 frame of a story's scene at entry point pos.
func benchScene(b *testing.B, id string, pos float64) {
	th := kvTheme(b, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, id))
	m.pos, m.clock = pos, 5.5
	m = m.withHold()
	if m.sceneFor(m.idx) == nil {
		b.Fatal("no scene")
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}

// BenchmarkScenePaintOwn is the scenes' own painting at 200×60 (what they
// add to a frame; the rest is the story and fx.Stage).
func BenchmarkScenePaintOwn(b *testing.B) {
	th := kvTheme(b, darkKV)
	for _, id := range []string{"intro", "commits", "summary", "streak"} {
		b.Run(id, func(b *testing.B) {
			m := sceneModel(sampleReport(), th, Options{}, 200, 60)
			i := storyIndex(b, m, id)
			m.enter(i)
			c := m.canvasFor(i, 1)
			c.clock = 5.5
			sc := m.stories[i].scene
			cv := fx.NewCanvas(200, 60, m.base())
			b.ReportAllocs()
			for b.Loop() {
				cv.Clear()
				sc.Paint(c, cv, sc.Colors(c))
			}
		})
	}
}
