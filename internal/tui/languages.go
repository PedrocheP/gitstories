package tui

import (
	"fmt"
	"math"
	"strings"

	"github.com/PedrocheP/gitstories/internal/fx"
)

// 6 · Languages

var languagesPage = story{id: "languages", render: languagesStory, scene: &languagesScene}

// languagesScene is "liquid" (docs/ART-DIRECTION.md, 6): a lava lamp. One
// metaball per language, in that language's own colour (taken from the
// theme), as big as its real share of your lines, rising and sinking
// slowly in the margins and merging where two meet, with a droplet that
// drips off each one and joins it again. The biggest blob is the motif: it
// becomes the sun of the next story's orbit.
var languagesScene = Scene{Name: "liquid", Colors: liquidColors, Paint: paintLiquid, Motif: liquidMotif}

func init() {
	// The biggest blob swells, travels and turns into the projects' sun.
	sceneLinks[[2]string{"languages", "projects"}] = linkSpec{fx.KindMorph, 0.45}
}

// Limits of the lava lamp.
const (
	liquidMaxBlobs = 8    // blobs drawn at most (the report keeps 6 + "Other")
	liquidCover    = 0.2  // share of the screen all blobs together cover
	liquidSpeed    = 2.0  // fastest a blob's centre moves, pixels a second
	liquidSwing    = 0.36 // how far up and down a blob travels, share of the height
)

// liquidHue is a language's colour as a theme colour: a palette slot ('r'ed,
// 'o'range, 'y'ellow, 'g'reen, 'c'yan, 'b'lue, 'm'agenta, 'v'iolet, 'f'g
// grey), turned by shift degrees and lightened by tone. Each is the slot
// nearest the language's well-known brand colour, so Go is cyan and Rust
// is a peachy orange in every theme, but always in the theme's own voice.
type liquidHue struct {
	slot        byte
	shift, tone float64
}

var liquidHues = map[string]liquidHue{
	"go": {'c', 0, 0}, "python": {'b', 0, 0}, "javascript": {'y', 0, 0},
	"typescript": {'b', -12, -0.05}, "rust": {'o', 0, 0.08}, "c": {'f', 0, -0.05},
	"c++": {'m', -25, 0}, "c#": {'g', -10, -0.08}, "java": {'o', -10, -0.1},
	"kotlin": {'v', 0, 0.05}, "scala": {'r', 0, -0.05}, "swift": {'o', -12, 0},
	"ruby": {'r', -5, -0.12}, "php": {'v', -15, 0}, "shell": {'g', 10, 0.05},
	"html": {'o', -20, 0}, "css": {'v', 10, -0.05}, "vue": {'g', 25, 0},
	"svelte": {'o', -25, 0.02}, "sql": {'y', -15, 0}, "markdown": {'b', 10, -0.12},
	"yaml": {'r', 8, 0}, "json": {'f', 0, -0.15}, "toml": {'o', -8, -0.18},
	"nix": {'v', -20, 0.05}, "zig": {'o', 5, 0.03}, "lua": {'b', 15, -0.2},
	"dart": {'c', 10, 0}, "elixir": {'v', 25, -0.05}, "haskell": {'v', 5, -0.12},
	"dockerfile": {'c', -10, -0.15}, "makefile": {'g', -20, -0.15},
	"perl": {'b', 0, -0.1}, "r": {'b', -8, 0.05}, "julia": {'v', 30, 0},
	"ocaml": {'o', 10, -0.05}, "erlang": {'r', 15, -0.08}, "clojure": {'g', 15, -0.05},
	"powershell": {'b', 5, 0.05}, "solidity": {'f', 0, -0.1}, "tex": {'g', 5, -0.12},
	"typst": {'c', 5, 0.05}, "v": {'b', 10, 0.05}, "nim": {'y', 10, -0.05},
	"hcl": {'v', -10, 0.05}, "gdscript": {'b', -5, 0.08}, "glsl": {'g', -5, 0.05},
	"hlsl": {'g', -5, -0.05}, "wgsl": {'c', -20, 0}, "cmake": {'g', 0, -0.1},
	"just": {'o', 15, 0}, "qml": {'g', 20, 0.05}, "astro": {'o', -15, 0.05},
	"other": {'f', 0, -0.1},
}

func (h liquidHue) color(p fx.Palette) fx.RGB {
	var c fx.RGB
	switch h.slot {
	case 'r':
		c = p.Red
	case 'o':
		c = p.Orange
	case 'y':
		c = p.Yellow
	case 'g':
		c = p.Green
	case 'c':
		c = p.Cyan
	case 'b':
		c = p.Blue
	case 'm':
		c = p.Magenta
	case 'v':
		c = fx.Blend(p.Blue, p.Magenta, 0.5)
	default: // a grey with a hint of blue
		c = fx.Blend(p.Fg, fx.Blend(p.Base, p.Blue, 0.5), 0.35)
	}
	if h.shift != 0 {
		c = fx.Shift(c, h.shift)
	}
	if h.tone != 0 {
		c = fx.Tone(c, h.tone, 1)
	}
	return c
}

