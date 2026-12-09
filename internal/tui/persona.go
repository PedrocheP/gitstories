package tui

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// 5 · Persona

var personaPage = story{id: "persona", render: personaStory, scene: &personaScene}

// personaScene is "stage" (docs/ART-DIRECTION.md, 5): the persona's name
// is revealed on a theatre stage. A curtain rises (the reveal), two
// spotlights from lamps above the screen sweep slowly over the name, rings
// of light ripple out from its card, and once the name is typed sparse
// confetti drifts down, pastel near the text and vivid far from it. Side
// drapes and a valance frame it all. Every persona has its own colour world
// (stageColors) and its own set piece (paintStageSky, paintStageFloor):
// night owl indigo with a moon and stars, early bird a sunrise, weekend
// warrior neon with a synthwave floor, streak machine a red-orange
// sunburst, code surgeon a clinical cyan grid with a heartbeat line,
// steady shipper green with crates rolling along a conveyor.
var personaScene = Scene{Name: "stage", Colors: stageColors, Paint: paintStage, Motif: stageMotif}

func init() {
	// The sun or moon of the day's sky becomes the spotlight on the name
	// (docs/ART-DIRECTION.md, 4 → 5).
	sceneLinks[[2]string{"rhythm", "persona"}] = linkSpec{fx.KindMorph, 0.45}
	// The spotlight becomes the biggest language blob (5 → 6).
	sceneLinks[[2]string{"persona", "languages"}] = linkSpec{fx.KindMorph, 0.45}
}

// stageColors: backdrop top, backdrop low, the light, two ring colours (the
// neon pair for the weekend warrior) and the drapes, by persona.
func stageColors(c canvas) []fx.RGB {
	p := c.pal
	switch personaID(c) {
	case stats.PersonaNightOwl:
		indigo := fx.Shift(p.Blue, 25)
		return []fx.RGB{
			fx.Tone(indigo, -0.45, 0.9),
			fx.Tone(fx.Blend(p.Blue, p.Magenta, 0.4), -0.3, 0.9),
			fx.Brighten(fx.Blend(p.Fg, p.Blue, 0.25), 0.2),
			indigo,
			fx.Blend(p.Blue, p.Magenta, 0.5),
			fx.Tone(fx.Shift(p.Blue, 35), -0.32, 0.8),
		}
	case stats.PersonaEarlyBird:
		return []fx.RGB{
			fx.Tone(fx.Blend(p.Magenta, p.Red, 0.4), -0.12, 1),
			fx.Brighten(fx.Blend(p.Orange, p.Yellow, 0.3), 0.1),
			fx.Brighten(p.Yellow, 0.45),
			p.Orange,
			fx.Blend(p.Magenta, p.Orange, 0.5),
			fx.Tone(fx.Blend(p.Red, p.Magenta, 0.3), -0.2, 1),
		}
	case stats.PersonaWeekendWarrior:
		return []fx.RGB{
			fx.Tone(fx.Blend(p.Magenta, p.Blue, 0.3), -0.52, 1),
			fx.Tone(p.Magenta, -0.4, 1),
			fx.Brighten(p.Magenta, 0.3),
			fx.Tone(p.Magenta, 0, 1.3),
			fx.Tone(p.Cyan, 0, 1.3),
			fx.Tone(p.Magenta, -0.42, 0.9),
		}
	case stats.PersonaStreakMachine:
		return []fx.RGB{
			fx.Tone(p.Red, -0.32, 1.1),
			fx.Blend(p.Red, p.Orange, 0.5),
			fx.Brighten(p.Orange, 0.35),
			p.Orange,
			p.Red,
			fx.Tone(p.Red, -0.2, 1),
		}
	case stats.PersonaCodeSurgeon:
		white := fx.Brighten(fx.Blend(p.Cyan, p.Fg, 0.3), 0.6)
		return []fx.RGB{
			fx.Tone(p.Cyan, -0.18, 0.6),
			fx.Blend(p.Cyan, white, 0.5),
			white,
			p.Cyan,
			fx.Brighten(p.Cyan, 0.45),
			fx.Brighten(fx.Tone(p.Cyan, 0, 0.5), 0.45),
		}
	}
	return []fx.RGB{ // steady shipper
		fx.Tone(p.Green, -0.38, 0.9),
		fx.Tone(fx.Blend(p.Green, p.Cyan, 0.3), -0.2, 1),
		fx.Brighten(p.Green, 0.45),
		p.Green,
		fx.Shift(p.Green, 30),
		fx.Tone(p.Green, -0.28, 0.9),
	}
}

