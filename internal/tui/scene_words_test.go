package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Contrast, flash and fit checks of the
// words cloud.

import (
	"fmt"
	"math"
	"testing"
	"unicode"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// TestCloudKeepsTextReadable: the words cloud keeps every text cell at
// 4.5:1 (3:1 for bars) against everything around it.
func TestCloudKeepsTextReadable(t *testing.T) {
	t.Parallel()
	measureContrast(t, "cloud", cloudVariants())
}

// TestCloudWordsStayFaintAndOffTheCard: the drifting words are decoration.
// Every letter the scene draws sits at least cloudClear-0.5 rows (two
// columns = one row) from any text, so never on the card or its soft
// edge, and stands out from its own cell by at most 2:1, far under the
// 4.5:1 of real text, so it cannot pass for content. And they do show.
func TestCloudWordsStayFaintAndOffTheCard(t *testing.T) {
	t.Parallel()
	for name, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV, "dim": dimKV} {
		th := kvTheme(t, kv)
		for _, sz := range sceneSizes {
			w, h := sz[0], sz[1]
			for _, v := range cloudVariants() {
				m := sceneModel(v.r, th, Options{}, w, h)
				i := storyIndex(t, m, "words")
				m.enter(i)
				letters := 0
				for _, clock := range []float64{0, 7.7, 31, 95.5} {
					m.pos, m.clock = 1, clock
					got := fx.Inspect(m.Render(), w, h, fx.ToRGB(th.Text), fx.ToRGB(th.Background))
					plain, _ := m.layout(m.stories[i], m.canvasFor(i, 1))
					want := fx.Inspect(plain, w, h, fx.ToRGB(th.Text), fx.ToRGB(th.Background))
					for j, g := range got {
						if want[j].Solid {
							continue
						}
						rs := []rune(g.Text)
						if len(rs) != 1 || !unicode.IsLetter(rs[0]) {
							continue
						}
						letters++
						x, y := j%w, j/w
						where := fmt.Sprintf("%s %v %s clock %v: %q at %d,%d", name, sz, v.name, clock, g.Text, x, y)
						if r := fx.Contrast(g.Fg, g.Bg); r > 2 {
							t.Errorf("%s stands out %.2f:1: too strong for decoration", where, r)
						}
						for k, l := range want {
							if !l.Solid {
								continue
							}
							dx, dy := float64(k%w-x)/2, float64(k/w-y)
							if d := math.Hypot(dx, dy); d < cloudClear-0.5 {
								t.Fatalf("%s is %.1f rows from text %q", where, d, l.Text)
							}
						}
					}
				}
				if sz[0] >= 120 && len(v.r.Words.Top) > 0 && letters == 0 {
					t.Errorf("%s %v %s: no drifting word at all", name, sz, v.name)
				}
			}
		}
	}
}

func TestCloudDoesNotFlash(t *testing.T) { flashCheck(t, cloudVariants()) }

func TestCloudFitsEverySize(t *testing.T) {
	reports := map[string]stats.Report{"wide": wideReport(), "weird": weirdReport()}
	for _, v := range cloudVariants() {
		reports[v.name] = v.r
	}
	fitCheck(t, "words", reports)
}

func TestCloudIsDeterministic(t *testing.T) { deterministicCheck(t, cloudVariants()) }

func TestCloudOffAndReducedAreStatic(t *testing.T) { staticCheck(t, cloudVariants()) }

// TestCloudLinks: Lines dissolves into the cloud, the cloud opens onto
// Vs last year in blinds; both lengths in range.
func TestCloudLinks(t *testing.T) {
	t.Parallel()
	for pair, kind := range map[[2]string]fx.Kind{{"lines", "words"}: fx.KindDissolve, {"words", "vs-last-year"}: fx.KindBlinds} {
		s, ok := sceneLink(pair[0], pair[1])
		if !ok || s.kind != kind || s.time < fx.MinLinkTime || s.time > fx.MaxLinkTime {
			t.Errorf("%v: %+v %v, want %v", pair, s, ok, kind)
		}
	}
}

// BenchmarkSceneWords is the settled cloud at 200×60 with ten words.
func BenchmarkSceneWords(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(cloudVariants()[1].r, th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "words"))
	m.pos, m.clock = 1, 5.5
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}