// liquidHueOf is the colour of a language by name; one it does not know gets
// a fixed slot picked by its name.
func liquidHueOf(name string) liquidHue {
	key := strings.ToLower(strings.TrimSpace(name))
	if h, ok := liquidHues[key]; ok {
		return h
	}
	s := storySeed(key)
	return liquidHue{"roygcbmv"[s%8], float64(int(s>>8%5)-2) * 8, 0}
}

// liquidDistinct says whether two blob colours tell apart at a glance.
func liquidDistinct(a, b fx.RGB) bool {
	dr, dg, db := float64(a.R)-float64(b.R), float64(a.G)-float64(b.G), float64(a.B)-float64(b.B)
	return dr*dr+dg*dg+db*db > 55*55
}

// liquidLangColors is the colour of each shown language's blob, biggest first:
// its own theme colour, turned away from any earlier blob it would look
// the same as (two languages in one palette slot).
func liquidLangColors(c canvas) []fx.RGB {
	n := min(len(c.r.Languages), liquidMaxBlobs)
	out := make([]fx.RGB, 0, n)
	for _, l := range c.r.Languages[:n] {
		col := liquidHueOf(l.Name).color(*c.pal)
		for try := 0; try < 8; try++ {
			clash := false
			for _, o := range out {
				if !liquidDistinct(col, o) {
					clash = true
					break
				}
			}
			if !clash {
				break
			}
			if try%2 == 0 {
				col = fx.Shift(col, 38)
			} else { // a grey turns no hue: change its lightness
				col = fx.Tone(col, math.Copysign(0.14, 0.5-fx.ToHSL(col).L), 1)
			}
		}
		out = append(out, col)
	}
	return out
}

// liquidColors: lamp liquid at the top, at the bottom, the heat glow, then
// one colour per blob (biggest language first).
func liquidColors(c canvas) []fx.RGB {
	p := c.pal
	blobs := liquidLangColors(c)
	// The lamp's liquid: a deep plum, so the wax glows against it.
	lh := fx.Blend(p.Magenta, p.Red, 0.3)
	var top, bot fx.RGB
	if p.Dark() {
		top, bot = fx.Tone(lh, -0.6, 0.45), fx.Tone(lh, -0.48, 0.55)
	} else {
		top, bot = fx.Blend(p.Base, lh, 0.22), fx.Blend(p.Base, lh, 0.45)
	}
	heat := p.Orange
	if len(blobs) > 0 {
		heat = fx.Blend(blobs[0], p.Orange, 0.3)
	}
	return append([]fx.RGB{top, bot, heat}, blobs...)
}

// liquidWeights is each shown language's share (summing to 1): by its lines,
// or its percent when lines are missing, or equal when both are.
func liquidWeights(c canvas) []float64 {
	n := min(len(c.r.Languages), liquidMaxBlobs)
	w := make([]float64, n)
	var lines, pct float64
	for _, l := range c.r.Languages[:n] {
		lines += float64(max(l.Lines, 0))
		if p := l.Percent; p > 0 && !math.IsInf(p, 0) {
			pct += p
		}
	}
	for i, l := range c.r.Languages[:n] {
		switch {
		case lines > 0:
			w[i] = float64(max(l.Lines, 0)) / lines
		case pct > 0 && l.Percent > 0 && !math.IsInf(l.Percent, 0):
			w[i] = l.Percent / pct
		case lines == 0 && pct == 0:
			w[i] = 1 / float64(n)
		}
	}
	return w
}

// liquidBlob is one language's blob on a pw×ph-pixel screen.
type liquidBlob struct {
	x, y, r float64
	drop    fx.Point // its droplet
	dropR   float64
}