// stageSpot is where the light falls: the centre and half sizes (pixels)
// of the persona's text, settled, on a w×h-cell screen.
func stageSpot(c canvas, w, h int) (cm contentMap, x, y, hx, hy float64) {
	cm = settledContent(c, w, h, personaStory)
	if cm.top > cm.bottom {
		return cm, float64(w) / 2, float64(h), float64(w) / 6, float64(h) / 4
	}
	x = float64(cm.left+cm.right+1) / 2
	y = float64(cm.top + cm.bottom + 1)
	return cm, x, y, float64(cm.right-cm.left+1) / 2, float64(cm.bottom - cm.top + 1)
}

// stageFloor is the stage's front edge (pixels): below the text, low on
// the screen.
func stageFloor(ph, y, hy float64) float64 {
	return math.Min(math.Max(y+hy+ph*0.1, ph*0.74), ph-4)
}

func paintStage(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	top, low, light, ringA, ringB, drape := col[0], col[1], col[2], col[3], col[4], col[5]
	id := personaID(c)
	cm, sx, sy, hx, hy := stageSpot(c, cv.W, cv.H)
	floorY := stageFloor(ph, sy, hy)
	rise := fx.InOutCubic(phase(c.t, 0, 0.6)) // the curtain goes up
	lit := fx.OutCubic(phase(c.t, 0.15, 0.7)) // and the lights come on

	// The backdrop, the persona's own sky, the floor and its set piece.
	fx.LinearGradient(cv, 0, 0, 0, floorY, fx.Stops{top, low}, 1)
	paintStageSky(c, id, cv, col, sx, sy, hx, hy, floorY, rise)
	floor := fx.Tone(low, -0.14, 0.9)
	fx.Box(cv, -1, floorY, pw+1, ph+1, floor, 1)
	fx.Box(cv, -1, floorY-0.6, pw+1, floorY+0.9, fx.Blend(light, low, 0.45), 0.7)
	paintStageFloor(c, id, cv, col, sx, floorY)

	// The light on the name: a halo, rings rippling out from its card.
	fx.Glow(cv, sx, sy, math.Max(hx, hy)*1.1+ph*0.15, light, 0.45*lit)
	reach := math.Max(pw, ph) * 0.42
	fx.XBRipples(cv, sx, sy, hx, hy, 9, 1.4, c.clock*1.2, reach, []fx.RGB{ringA, ringB}, 0.75*lit)

	// Two spotlights from lamps above the screen, sweeping slowly (±7° in
	// 12 s), and their pools of light on the floor.
	for i, side := range []float64{-1, 1} {
		lx, ly := pw/2+side*pw*0.42, -ph*0.12
		tx, ty := sx+side*hx*0.3, floorY
		swing := 0.12 * math.Sin(2*math.Pi*c.clock/12+float64(i)*2.1)
		s, co := math.Sincos(swing)
		dx, dy := tx-lx, ty-ly
		dx, dy = dx*co-dy*s, dx*s+dy*co
		dist := math.Hypot(dx, dy)
		half := math.Atan2(hx*0.3+8, dist)
		beam := light
		if id == stats.PersonaWeekendWarrior {
			beam = []fx.RGB{ringA, ringB}[i]
		}
		fx.XBCone(cv, lx, ly, lx+dx, ly+dy, half, dist*1.2, beam, 0.5*lit)
		fx.Glow(cv, lx+dx, ly+dy, math.Max(pw*0.1, 8), beam, 0.55*lit)
	}

	// The frame: side drapes tied back, a festooned valance, and the main
	// curtain rising (folds that stay put, so the reveal never flickers).
	shades := fx.Stops{fx.Tone(drape, -0.12, 1), drape, fx.Tone(drape, 0.08, 1)}
	legW := math.Max(pw*0.07, 5)
	sway := 0.04 * math.Sin(2*math.Pi*0.05*c.clock)
	leg := func(y float64) float64 {
		tie := math.Exp(-math.Pow((y/ph-0.62)/0.16, 2))
		return legW * (1 - (0.45+sway)*tie)
	}
	folds := math.Max(2, math.Round(legW/5))
	fx.XBDrape(cv, 0, leg, 0, ph, folds, shades, 1)
	fx.XBDrape(cv, pw, func(y float64) float64 { return pw - leg(y) }, 0, ph, folds, shades, 1)
	vh := math.Max(ph*0.05, 2.5)
	fx.Box(cv, -1, -1, pw+1, vh, drape, 1)
	scallop := math.Max(vh*0.8, 2.5)
	for x := scallop; x < pw+scallop; x += 2 * scallop {
		fx.Disc(cv, x, vh, scallop, drape, 1)
	}
	if rise < 1 {
		fall := (ph+4)*(1-rise) - 4
		swag := pw / 7
		fx.XBCurtain(cv, 0, pw, func(x float64) float64 {
			return fall - 3*math.Abs(math.Sin(math.Pi*x/swag))
		}, 8, shades, 1)
	}

	paintConfetti(c, cv, cm, phase(c.t, 0.5, 0.8), fx.Stops{light, ringA, ringB})
}

