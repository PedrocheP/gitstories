package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Contrast, flash and fit checks of the
// lines, vs-last-year and words scenes.

import (
	"fmt"
	"math"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// Wave 2D: the "rain" of the lines story and the "two mountains" of the
// vs-last-year story. Helpers are prefixed xd so they cannot collide with
// the other scenes' tests.

// xdVariant is one story with one report.
type xdVariant struct {
	name, id string
	r        stats.Report
}

func xdLines(name string, added, deleted int) xdVariant {
	r := sampleReport()
	r.Totals.LinesAdded, r.Totals.LinesDeleted = added, deleted
	return xdVariant{"lines " + name, "lines", r}
}

// xdVariants are the edge cases of both scenes.
func xdVariants() []xdVariant {
	vs := func(name string, now, prev int) xdVariant {
		r := sampleReport()
		r.Totals.Commits = now
		r.PreviousYear.Commits = prev
		pct := 0.0
		if prev > 0 {
			pct = 100 * float64(now-prev) / float64(prev)
		}
		r.PreviousYear.CommitsChangePct = &pct // a story even without last year's commits
		return xdVariant{"vs " + name, "vs-last-year", r}
	}
	return []xdVariant{
		xdLines("sample", 18420, 7310),
		xdLines("no deletions", 18420, 0),
		xdLines("no additions", 0, 7310),
		xdLines("huge ratio", 987654321, 1),
		xdLines("no lines", 0, 0),
		{"vs sample", "vs-last-year", sampleReport()},
		vs("fewer", 120, 400),
		vs("equal", 300, 300),
		vs("huge", 9999999, 1),
		vs("no last year", 300, 0),
	}
}

// TestWave2DScenesKeepTextReadable is TestScenesKeepTextReadable for the
// rain and the mountains, with their edge cases.
func TestWave2DScenesKeepTextReadable(t *testing.T) {
	t.Parallel()
	themes := map[string]map[string]string{"dark": darkKV, "light": lightKV, "dim": dimKV}
	clocks := []float64{0, 1.7, 13.3, 47.9}
	if testing.Short() {
		clocks = clocks[:2]
	}
	low := newLowestSeen(t, "rain and mountains")
	for name, kv := range themes {
		th := kvTheme(t, kv)
		base := fx.ToRGB(th.Background)
		for _, sz := range sceneSizes {
			w, h := sz[0], sz[1]
			sub(t, fmt.Sprintf("%s/%dx%d", name, w, h), func(t *testing.T) {
				for _, v := range xdVariants() {
					m := sceneModel(v.r, th, Options{}, w, h)
					i := storyIndex(t, m, v.id)
					m.enter(i)
					if m.sceneFor(i) == nil {
						t.Fatalf("%s %v: no scene for %s", name, sz, v.name)
					}
					for _, pos := range []float64{0.1, 0.35, 0.7, 1} {
						for _, clock := range clocks {
							m.pos, m.clock = pos, clock
							out := m.Render()
							plain, _ := m.layout(m.stories[i], m.canvasFor(i, pos))
							where := fmt.Sprintf("%s %v %s t=%v clock %v", name, sz, v.name, pos, clock)
							low.see(checkContrast(t, where, out, plain, w, h, fx.ToRGB(th.Text), base))
						}
					}
				}
			})
		}
	}
}

// TestWave2DScenesDoNotFlash: at most 2·MaxHz luminance swings of 10 % a
// second for any half cell of the scene, while the story enters and after
// it settles. Cells the story's own text ever covers are left out: the
// counters (vs-last-year's big "+45.2 %" counts up digit by digit) are
// content, not the scene.
func TestWave2DScenesDoNotFlash(t *testing.T) {
	t.Parallel()
	const fps = 60.0
	secs := 2.0
	if testing.Short() {
		secs = 1.5
	}
	all := xdVariants()
	for _, tv := range []struct {
		name string
		th   Theme
		vs   []xdVariant
	}{{"dark", kvTheme(t, darkKV), all}, {"light", kvTheme(t, lightKV), all}, {"dim", kvTheme(t, dimKV), []xdVariant{all[0], all[5]}}} {
		th := tv.th
		for _, v := range tv.vs {
			for _, sz := range [][2]int{{80, 24}, {120, 40}} {
				w, h := sz[0], sz[1]
				sub(t, fmt.Sprintf("%s/%s/%dx%d", tv.name, v.name, w, h), func(t *testing.T) {
					m := sceneModel(v.r, th, Options{}, w, h)
					si := storyIndex(t, m, v.id)
					m.enter(si)
					n := int(secs * fps)
					series := newFlashSeries(w, h, n)
					text := newTextCells(w, h)
					for f := range n {
						m.pos, m.clock = math.Min(1, float64(f)/fps/0.8), 5+float64(f)/fps
						plain, _ := m.layout(m.stories[si], m.canvasFor(si, m.pos))
						text.add(plain, th)
						looks := fx.Inspect(m.Render(), w, h, fx.ToRGB(th.Text), fx.ToRGB(th.Background))
						series.add(looks)
					}
					worst, _ := series.worst(fps, text.mask)
					t.Logf("%s %v: worst %d swings/s", v.name, sz, worst)
					if worst > 2*fx.MaxHz {
						t.Errorf("%s %v: %d swings in a second", v.name, sz, worst)
					}
				})
			}
		}
	}
}

// TestWave2DScenesFitEverySize: full motion, every report, every size,
// several clocks, settling and in the middle of the transitions into and
// out of both stories: never a line too long, always h lines.
func TestWave2DScenesFitEverySize(t *testing.T) {
	t.Parallel()
	reports := map[string]stats.Report{
		"sample": sampleReport(), "one": oneCommit(), "wide": wideReport(), "weird": weirdReport(),
		"no deletions": xdLines("", 10, 0).r, "no additions": xdLines("", 0, 10).r,
	}
	noWords := sampleReport()
	noWords.Words = stats.Words{}
	reports["no words"] = noWords
	sizes := [][2]int{{60, 20}, {80, 24}, {100, 30}, {120, 40}, {132, 43}, {200, 60}, {300, 100}, {79, 24}, {80, 23}, {20, 5}}
	ids := map[string]bool{"lines": true, "words": true, "vs-last-year": true, "summary": true}
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		th := kvTheme(t, kv)
		for _, sz := range sizes {
			sub(t, fmt.Sprintf("%s/%dx%d", thName, sz[0], sz[1]), func(t *testing.T) {
				for name, r := range reports {
					m := sceneModel(r, th, Options{}, sz[0], sz[1])
					for i := range m.Len() {
						if !ids[m.stories[i].id] {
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
			})
		}
	}
}

// TestWave2DScenesAreDeterministic: the same state draws the same frame;
// the clock moves the picture; a settled scene keeps ticking.
func TestWave2DScenesAreDeterministic(t *testing.T) {
	t.Parallel()
	for _, kv := range []map[string]string{darkKV, lightKV} {
		th := kvTheme(t, kv)
		for _, v := range xdVariants() {
			a := sceneModel(v.r, th, Options{}, 120, 40)
			b := sceneModel(v.r, th, Options{}, 120, 40)
			i := storyIndex(t, a, v.id)
			a.enter(i)
			b.enter(i)
			a.pos, b.pos, a.clock, b.clock = 1, 1, 4.2, 4.2
			if a.Render() != b.Render() {
				t.Fatalf("%s: same state, different frames", v.name)
			}
			b.clock = 5.2
			if a.Render() == b.Render() {
				t.Fatalf("%s: the scene does not move with the clock", v.name)
			}
			if a.frameEvery() != time.Second/ambientFPS {
				t.Errorf("%s: a settled scene must keep ticking at %d fps", v.name, ambientFPS)
			}
		}
	}
}

// TestWave2DOffAndReducedAreStatic: with every edge case, Motion Off and a
// settled Reduced story are the static look, byte for byte, and Full
// motion shows the scene.
func TestWave2DOffAndReducedAreStatic(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	for _, v := range xdVariants() {
		for _, sz := range sceneSizes {
			static := sceneModel(v.r, th, Options{Static: true}, sz[0], sz[1])
			red := sceneModel(v.r, th, Options{Motion: MotionReduced}, sz[0], sz[1])
			full := sceneModel(v.r, th, Options{}, sz[0], sz[1])
			i := storyIndex(t, static, v.id)
			static.enter(i)
			red.enter(i)
			full.enter(i)
			red.pos, red.clock = 1, 9.1
			full.pos, full.clock = 1, 9.1
			if red.Render() != static.Render() {
				t.Fatalf("%s %v: reduced differs from static", v.name, sz)
			}
			if red.sceneFor(i) != nil || static.sceneFor(i) != nil {
				t.Fatalf("%s %v: scene on without full motion", v.name, sz)
			}
			if full.Render() == static.Render() {
				t.Fatalf("%s %v: full motion shows no scene", v.name, sz)
			}
		}
	}
}

// xdRainCount paints the rain once and counts its "+" and "−" heads.
func xdRainCount(t *testing.T, r stats.Report, clock float64) (plus, minus int) {
	t.Helper()
	th := kvTheme(t, darkKV)
	m := sceneModel(r, th, Options{}, 200, 60)
	i := storyIndex(t, m, "lines")
	m.enter(i)
	m.clock = clock
	c := m.canvasFor(i, 1)
	cv := fx.NewCanvas(200, 60, th.Background)
	linesScene.Paint(c, cv, linesScene.Colors(c))
	// Count drops, not cells: a head between two cells marks both.
	for x := range cv.W {
		for y := range cv.H {
			switch mk := cv.MarkAt(x, y); {
			case mk.Rune == '+' && cv.MarkAt(x, y-1).Rune != '+':
				plus++
			case mk.Rune == '−' && cv.MarkAt(x, y-1).Rune != '−':
				minus++
			}
		}
	}
	return plus, minus
}

// TestLinesRainRatio: the rain is "+" and "−" in the real ratio of lines
// added to deleted; a side with none shows none; a huge ratio keeps both.
func TestLinesRainRatio(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		added, deleted int
		lo, hi         float64 // share of "+" drops
	}{
		{18420, 7310, 0.62, 0.80}, // 71.6 %
		{100, 100, 0.40, 0.60},
		{1000, 3000, 0.15, 0.35},
		{18420, 0, 1, 1},
		{0, 7310, 0, 0},
		{987654321, 1, 0.80, 0.96}, // held at 92 %: the deletions still show
		{1, 987654321, 0.04, 0.20},
	} {
		r := sampleReport()
		r.Totals.LinesAdded, r.Totals.LinesDeleted = tc.added, tc.deleted
		var plus, minus int
		for _, clock := range []float64{3, 11, 29} {
			p, m := xdRainCount(t, r, clock)
			plus, minus = plus+p, minus+m
		}
		share := float64(plus) / math.Max(float64(plus+minus), 1)
		if plus+minus < 50 || share < tc.lo || share > tc.hi {
			t.Errorf("%d added, %d deleted: %d + and %d −: share %.2f, want %.2f–%.2f", tc.added, tc.deleted, plus, minus, share, tc.lo, tc.hi)
		}
	}
}

// TestLinesRainIsDenserAtTheSides: more drops in the outer quarters of the
// screen than in the middle half, where the text is.
func TestLinesRainIsDenserAtTheSides(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	i := storyIndex(t, m, "lines")
	c := m.canvasFor(i, 1)
	cv := fx.NewCanvas(200, 60, th.Background)
	linesScene.Paint(c, cv, linesScene.Colors(c))
	var mid, sides float64
	for x := range cv.W {
		n := 0
		for y := range cv.H {
			if cv.MarkAt(x, y).Rune != 0 {
				n++
			}
		}
		if x >= 50 && x < 150 {
			mid += float64(n)
		} else {
			sides += float64(n)
		}
	}
	if !(sides > 1.5*mid) {
		t.Errorf("rain marks: %v at the sides, %v in the middle", sides, mid)
	}
}

// TestLinesLinks: the rain dissolves into the words, and opens like blinds
// onto the mountains when there are no words; both end on the incoming
// screen.
func TestLinesLinks(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	noWords := sampleReport()
	noWords.Words = stats.Words{}
	for _, tc := range []struct {
		r    stats.Report
		next string
		kind fx.Kind
	}{{sampleReport(), "words", fx.KindDissolve}, {noWords, "vs-last-year", fx.KindBlinds}} {
		m := sceneModel(tc.r, th, Options{}, 120, 40)
		m.enter(storyIndex(t, m, "lines"))
		m.pos, m.clock = 1, 3
		// The words story has no scene in this wave: give it one to see
		// the registered link (the other wave-2 agents add theirs).
		if tc.next == "words" {
			wi := storyIndex(t, m, "words")
			sc := linesScene
			m.stories = append([]story(nil), m.stories...)
			m.stories[wi].scene = &sc
		}
		nm, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
		m = nm.(Model)
		if !m.trans.active || m.stories[m.idx].id != tc.next || m.trans.link.Kind != tc.kind {
			t.Fatalf("to %s: %v to %s", tc.next, m.trans.link.Kind, m.stories[m.idx].id)
		}
		at := time.Unix(0, 0)
		m, _ = frame(m, at)
		for f := 1; m.trans.active; f++ {
			m, _ = frame(m, at.Add(time.Duration(f)*time.Second/fps))
			if f > 2*fps {
				t.Fatal("never ends")
			}
		}
		if m.Render() != m.screen() {
			t.Errorf("to %s: did not end on the incoming screen", tc.next)
		}
	}
}

// BenchmarkLinesScene is the settled rain at 200×60 (what runs at 30 fps
// while the user reads).
func BenchmarkLinesScene(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "lines"))
	m.pos, m.clock = 1, 5.5
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}