// liquidBlobs places every language's blob at c's clock: lanes in the side
// margins (alternating left and right, the biggest on the left), or
// across the width when the margins are thin, each bobbing up and down at
// its own slow pace.
func liquidBlobs(c canvas, pw, ph float64) []liquidBlob {
	ws := liquidWeights(c)
	n := len(ws)
	if n == 0 || !(pw > 0) || !(ph > 0) {
		return nil
	}
	k := math.Sqrt(liquidCover * pw * ph / math.Pi)
	short := math.Min(pw, ph)
	minR, maxR := math.Max(2.5, 0.03*short), 0.32*short
	grow := fx.OutCubic(phase(c.t, 0.05, 0.8))
	margin := (pw - float64(c.blockW())) / 2
	perSide := (n + 1) / 2
	out := make([]liquidBlob, n)
	for i, w := range ws {
		r := math.Min(math.Max(k*math.Sqrt(w), minR), maxR)
		side, slot := i%2, i/2
		var x float64
		if margin >= 20 {
			x = margin * (0.42 + 0.28*float64(slot%2) - 0.1*float64(slot/2))
		} else {
			x = pw * (0.08 + 0.42*float64(slot)/float64(max(perSide, 1)))
		}
		if side == 1 {
			x = pw - x
		}
		// Up and down, never faster than liquidSpeed.
		amp := liquidSwing * ph
		ph0 := float64(i)*2.39996 + float64(c.seed%97)/97*2*math.Pi
		om := liquidSpeed / amp * (0.55 + 0.45*math.Mod(float64(i)*0.618, 1))
		y := ph*0.5 + amp*math.Sin(om*c.clock+ph0)
		swayOm := 0.6 / math.Max(0.2*r, 1)
		x += 0.2 * r * math.Sin(swayOm*c.clock+ph0*1.7)
		r *= grow
		// The droplet drips off below (or above) the blob and joins it again.
		dOm := math.Min(0.3, 1.2/math.Max(0.6*r, 1))
		d := r * (1.3 + 0.6*math.Sin(dOm*c.clock+ph0*0.7))
		ang := math.Pi/2 + 0.5*math.Sin(0.05*c.clock+ph0)
		if i%2 == 1 {
			ang += math.Pi
		}
		out[i] = liquidBlob{x: x, y: y, r: r, drop: fx.Point{X: x + d*math.Cos(ang), Y: y + d*math.Sin(ang)}, dropR: 0.42 * r}
	}
	return out
}

func paintLiquid(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	top, bot, heat, blobCols := col[0], col[1], col[2], col[3:]
	fx.LinearGradient(cv, 0, 0, 0, ph, fx.Stops{top, fx.Blend(top, bot, 0.5), bot}, 1)
	// The lamp's heat, from below.
	fx.Glow(cv, pw/2, ph*1.08, math.Max(pw, ph)*0.6, heat, 0.42)
	bs := liquidBlobs(c, pw, ph)
	balls := make([]fx.Blob, 0, 2*len(bs))
	for i, b := range bs {
		if !(b.r > 0.5) {
			continue
		}
		balls = append(balls, fx.Blob{X: b.x, Y: b.y, R: b.r, Color: blobCols[i]})
		balls = append(balls, fx.Blob{X: b.drop.X, Y: b.drop.Y, R: b.dropR, Color: blobCols[i]})
	}
	fx.XCLiquid(cv, balls, 0.22, 1)
	// A soft highlight on each blob: wax, lit from above.
	for i, b := range bs {
		if b.r >= 4 {
			fx.Glow(cv, b.x-0.3*b.r, b.y-0.4*b.r, 0.5*b.r, fx.Brighten(blobCols[i], 0.4), 0.4)
		}
	}
}

// liquidMotif is the biggest blob, where it is now.
func liquidMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	c.t = 1
	pw, ph := float64(w), float64(2*h)
	bs := liquidBlobs(c, pw, ph)
	if len(bs) == 0 {
		return fx.Motif{X: pw / 2, Y: ph / 2, R: ph / 4, Color: col[2]}
	}
	big := 0
	for i, b := range bs {
		if b.r > bs[big].r {
			big = i
		}
	}
	b := bs[big]
	return fx.Motif{X: b.x, Y: b.y, R: b.r, Color: col[3+big]}
}

func languagesStory(c canvas) string {
	t, r := c.txt.Languages, c.r
	shown := r.Languages[:min(len(r.Languages), max(3, c.h-7))]
	cells := make([][]string, len(shown))
	for i, l := range shown {
		lines := fmt.Sprintf(t.Lines, c.num(l.Lines))
		if l.Lines == 1 {
			lines = t.LinesOne
		}
		cells[i] = []string{fg(c.th.Number).Bold(true).Render(fmtFloat1(l.Percent) + "%"), fg(c.th.Muted).Render(lines)}
	}
	values := columns(cells)
	rows := make([]barRow, len(shown))
	for i, l := range shown {
		rows[i] = barRow{label: clean(l.Name), frac: l.Percent / 100, value: values[i]}
	}
	return stack(c.h,
		center(c.w, c.heading(t.Title)),
		centerBlock(c.w, c.barRows(rows, c.blockW(), phase(c.t, 0.05, 0.9))),
		c.note(t.Why),
	)
}