// paintStageSky is the persona's set piece behind the floor.
func paintStageSky(c canvas, id string, cv *fx.Canvas, col []fx.RGB, sx, sy, hx, hy, floorY, rise float64) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	top, low, light, ringA, ringB := col[0], col[1], col[2], col[3], col[4]
	switch id {
	case stats.PersonaNightOwl: // stars and a crescent moon, high on the left
		// Stars twinkle slowly (one breath every 4–20 s), only where the
		// rising curtain has uncovered the sky.
		fall := (ph+4)*(1-rise) - 4
		star := fx.Brighten(light, 0.3)
		for i := range cv.W * cv.H * 3 / 100 {
			var p rand.PCG
			p.Seed(c.seed, uint64(i)+500)
			u := func() float64 { return float64(p.Uint64()>>11) / (1 << 53) }
			x, y := int(u()*float64(cv.W)), int(u()*float64(cv.H))
			hz, low := 0.05+0.2*u(), 0.2+0.3*u()
			g := []rune("··∙∙+*")[int(u()*6)%6]
			a := (low + (1-low)*fx.Breathe(c.clock+u()/hz, hz)) * fx.Smoothstep((float64(2*y)-fall)/4)
			cv.Mark(x, y, g, star, a)
		}
		mx, my := pw*0.18, ph*0.22
		r := math.Max(3, 0.07*math.Min(pw, ph))
		moon := fx.Brighten(fx.Blend(c.pal.Fg, c.pal.Yellow, 0.3), 0.2)
		fx.Glow(cv, mx, my, r*3.2, moon, 0.35)
		fx.Disc(cv, mx, my, r, moon, 1)
		fx.Disc(cv, mx+r*0.45, my-r*0.25, r*0.85, fx.Stops{top, low}.At(my/floorY), 1)
	case stats.PersonaEarlyBird: // the sun comes up behind the stage, its rays round the name
		r := math.Max(4, 0.2*math.Min(pw, ph))
		x, y := sx, floorY-r*0.3+r*1.6*(1-rise)
		sun := fx.Brighten(c.pal.Yellow, 0.3)
		fx.XBRays(cv, x, y, 14, c.clock*0.01, r*1.2, math.Max(pw, ph)*0.65, sun, 0.4)
		fx.Glow(cv, x, y, r*3, ringA, 0.55)
		fx.Disc(cv, x, y, r, sun, 1)
	case stats.PersonaStreakMachine: // a slow sunburst out of the name
		fx.XBRays(cv, sx, sy, 18, c.clock*0.008, math.Max(hx, hy), math.Max(pw, ph), fx.Brighten(ringA, 0.25), 0.5)
	case stats.PersonaCodeSurgeon: // graph paper
		grid := fx.Blend(low, light, 0.5)
		for x := 5.0; x < pw; x += 10 {
			fx.Box(cv, x, 0, x+0.6, floorY, grid, 0.35)
		}
		for y := 5.0; y < floorY; y += 10 {
			fx.Box(cv, 0, y, pw, y+0.6, grid, 0.35)
		}
	case stats.PersonaWeekendWarrior: // two neon halos round the stage
		fx.Glow(cv, pw*0.2, floorY, pw*0.2, ringA, 0.35)
		fx.Glow(cv, pw*0.8, floorY, pw*0.2, ringB, 0.35)
	}
}

