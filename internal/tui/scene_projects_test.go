package tui

// Run time: the heavy checks here (contrast, flashing, fitting) are split into
// parallel subtests per theme and size, so every core has work under -race;
// the checks themselves are unchanged. Contrast, flash and fit checks of the
// projects scene.

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// projReport is the sample report with other projects.
func projReport(ps ...stats.Project) stats.Report {
	r := sampleReport()
	r.Projects = ps
	return r
}

// projectVariants are the projects story's edge cases: the sample, a lone
// project (a sun without planets), two, very many, huge numbers and
// strange names.
func projectVariants() []waveCVariant {
	var many []stats.Project
	for i := range 30 {
		many = append(many, stats.Project{Name: fmt.Sprintf("p%d", i), Commits: 300 - 9*i, Percent: 3.3})
	}
	return []waveCVariant{
		{"sample", "projects", sampleReport()},
		{"one", "projects", projReport(stats.Project{Name: "solo", Commits: 7, Percent: 100}, stats.Project{Name: "idle"})},
		{"two", "projects", projReport(stats.Project{Name: "a", Commits: 90, Percent: 90}, stats.Project{Name: "b", Commits: 10, Percent: 10})},
		{"many", "projects", projReport(many...)},
		{"wide", "projects", wideReport()},
		{"names", "projects", projReport(stats.Project{Name: "日本語", Commits: 3, Percent: 75}, stats.Project{Name: strings.Repeat("x", 90), Commits: 1, Percent: 25})},
	}
}

func TestProjectsSceneKeepsTextReadable(t *testing.T) {
	t.Parallel()
	waveCContrast(t, "orbit", projectVariants())
}

func TestProjectsSceneDoesNotFlash(t *testing.T) {
	t.Parallel()
	for thName, kv := range map[string]map[string]string{"dark": darkKV, "light": lightKV} {
		th := kvTheme(t, kv)
		for _, v := range []waveCVariant{projectVariants()[0], projectVariants()[3]} {
			for _, sz := range [][2]int{{80, 24}, {120, 40}} {
				sub(t, fmt.Sprintf("%s/%s/%dx%d", thName, v.name, sz[0], sz[1]), func(t *testing.T) {
					worst := waveCFlash(t, v, th, sz[0], sz[1])
					t.Logf("orbit %s %v: worst %d swings/s", v.name, sz, worst)
					if worst > 2*fx.MaxHz {
						t.Errorf("orbit %s %v: %d swings in a second", v.name, sz, worst)
					}
				})
			}
		}
	}
}

func TestProjectsSceneFitsEverySize(t *testing.T) { waveCFits(t, projectVariants()) }

func TestProjectsSceneOffAndReducedAreStatic(t *testing.T) { waveCStatic(t, projectVariants()) }

func TestProjectsSceneIsDeterministic(t *testing.T) { waveCDeterministic(t, projectVariants()) }

// TestOrbitPlanets: the top project is the sun, every other active project
// (up to orbitMaxPlanets) a planet, bigger with more commits, further out
// the lower it ranks, turning 0.01–0.03 turns a second.
func TestOrbitPlanets(t *testing.T) {
	t.Parallel()
	th := kvTheme(t, darkKV)
	for _, v := range projectVariants() {
		m := sceneModel(v.r, th, Options{}, 200, 60)
		c := m.canvasFor(storyIndex(t, m, "projects"), 1)
		c.clock = 20
		ps := orbitActive(c.r)
		sx, sy, sr := orbitSun(c, 200, 120)
		if sx < 0 || sx > 200 || sy < 0 || sy > 120 || !(sr >= 4) {
			t.Fatalf("%s: sun at %v,%v r %v", v.name, sx, sy, sr)
		}
		pl := orbitPlanets(c, ps, 200, 120, sx, sy, sr)
		if want := min(max(len(ps)-1, 0), orbitMaxPlanets); len(pl) != want {
			t.Fatalf("%s: %d planets, want %d", v.name, len(pl), want)
		}
		for k, p := range pl {
			if math.IsNaN(p.x) || math.IsNaN(p.y) || !(p.r > 0) || p.r > sr {
				t.Fatalf("%s: planet %d is %+v (sun %v)", v.name, k, p, sr)
			}
			if k > 0 {
				if p.rx <= pl[k-1].rx {
					t.Errorf("%s: planet %d is not further out than %d", v.name, k, k-1)
				}
				if ps[k+1].Commits < ps[k].Commits && p.r > pl[k-1].r {
					t.Errorf("%s: planet %d has fewer commits but is bigger", v.name, k)
				}
			}
		}
		c2 := c
		c2.clock += 1
		for k, p := range orbitPlanets(c2, ps, 200, 120, sx, sy, sr) {
			// One second at 0.03 turns/s at most: under a fifth of the
			// orbit's circumference.
			if d := math.Hypot(p.x-pl[k].x, p.y-pl[k].y); d > 2*math.Pi*p.rx*0.031 {
				t.Errorf("%s: planet %d moved %.1f px in a second", v.name, k, d)
			}
		}
	}
}

// TestProjectsToLinesLink: the orbit hands over to the lines story with
// stripes, both ways.
func TestProjectsToLinesLink(t *testing.T) {
	t.Parallel()
	for _, pair := range [][2]string{{"projects", "lines"}, {"lines", "projects"}} {
		s, ok := sceneLink(pair[0], pair[1])
		if !ok || s.kind != fx.KindStripes || s.time < fx.MinLinkTime || s.time > fx.MaxLinkTime {
			t.Errorf("%v: %+v %v", pair, s, ok)
		}
	}
	if s, ok := sceneLink("languages", "projects"); !ok || s.kind != fx.KindMorph {
		t.Errorf("languages → projects: %+v %v", s, ok)
	}
}

// BenchmarkSceneOrbit is a settled projects story at 200×60.
func BenchmarkSceneOrbit(b *testing.B) {
	waveCBench(b, sampleReport(), "projects")
}

// BenchmarkSceneOrbitMany is the most planets there can be.
func BenchmarkSceneOrbitMany(b *testing.B) {
	waveCBench(b, projectVariants()[3].r, "projects")
}

// BenchmarkSceneLiquidToOrbit is the morph from the biggest blob into the
// sun, mid-way, with the orbit coming in.
func BenchmarkSceneLiquidToOrbit(b *testing.B) {
	th := kvTheme(b, darkKV)
	m := sceneModel(sampleReport(), th, Options{}, 200, 60)
	m.enter(storyIndex(b, m, "languages"))
	m.pos, m.clock = 1, 5.5
	nm, _ := m.goTo(m.idx + 1)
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
