package tui

import (
	"fmt"
	"math"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// 7 · Top projects

var projectsPage = story{id: "projects", render: projectsStory, scene: &projectsScene}

// projectsScene is "orbit" (docs/ART-DIRECTION.md, 7): your top project is
// a glowing gold sun in the left margin, the others are planets on
// elliptical orbits around it (the sun at one focus, so the orbits sweep
// out to the right across the screen), bigger the more commits they had,
// lit on the side that faces the sun, turning slowly, over a violet
// nebula. The sun is the motif: the languages' biggest blob turns into it.
var projectsScene = Scene{Name: "orbit", Colors: orbitColors, Paint: paintOrbit, Motif: orbitMotif}

func init() {
	// Stripes sweep over to the lines story (rim in its own colour).
	sceneLinks[[2]string{"projects", "lines"}] = linkSpec{fx.KindStripes, 0.4}
}

// orbitMaxPlanets is how many projects get a planet besides the sun.
const orbitMaxPlanets = 7

// orbitColors: the sun, its white-hot core, its corona, deep space, the
// nebula and the orbit rings.
func orbitColors(c canvas) []fx.RGB {
	p := c.pal
	violet := fx.Blend(p.Blue, p.Magenta, 0.45)
	var deep, nebula fx.RGB
	if p.Dark() {
		deep, nebula = fx.Tone(fx.Shift(p.Blue, 15), -0.6, 0.6), fx.Tone(violet, -0.42, 0.7)
	} else {
		deep, nebula = fx.Blend(p.Base, fx.Shift(p.Blue, 20), 0.45), fx.Blend(p.Base, violet, 0.6)
	}
	return []fx.RGB{
		p.Yellow,
		fx.Brighten(p.Yellow, 0.5),
		fx.Blend(p.Yellow, p.Orange, 0.45),
		deep,
		nebula,
		fx.Blend(fx.Blend(p.Blue, p.Cyan, 0.4), p.Fg, 0.35),
	}
}

// planetColors are the planets' colours, cool blues and violets, in turn.
func planetColors(p *fx.Palette) []fx.RGB {
	return []fx.RGB{
		p.Blue,
		p.Magenta,
		p.Cyan,
		fx.Blend(p.Blue, p.Magenta, 0.5),
		fx.Blend(p.Cyan, p.Blue, 0.5),
		fx.Shift(p.Magenta, -20),
		fx.Brighten(p.Blue, 0.25),
	}
}

// orbitSun is where the sun stands on a pw×ph-pixel screen and its radius:
// in the middle of the left margin when there is one, else high on the
// left.
func orbitSun(c canvas, pw, ph float64) (x, y, r float64) {
	margin := (pw - float64(c.blockW())) / 2
	if margin >= 24 {
		r = math.Min(math.Max(0.3*margin, 4), 0.13*ph)
		return margin * 0.45, ph * 0.5, r
	}
	r = math.Max(4, 0.1*ph)
	return pw * 0.1, ph * 0.16, r
}

// orbitPlanet is one project's planet and its orbit.
type orbitPlanet struct {
	cx, cy, rx, ry float64 // the orbit (an ellipse)
	x, y, r        float64 // the planet, now
}

// orbitPlanets are the projects after the top one, at c's clock: each on
// its own ellipse with the sun at the left focus, perihelion close to the
// sun and aphelion further out to the right the lower it ranks, its size
// by its commits against the top project's.
func orbitPlanets(c canvas, ps []stats.Project, pw, ph, sx, sy, sr float64) []orbitPlanet {
	if len(ps) < 2 {
		return nil
	}
	top := float64(max(ps[0].Commits, 1))
	n := min(len(ps)-1, orbitMaxPlanets)
	far := math.Max(pw-sx-3, sr*4)
	in := fx.OutCubic(phase(c.t, 0, 0.8))
	out := make([]orbitPlanet, n)
	for k := range n {
		f := float64(k+1) / float64(n)
		if n == 1 {
			f = 0.6
		}
		q := sr * (1.9 + 0.8*float64(k))        // closest to the sun
		Q := math.Max(fx.Lerp(sr*3, far, f), q) // furthest
		rx := (q + Q) / 2
		ry := math.Min(math.Sqrt(q*Q), 0.46*ph)
		cx := sx + (Q-q)/2
		// Inner planets turn faster: 0.03 turns a second down to 0.01.
		speed := math.Max(0.01, 0.03*math.Pow(sr*2.5/rx, 0.8))
		speed = math.Min(speed, 0.03)
		start := math.Mod(float64(c.seed%1000)/1000+float64(k)*0.618, 1)
		turn := start + speed*c.clock + (1-in)*0.15
		pt := fx.OrbitPoint(cx, sy, rx, ry, turn)
		share := math.Sqrt(math.Max(float64(ps[k+1].Commits), 0) / top)
		r := math.Min(math.Max(sr*0.62*share, 1.6), sr*0.75)
		out[k] = orbitPlanet{cx: cx, cy: sy, rx: rx, ry: ry, x: pt.X, y: pt.Y, r: r * (0.3 + 0.7*in)}
	}
	return out
}

// orbitActive is the projects with commits this year, most first.
func orbitActive(r *stats.Report) []stats.Project {
	var out []stats.Project
	for _, p := range r.Projects {
		if p.Commits > 0 {
			out = append(out, p)
		}
	}
	return out
}

func paintOrbit(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	sun, core, corona, deep, nebula, ring := col[0], col[1], col[2], col[3], col[4], col[5]
	sx, sy, sr := orbitSun(c, pw, ph)
	in := fx.OutCubic(phase(c.t, 0, 0.6))
	// Space: warm near the sun, violet, then deep blue.
	fx.RadialGradient(cv, sx, sy, math.Max(pw, ph)*1.05, fx.Stops{fx.Blend(nebula, corona, 0.35), nebula, deep, deep}, 1)
	// Two nebula clouds drifting very slowly on the right.
	pal := c.pal
	drift := 0.3 * c.clock
	fx.Glow(cv, pw*0.78+math.Sin(drift/40)*pw*0.03, ph*0.25, math.Max(pw, ph)*0.32, fx.Blend(nebula, pal.Magenta, 0.5), 0.35)
	fx.Glow(cv, pw*0.62, ph*0.85+math.Cos(drift/50)*ph*0.04, math.Max(pw, ph)*0.28, fx.Blend(deep, pal.Cyan, 0.45), 0.3)
	fx.Starfield(cv, c.seed, c.clock, 0.018, fx.Blend(pal.Fg, pal.Cyan, 0.2))

	ps := orbitActive(c.r)
	planets := orbitPlanets(c, ps, pw, ph, sx, sy, sr)
	for _, p := range planets {
		fx.XCOrbit(cv, p.cx, p.cy, p.rx, p.ry, 1, ring, 0.5*in)
	}
	if len(planets) == 0 { // a lone sun still gets a belt of dust around it
		fx.XCOrbit(cv, sx+sr, sy, sr*3.5, sr*2.4, 1, ring, 0.4*in)
	}

	// The sun: a wide halo, a corona breathing very slowly, a hot core.
	r := sr * (0.4 + 0.6*in)
	fx.Glow(cv, sx, sy, r*4.5, sun, 0.5)
	fx.Glow(cv, sx, sy, r*2.2, corona, 0.6)
	fx.Ring(cv, sx, sy, r*1.3, r*0.35, corona, 0.22+0.1*fx.Breathe(c.clock, 0.1))
	fx.Disc(cv, sx, sy, r, sun, 1)
	fx.Glow(cv, sx-r*0.15, sy-r*0.15, r*0.85, core, 0.85)

	cols := planetColors(pal)
	for k, p := range planets {
		pc := cols[k%len(cols)]
		fx.XCSphere(cv, p.x, p.y, p.r, sx-p.x, sy-p.y, fx.Brighten(pc, 0.15), fx.Tone(pc, -0.32, 0.8), 1)
		if k == 0 && p.r >= 3 { // the runner-up wears a ring
			fx.XCOrbit(cv, p.x, p.y, p.r*2, p.r*0.55, 1, fx.Blend(pc, pal.Fg, 0.4), 0.8)
		}
	}
}

// orbitMotif is the sun, where it stands once the story has come in.
func orbitMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	x, y, r := orbitSun(c, float64(w), float64(2*h))
	return fx.Motif{X: x, Y: y, R: r, Color: col[0]}
}

