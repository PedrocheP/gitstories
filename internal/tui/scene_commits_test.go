package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Contrast, flash and fit checks of the
// commits scene.

import (
	"fmt"
	"math"
	"testing"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// onlyMonth is a report whose commits all fall in one month (0 = January).
func onlyMonth(m, n int) stats.Report {
	r := sampleReport()
	r.Months = [12]int{}
	r.Months[m] = n
	return r
}

func TestCommitsSceneKeepsTextReadable(t *testing.T) {
	t.Parallel()
	checkSceneContrast(t, "commits", []sceneVariant{
		{"sample", "commits", sampleReport(), nil},
		{"one", "commits", oneCommit(), nil},
		{"wide", "commits", wideReport(), nil},
	})
}

func TestCommitsSceneDoesNotFlash(t *testing.T) {
	t.Parallel()
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		for _, sz := range [][2]int{{80, 24}, {120, 40}} {
			sub(t, fmt.Sprintf("%s/%dx%d", thName, sz[0], sz[1]), func(t *testing.T) {
				worst := checkSceneFlash(t, sceneVariant{"sample", "commits", sampleReport(), nil}, kv, sz[0], sz[1], 3)
				t.Logf("commits %v: worst %d swings/s", sz, worst)
			})
		}
	}
}

func TestCommitsSceneFitsEverySize(t *testing.T) { checkSceneFits(t, "commits") }
func TestCommitsSceneStatic(t *testing.T)        { checkSceneStatic(t, "commits", sampleReport()) }
func TestCommitsSceneDeterministic(t *testing.T) { checkSceneDeterministic(t, "commits") }

// TestCommitsBarsFollowMonths: each month's bar is as tall as its commits
// (the busiest the tallest, an empty month a stub), and grows in with the
// story.
func TestCommitsBarsFollowMonths(t *testing.T) {
	t.Parallel()
	r := sampleReport()
	_, _, _, hs := growthBars(&r, 200, 120)
	top, _ := busiestMonth(&r)
	for m, h := range hs {
		want := 120 * (0.06 + 0.66*float64(r.Months[m])/float64(r.Months[top]))
		if math.Abs(h-want) > 1e-9 {
			t.Errorf("month %d (%d commits): bar %.1f px, want %.1f", m, r.Months[m], h, want)
		}
	}
	// On screen: in a report with commits in May only, May's bar stands
	// tall and lit at its top, a quiet month's is a stub.
	th := kvTheme(t, darkKV)
	m := sceneModel(onlyMonth(4, 30), th, Options{}, 120, 40)
	i := storyIndex(t, m, "commits")
	m.enter(i)
	c := m.canvasFor(i, 1)
	col := growthColors(c)
	cv := fx.NewCanvas(120, 40, m.base())
	paintGrowth(c, cv, col)
	x0, step, baseY, hs := growthBars(c.r, 120, 80)
	if hs[4] < 50 || hs[0] > 6 {
		t.Fatalf("bars %v", hs)
	}
	litTop := func(mon int) (lit, above bool) {
		x := int(x0 + (float64(mon)+0.5)*step)
		p, _ := cv.Pixel(x, int(baseY-hs[mon])+1)
		q, _ := cv.Pixel(x, int(baseY-hs[mon])-3)
		return p == col[3], q == col[3]
	}
	if lit, above := litTop(7); !lit || above {
		t.Errorf("a quiet month's stub is not lit where it ends: %v %v", lit, above)
	}
	// Half-way into the story, May's bar is still growing.
	half := m.canvasFor(i, 0.2)
	cv2 := fx.NewCanvas(120, 40, m.base())
	paintGrowth(half, cv2, col)
	x := int(x0 + 4.5*step)
	if p, _ := cv2.Pixel(x, int(baseY-hs[4])+1); p == col[3] {
		t.Error("May's bar is fully grown at the start of the story")
	}
	// The motif is that bar, in green.
	mo := growthMotif(c, 120, 40, col)
	if math.Abs(mo.X-(x0+4.5*step)) > 1e-9 || mo.Color != th.Palette.Green {
		t.Errorf("motif %+v", mo)
	}
}

// TestCommitsToStreakBlinds: the skyline hands over to the fire through
// blinds whose edges glow in the fire's orange; and back.
func TestCommitsToStreakBlinds(t *testing.T) {
	t.Parallel()
	for _, kv := range []map[string]string{darkKV, lightKV} {
		th := kvTheme(t, kv)
		m := sceneModel(sampleReport(), th, Options{}, 120, 40)
		l, frames, ends := playLink(t, m, "commits", 1)
		if l.Kind != fx.KindBlinds || l.To.Color != th.Palette.Orange {
			t.Errorf("commits → streak: %v, rim %v", l.Kind, l.To.Color)
		}
		if frames < 20 || frames > 31 || !ends {
			t.Errorf("%d frames, ends on the incoming screen: %v", frames, ends)
		}
		back, _, ends := playLink(t, m, "streak", -1)
		if back.Kind != fx.KindBlinds || back.To.Color != th.Palette.Green || !ends {
			t.Errorf("back: %v rim %v ends %v", back.Kind, back.To.Color, ends)
		}
	}
}

func BenchmarkSceneCommits(b *testing.B)        { benchScene(b, "commits", 1) }
func BenchmarkSceneCommitsGrowing(b *testing.B) { benchScene(b, "commits", 0.4) }