// BenchmarkLinesSceneEntering is the rain while the story still types in
// (a held card on top of the frame).
func BenchmarkLinesSceneEntering(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "lines"))
	m.pos, m.clock = 0.5, 5.5
	m = m.withHold()
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}

// linesFieldPeakMax is the most the rain's two large colour fields may
// differ from the theme's background on screen (Euclidean RGB distance,
// 0…441): ambience, so the numbers stay the brightest thing. Before the
// owner's review they reached 88–130 (the green field took the eye); now
// 48–60, about half.
const linesFieldPeakMax = 62.0

// linesFieldPeak is the largest colour distance from the background of any
// scene cell (both half-block pixels) when only the large fields are drawn
// (no streaks, no meniscus), under the real story with the spotlight rule,
// at 83 % added / 17 % deleted, the screen the owner saw.
func linesFieldPeak(t testing.TB, th Theme, w, h int) float64 {
	r := sampleReport()
	r.Totals.LinesAdded, r.Totals.LinesDeleted = 83000, 17000
	m := sceneModel(r, th, Options{}, w, h)
	i := storyIndex(t, m, "lines")
	m.enter(i)
	m.pos, m.clock = 1, 7.3
	c := m.canvasFor(i, 1)
	out, _ := m.layout(m.stories[i], c)
	field := Scene{Name: "field", Colors: linesColors, Paint: paintLinesField}
	base := fx.ToRGB(th.Background)
	dist := func(a fx.RGB) float64 {
		dr, dg, db := float64(a.R)-float64(base.R), float64(a.G)-float64(base.G), float64(a.B)-float64(base.B)
		return math.Sqrt(dr*dr + dg*dg + db*db)
	}
	plain := fx.Inspect(out, w, h, fx.ToRGB(th.Text), base)
	peak := 0.0
	for j, l := range fx.Inspect(m.stage(&field, c, out, ""), w, h, fx.ToRGB(th.Text), base) {
		if plain[j].Solid {
			continue
		}
		peak = max(peak, dist(l.Bg))
		if l.Text == "▀" {
			peak = max(peak, dist(l.Fg))
		}
	}
	return peak
}