// paintStageFloor is the persona's set piece on the floor.
func paintStageFloor(c canvas, id string, cv *fx.Canvas, col []fx.RGB, sx, floorY float64) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	fh := ph - floorY
	light, ringA, ringB := col[2], col[3], col[4]
	switch id {
	case stats.PersonaWeekendWarrior: // a synthwave grid rolling towards you
		const n = 6
		for k := range n {
			s := math.Mod(float64(k)+c.clock*0.25, n) / n
			y := floorY + (fh+2)*s*s
			fx.Box(cv, -1, y, pw+1, y+1, ringA, 0.8*fx.Smoothstep(s*4))
		}
		for j := -8; j <= 8; j++ {
			fx.XBLine(cv, sx+float64(j)*pw*0.02, floorY, sx+float64(j)*pw*0.16, ph+2, 0.9, ringB, 0.55)
		}
	case stats.PersonaCodeSurgeon: // a heartbeat line
		base := floorY + fh*0.55
		amp := math.Min(fh*0.4, 12)
		period := math.Max(pw/3, 30)
		fx.XBTrace(cv, 0, pw, func(x float64) float64 {
			// 1 px a second, its spike a few pixels wide: no point
			// sees the line come and go more than about once a second.
			u := math.Mod(x+c.clock, period) / period
			bump := func(at, w float64) float64 { return math.Exp(-math.Pow((u-at)/w, 2)) }
			return base - amp*(0.15*bump(0.16, 0.03)-0.25*bump(0.25, 0.03)+bump(0.33, 0.03)-0.35*bump(0.41, 0.03)+0.25*bump(0.58, 0.05))
		}, 1.6, ringB, 0.95)
	case stats.PersonaSteadyShipper: // crates rolling along a conveyor
		belt := floorY + fh*0.7
		size := math.Min(math.Max(fh*0.4, 3), 10)
		fx.Box(cv, -1, belt, pw+1, belt+1.5, fx.Tone(ringA, -0.3, 1), 1)
		step := size * 2.4
		for x := math.Mod(c.clock*2, step) - step; x < pw+step; x += step {
			fx.Box(cv, x, belt-size, x+size, belt, fx.Tone(ringA, -0.22, 1), 1)
			fx.Box(cv, x+1, belt-size+1, x+size-1, belt-1, ringA, 1)
			fx.Box(cv, x+size/2-0.6, belt-size+1, x+size/2+0.6, belt-1, light, 0.7)
		}
	default: // a soft footlight glow along the floor's edge
		fx.Glow(cv, sx, floorY, pw*0.35, ringB, 0.3)
	}
}

// stageConfetti are the pieces of the persona's confetti.
var stageConfetti = []rune("▪•◆*+~▴")

// paintConfetti lets sparse confetti drift down the screen once the name is
// typed (on: 0 → 1): slow (about a row a second), swaying, pastel near the
// text and vivid far from it, fading in and out at the screen's ends.
func paintConfetti(c canvas, cv *fx.Canvas, cm contentMap, on float64, stops fx.Stops) {
	if !(on > 0) {
		return
	}
	w, h := float64(cv.W), float64(cv.H)
	n := cv.W * cv.H / 110
	for i := range n {
		var p rand.PCG
		p.Seed(c.seed, uint64(i)+1)
		u := func() float64 { return float64(p.Uint64()>>11) / (1 << 53) }
		x0, y0, speed := u()*w, u()*(h+4), 0.6+0.8*u()
		amp, hz, phi := 0.8+1.2*u(), 0.08+0.1*u(), 2*math.Pi*u()
		glyph := stageConfetti[int(u()*float64(len(stageConfetti)))%len(stageConfetti)]
		hue := stops.At(u())
		y := math.Mod(y0+speed*c.clock, h+4) - 2
		x := x0 + amp*math.Sin(2*math.Pi*hz*c.clock+phi)
		ends := fx.Smoothstep((y+2)/3) * fx.Smoothstep((h+2-y)/3)
		far := fx.Smoothstep((cm.dist(x, y, 12) - 3) / 9)
		col := fx.Blend(fx.Tone(hue, 0.18, 0.5), fx.Tone(hue, 0, 1.3), far)
		splatMark(cv, x, y, glyph, col, on*ends*(0.55+0.35*far))
	}
}