func projectsStory(c canvas) string {
	t, r := c.txt.Projects, c.r
	var active []stats.Project
	for _, p := range r.Projects {
		if p.Commits > 0 {
			active = append(active, p)
		}
	}
	shown := active[:min(len(active), min(5, max(3, c.h-8)))]
	cells := make([][]string, len(shown))
	for i, p := range shown {
		commits := fmt.Sprintf(t.Commits, c.num(p.Commits))
		if p.Commits == 1 {
			commits = t.CommitsOne
		}
		cells[i] = []string{fg(c.th.Number).Bold(true).Render(fmtFloat1(p.Percent) + "%"), fg(c.th.Muted).Render(commits)}
		if p.Clones > 1 {
			cells[i] = append(cells[i], fg(c.th.Muted).Render(fmt.Sprintf(t.Clones, c.num(p.Clones))))
		}
	}
	values := columns(cells)
	rows := make([]barRow, len(shown))
	for i, p := range shown {
		rows[i] = barRow{label: clean(p.Name), frac: p.Percent / 100, value: values[i]}
	}
	var more string
	if n := len(active) - len(shown); n > 0 {
		more = fg(c.th.Muted).Render(fmt.Sprintf(t.More, c.num(n)))
	}
	return stack(c.h,
		center(c.w, c.heading(t.Title)),
		centerBlock(c.w, c.barRows(rows, c.blockW(), phase(c.t, 0.05, 0.9))),
		center(c.w, more),
		c.note(t.Why),
	)
}