// TestLinesFieldsStayCalm: the green and red fields are ambience: their
// strongest cell stays within linesFieldPeakMax of the background on the
// dark, light and dim test themes and the two preset themes, while each
// still reads as green and red.
func TestLinesFieldsStayCalm(t *testing.T) {
	t.Parallel()
	for name, th := range map[string]Theme{
		"dark": kvTheme(t, darkKV), "light": kvTheme(t, lightKV), "dim": kvTheme(t, dimKV),
		"preset dark": DarkTheme(), "preset light": LightTheme(),
	} {
		for _, sz := range sceneSizes {
			p := linesFieldPeak(t, th, sz[0], sz[1])
			t.Logf("%s %v: field peak %.1f from the background", name, sz, p)
			if p > linesFieldPeakMax {
				t.Errorf("%s %v: the fields reach %.1f from the background, want ≤ %v", name, sz, p, linesFieldPeakMax)
			}
		}
		col := linesColors(canvas{pal: th.Palette, r: &stats.Report{}})
		if g := fx.ToHSL(col[4]).H; !(g > 60 && g < 180) {
			t.Errorf("%s: the added field's hue %.0f is not green", name, g)
		}
		if r := fx.ToHSL(col[5]).H; !(r < 20 || r > 320) {
			t.Errorf("%s: the deleted field's hue %.0f is not red", name, r)
		}
	}
}