// splatMark is cv.Mark at a fractional cell, its opacity shared among the
// (up to) four cells around it, so a falling piece glides.
func splatMark(cv *fx.Canvas, x, y float64, r rune, col fx.RGB, a float64) {
	if !(a > 0) || math.IsNaN(x) || math.IsNaN(y) {
		return
	}
	fx0, fy0 := math.Floor(x), math.Floor(y)
	ix, iy := int(fx0), int(fy0)
	dx, dy := x-fx0, y-fy0
	cv.Mark(ix, iy, r, col, a*(1-dx)*(1-dy))
	cv.Mark(ix+1, iy, r, col, a*dx*(1-dy))
	cv.Mark(ix, iy+1, r, col, a*(1-dx)*dy)
	cv.Mark(ix+1, iy+1, r, col, a*dx*dy)
}

// stageMotif is the spotlight on the name, in the light's colour.
func stageMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	_, x, y, _, hy := stageSpot(c, w, h)
	return fx.Motif{X: x, Y: y, R: math.Max(hy+4, 6), Color: col[2]}
}

// contentMap is where a story's settled text sits on a w×h-cell screen,
// laid out as Model.layout does (progress bar on row 0, the story centred
// from row 2, the footer on the last row): scenes use it to keep their
// decorations off the text's card.
type contentMap struct {
	w, h  int
	spans [][2]int // per row: first and last column with text; {-1, -1}: none
	// The story's own text (without the bars) as a box of cells; top >
	// bottom when there is none.
	top, bottom, left, right int
}

// contentCache keeps the last few maps (a scene asks for its map on every
// frame, and its settled text does not change while it plays).
var contentCache struct {
	sync.Mutex
	keys [4]contentKey
	maps [4]contentMap
	next int
}

type contentKey struct {
	w, h, cw int
	body     string
}

// settledContent maps the text of render (at its settled t = 1) on a w×h
// screen.
func settledContent(c canvas, w, h int, render func(canvas) string) contentMap {
	if w <= 0 || h <= 0 {
		return contentMap{w: max(w, 0), h: max(h, 0), spans: make([][2]int, max(h, 0)), top: 1, bottom: 0}
	}
	c.t = 1
	k := contentKey{w, h, c.w, render(c)}
	contentCache.Lock()
	defer contentCache.Unlock()
	for i, ck := range contentCache.keys {
		if ck == k && contentCache.maps[i].spans != nil {
			return contentCache.maps[i]
		}
	}
	m := mapContent(k)
	i := contentCache.next
	contentCache.keys[i], contentCache.maps[i] = k, m
	contentCache.next = (i + 1) % len(contentCache.keys)
	return m
}

// mapContent lays out k.body as Model.layout does and maps it. The map is
// never changed once made (settledContent shares it).
func mapContent(k contentKey) contentMap {
	w, h := k.w, k.h
	m := contentMap{w: w, h: h, spans: make([][2]int, h), top: h, bottom: -1, left: w, right: -1}
	for i := range m.spans {
		m.spans[i] = [2]int{-1, -1}
	}
	m.spans[0], m.spans[h-1] = [2]int{0, w - 1}, [2]int{0, w - 1}
	bodyH := h - 3
	if bodyH <= 0 {
		return m
	}
	body := lipgloss.Place(w, bodyH, lipgloss.Center, lipgloss.Center, clip(k.body, k.cw, bodyH))
	for i, l := range strings.Split(body, "\n") {
		if i >= bodyH {
			break
		}
		s := ansi.Strip(l)
		r := strings.TrimRight(s, " ")
		if strings.Trim(r, " ") == "" {
			continue
		}
		a := ansi.StringWidth(s) - ansi.StringWidth(strings.TrimLeft(s, " "))
		b := min(ansi.StringWidth(r)-1, w-1)
		y := i + 2
		m.spans[y] = [2]int{a, b}
		m.top, m.bottom = min(m.top, y), max(m.bottom, y)
		m.left, m.right = min(m.left, a), max(m.right, b)
	}
	return m
}

