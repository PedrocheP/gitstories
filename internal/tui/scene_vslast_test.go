package tui

import (
	"math"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// xdVs is the sample report with this year's and last year's commits set.
func xdVs(now, prev int) stats.Report {
	r := sampleReport()
	r.Totals.Commits, r.PreviousYear.Commits = now, prev
	pct := 0.0
	if prev > 0 {
		pct = 100 * float64(now-prev) / float64(prev)
	}
	r.PreviousYear.CommitsChangePct = &pct
	return r
}

// TestVsLastMountains: each mountain is as tall as its year's commits (the
// taller one won; a tie stands level), a tiny year still shows, and with no
// commits last year there is a single mountain. The sun stands over the
// winner and the transition carries the winner's summit.
func TestVsLastMountains(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	const w, h = 120, 40
	pw, ph := float64(w), float64(2*h)
	for _, tc := range []struct {
		now, prev   int
		ghost       bool
		ghostTaller bool
	}{
		{300, 210, true, false},
		{120, 400, true, true},
		{300, 300, true, false},
		{9999999, 1, true, false},
		{1, 9999999, true, true},
		{300, 0, false, false},
	} {
		m := sceneModel(xdVs(tc.now, tc.prev), th, Options{}, w, h)
		i := storyIndex(t, m, "vs-last-year")
		c := m.canvasFor(i, 1)
		ghost, ok, now := vsLastPeaks(c, pw, ph)
		if ok != tc.ghost {
			t.Fatalf("%d vs %d: ghost %v", tc.now, tc.prev, ok)
		}
		if now.h < ph*0.08 || now.h > ph*0.71 {
			t.Errorf("%d vs %d: this year's mountain %v px tall", tc.now, tc.prev, now.h)
		}
		if ok {
			want := float64(tc.now) / float64(tc.prev)
			got := now.h / ghost.h
			if want > 0.12 && want < 1/0.12 && math.Abs(got-want) > 1e-9 {
				t.Errorf("%d vs %d: heights %v and %v, ratio %v, want %v", tc.now, tc.prev, now.h, ghost.h, got, want)
			}
			if (ghost.h > now.h) != tc.ghostTaller || ghost.h < ph*0.07 {
				t.Errorf("%d vs %d: ghost %v, now %v", tc.now, tc.prev, ghost.h, now.h)
			}
			// The ridge reaches exactly the summit.
			if y := ghost.ridge(1, ph)(ghost.x); math.Abs(y-(ph-ghost.h)) > 1e-9 {
				t.Errorf("ghost summit at %v, want %v", y, ph-ghost.h)
			}
		}
		winner := now
		if ok && tc.ghostTaller {
			winner = ghost
		}
		mo := vsLastMotif(c, w, h, vsLastColors(c))
		if mo.X != winner.x || mo.Y != ph-winner.h || mo.Color != vsLastColors(c)[0] {
			t.Errorf("%d vs %d: motif %+v, winner %+v", tc.now, tc.prev, mo, winner)
		}
		if sx, _, _ := vsLastSun(c, pw, ph); (sx < pw/2) != (winner.x < pw/2) {
			t.Errorf("%d vs %d: sun at %v, winner at %v", tc.now, tc.prev, sx, winner.x)
		}
		// This year's mountain rises with the counter.
		if _, _, early := vsLastPeaks(m.canvasFor(i, 0.1), pw, ph); !(early.h < now.h) {
			t.Errorf("%d vs %d: the mountain does not rise in", tc.now, tc.prev)
		}
	}
}

// TestVsLastLinksToSummary: the winner's summit morphs into the summary,
// in gold, within 350–500 ms, and ends on the summary's own screen.
func TestVsLastLinksToSummary(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 120, 40)
	vi := storyIndex(t, m, "vs-last-year")
	// The summary has no scene in this wave: give it one to see the link.
	si := storyIndex(t, m, "summary")
	sc := vsLastScene
	m.stories = append([]story(nil), m.stories...)
	m.stories[si].scene = &sc
	m.enter(vi)
	m.pos, m.clock = 1, 3
	nm, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
	m = nm.(Model)
	l := m.trans.link
	c := m.canvasFor(vi, 1)
	if !m.trans.active || l.Kind != fx.KindMorph || l.From.Color != vsLastColors(c)[0] {
		t.Fatalf("transition %v from %+v", l.Kind, l.From)
	}
	if d := l.Duration(); d < 0.35 || d > 0.5 {
		t.Errorf("duration %v", d)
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
		t.Error("did not end on the summary's screen")
	}
}

// BenchmarkVsLastScene is the settled mountains at 200×60.
func BenchmarkVsLastScene(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "vs-last-year"))
	m.pos, m.clock = 1, 5.5
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}

// BenchmarkVsLastSceneEntering is the mountains rising, from the rain
// through the blinds, mid-way (no words: lines is next to it).
func BenchmarkVsLastSceneEntering(b *testing.B) {
	th := kvTheme(b, darkKV)
	r := sampleReport()
	r.Words = stats.Words{}
	m := sceneModel(r, th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "lines"))
	m.pos, m.clock = 1, 5.5
	nm, _ := m.goTo(m.idx + 1)
	m = nm.(Model)
	m.pos, m.trans.elapsed = 0.5, m.trans.link.Duration()/2
	m = m.withHold()
	if !m.trans.active || m.trans.link.Kind != fx.KindBlinds {
		b.Fatal("no blinds")
	}
	b.ReportAllocs()
	for b.Loop() {
		_ = m.Render()
	}
}