// dist is how far cell x, y (fractions allowed) is from the nearest text, in
// rows (two columns count as one row), looking at most reach rows up and
// down; +Inf when there is none that close.
func (m contentMap) dist(x, y float64, reach int) float64 {
	best := math.Inf(1)
	yi := int(math.Round(y))
	for yy := max(yi-reach, 0); yy <= min(yi+reach, m.h-1); yy++ {
		s := m.spans[yy]
		if s[0] < 0 {
			continue
		}
		var dx float64
		switch {
		case x < float64(s[0]):
			dx = float64(s[0]) - x
		case x > float64(s[1]):
			dx = x - float64(s[1])
		}
		best = min(best, math.Hypot(dx/2, float64(yy)-y))
	}
	return best
}

func personaID(c canvas) string {
	if _, ok := c.lang.Personas[c.r.Persona.ID]; ok {
		return c.r.Persona.ID
	}
	return stats.PersonaSteadyShipper
}

// personaWhy is the sentence with the number that earned the persona. It
// uses the same strings as the SVG card (i18n.EN.PersonaWhy).
func personaWhy(c canvas) string {
	p, l := c.r.Persona, c.lang
	val := finite(p.Value)
	switch p.Metric {
	case stats.MetricNightShare, stats.MetricMorningShare, stats.MetricWeekendShare:
		return fmt.Sprintf(l.PersonaWhy[p.Metric], pct(val))
	case stats.MetricStreakDays:
		days := int(math.Round(max(0, val)))
		if days == 1 {
			return l.Card.PersonaWhyStreakOne
		}
		return fmt.Sprintf(l.PersonaWhy[stats.MetricStreakDays], fmtInt(days, c.txt.Thousands))
	case stats.MetricDeleteRatio:
		// No line added: the ratio (deleted / max(added, 1)) means nothing,
		// as in linesStory.
		if c.r.Totals.LinesAdded <= 0 {
			return fmt.Sprintf(l.Card.PersonaWhyDeleteOnly, fmtInt(max(0, c.r.Totals.LinesDeleted), c.txt.Thousands))
		}
		return fmt.Sprintf(l.PersonaWhy[stats.MetricDeleteRatio], int(math.Round(max(0, val)*100)))
	case stats.MetricCommits:
		return commitsWhy(c, int(math.Round(max(0, val))))
	default:
		return commitsWhy(c, max(0, c.r.Totals.Commits))
	}
}

func commitsWhy(c canvas, n int) string {
	switch n {
	case 0:
		return c.lang.Card.PersonaWhyCommitZero
	case 1:
		return c.lang.Card.PersonaWhyCommitOne
	}
	return fmt.Sprintf(c.lang.PersonaWhy[stats.MetricCommits], fmtInt(n, c.txt.Thousands))
}

func personaStory(c canvas) string {
	t, id := c.txt.Persona, personaID(c)
	name := []rune(strings.ToUpper(c.lang.Personas[id]))

	lead := fg(c.th.Muted).Render(t.Lead)
	if phase(c.t, 0, 0.15) == 0 {
		lead = ""
	}
	// The name is typed out letter by letter inside a fixed frame.
	shown := name[:int(phase(c.t, 0.15, 0.5)*float64(len(name))+0.999)]
	frameW := len(name) + 8
	rule := fg(c.th.Accent).Render(strings.Repeat("━", frameW))
	title := fg(c.th.Number).Bold(true).Render(string(shown))
	reveal := rule + "\n" + center(frameW, title) + "\n" + rule
	if len(shown) == 0 {
		reveal = ""
	}

	var tag, earned, how string
	if phase(c.t, 0.5, 0.7) > 0 {
		tag = fg(c.th.Text).Italic(true).Render(c.lang.PersonaTaglines[id])
	}
	if phase(c.t, 0.7, 0.9) > 0 {
		earned = fg(c.th.Muted).Render(t.Earned) + "\n" + c.hl(personaWhy(c))
	}
	if c.t >= 0.9 {
		how = t.How
		if id == stats.PersonaSteadyShipper {
			how = t.HowDefault
		}
	}
	return stack(c.h,
		center(c.w, lead),
		centerBlock(c.w, reveal),
		center(c.w, tag),
		center(c.w, earned),
		c.note(how),
	)
}
