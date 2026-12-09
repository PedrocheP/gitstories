package tui

import (
	"fmt"
	"math"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
)

var introPage = story{id: "intro", render: introStory, background: introBackground, live: true, scene: &introScene}

// introScene is "scan" (docs/ART-DIRECTION.md, 1): the year being read out
// of your repos. A storm of hex digits (commit hashes going by) pours down
// in the theme's accent and, as the story comes in, thins out and condenses
// into a printed grid of halftone dots that swell around the year, while a
// soft scanner beam sweeps slowly down the screen. Its motif, a disc behind
// the year, is what carries over into the commits' skyline.
var introScene = Scene{Name: "scan", Colors: scanColors, Paint: paintScan, Motif: scanMotif}

func init() {
	// The year swells, travels down to the busiest month's bar and turns
	// green as the skyline opens (docs/ART-DIRECTION.md, 1 → 2).
	sceneLinks[[2]string{"intro", "commits"}] = linkSpec{fx.KindMorph, 0.45}
}

// sceneDepth is c taken towards the deep end of a theme: darker on a dark
// theme, paler on a light one, so a scene's backdrop sits behind its
// brighter (or, on a light theme, stronger) shapes and looks native.
func sceneDepth(p *fx.Palette, c fx.RGB, amount float64) fx.RGB {
	if p.Dark() {
		return fx.Tone(c, -amount, 1)
	}
	return fx.Tone(c, amount*0.9, 0.9)
}

// scanColors: backdrop top, backdrop bottom, the rain's head, the accent,
// the rain's cool tail (hue −20°), the halftone dots (hue +20°).
func scanColors(c canvas) []fx.RGB {
	p := c.pal
	a := p.Accent
	head := fx.Brighten(a, 0.45)
	if !p.Dark() {
		head = fx.Tone(a, -0.12, 1.1)
	}
	return []fx.RGB{
		sceneDepth(p, fx.Shift(a, -20), 0.42),
		sceneDepth(p, fx.Shift(a, 20), 0.3),
		head,
		a,
		fx.Tone(fx.Shift(a, -20), -0.08, 1),
		fx.Shift(a, 20),
	}
}

// scanYear is where the year (its block digits) stands on a w×h-cell
// screen, in pixels: its centre and half its width. The story is centred
// in the screen below the progress bar; the year is its first block.
func scanYear(c canvas, w, h int) (x, y, half float64) {
	settled := c
	settled.t, settled.effects = 1, false // the settled layout, without its shimmer
	body := introStory(settled)
	bodyH := h - 3
	gap := max(bodyH-lipgloss.Height(body), 0)
	top := 2 + gap - int(math.Round(float64(gap)/2)) // as lipgloss.Place centres it
	yearW := lipgloss.Width(bigNumber(fmt.Sprintf(c.txt.Intro.Title, c.r.Year)))
	return float64(w) / 2, float64(2*top + 3), float64(yearW) / 2
}

// scanCondense is how far the rain has condensed into dots: over the
// story's entry (about a second).
func scanCondense(c canvas) float64 { return fx.InOutCubic(phase(c.t, 0.05, 0.85)) }

func paintScan(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	top, bottom, head, acc, tail, dots := col[0], col[1], col[2], col[3], col[4], col[5]
	k := scanCondense(c)
	yx, yy, yhalf := scanYear(c, cv.W, cv.H)

	fx.LinearGradient(cv, 0, 0, pw*0.25, ph, fx.Stops{top, bottom}, 1)
	// A halo around the year's card, there as soon as the year is.
	fx.Glow(cv, yx, yy, math.Max(yhalf*2.2, ph*0.55), fx.Blend(bottom, acc, 0.6), 0.55)

	// The scanner: a soft beam that sweeps down the screen, 3 rows a
	// second, and lights the dots it passes.
	lap := ph*1.4 + 20
	beam := math.Mod(c.clock*6, lap) - ph*0.2
	fx.ABand(cv, beam, 3, fx.Blend(acc, head, 0.5), 0.35*k)

	// Halftone dots condense out of the rain: biggest around the year,
	// smaller towards the edges, swelling as the beam goes by.
	reach := math.Hypot(pw*0.55, ph*0.6)
	const spacing = 4
	cols := cv.PW()/spacing + 1
	size := make([]float64, cols*(cv.PH()/spacing+1)) // per dot, worked out once
	for i := range size {
		size[i] = -1
	}
	fx.Halftone(cv, spacing, func(x, y float64) float64 {
		i := int(y/spacing)*cols + int(x/spacing)
		if s := size[i]; s >= 0 {
			return s
		}
		d := math.Hypot((x-yx)*0.8, y-yy) / reach
		b := (y - beam) / 10
		size[i] = k * (0.25 + 0.55*(1-fx.Smoothstep(d)) + 0.3*math.Exp(-b*b))
		return size[i]
	}, dots, 0.9)

	// The rain: a storm while the story comes in, a drizzle once settled.
	fx.AHexRain(cv, c.seed, c.clock, 0.6-0.25*k, 1-0.55*k, fx.Stops{head, acc, tail})
}

// scanMotif is the year: a disc behind it in the accent.
func scanMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	x, y, half := scanYear(c, w, h)
	return fx.Motif{X: x, Y: y, R: math.Max(half*0.6, 6), Color: col[3]}
}

// introBackground is slow digital rain of hex digits (random, like commit
// hashes going by; never real data) in the theme's accent colour. It is the
// calmest of the effects that still says "git" at first sight, and its
// streams are thin enough that the calm zone around the text stays clean.
func introBackground(c canvas, l *fx.Layer) {
	fx.Rain(l, c.seed, c.clock, c.th.Accent)
}

// introYear is the year in the block font: the theme's number colour, or,
// with effects on and a theme of exact colours, a slow gradient from it to
// the accent with a glint that sweeps across every few seconds.
func introYear(c canvas, s string) string {
	big := bigNumber(s)
	if !c.effects || !fx.Exact(c.th.Number) || !fx.Exact(c.th.Accent) {
		return fg(c.th.Number).Bold(true).Render(big)
	}
	stops := fx.Stops{c.th.Number, c.th.Accent}
	sweep := fx.Sweep(c.clock, 8, 2.2)
	if c.pal != nil {
		// Under the "scan" scene its beam is the glint. The year's own glint
		// would also flicker the scene around every text (on a light theme
		// it moves the contrast bound fx.Stage keeps, frame by frame).
		sweep = -1
	}
	return c.prof.Shimmer(big, stops, c.clock*0.03, sweep)
}

// 1 · Intro: the year, and what was scanned, so the numbers that follow can
// be trusted ("all my repos, clones counted once").
func introStory(c canvas) string {
	t, r := c.txt.Intro, c.r
	year := introYear(c, fmt.Sprintf(t.Title, r.Year))
	sub := fg(c.th.Text).Bold(true).Render(t.Subtitle)

	// Scan.Projects is every project found, active or not; a hand-made or
	// older report may say less than the active ones, which can't be.
	active := activeProjects(r)
	found := max(r.Scan.Projects, active)
	var lines []string
	if p := phase(c.t, 0.25, 0.55); p > 0 {
		lines = append(lines, fmt.Sprintf(t.Scanned, c.hl(c.num(count(r.Scan.Repos, p))), clean(c.opt.Root)))
		if merged := r.Scan.Repos - found; merged > 0 {
			lines = append(lines, fmt.Sprintf(t.Clones, c.hl(c.num(count(merged, p)))))
		}
	}
	if p := phase(c.t, 0.5, 0.8); p > 0 {
		lines = append(lines, fmt.Sprintf(t.Active, c.hl(c.num(count(active, p))), c.hl(c.num(found))))
	}
	var who string
	// Emails help you trust the numbers, but --autoplay is for recordings
	// that get shared: leave them out there.
	if c.t >= 0.8 && len(r.Identity) > 0 && !c.opt.Autoplay {
		who = fg(c.th.Muted).Render(fmt.Sprintf(t.Identity, clean(strings.Join(r.Identity, ", "))))
	}
	// With only one or two repos found, the likely mistake is the folder:
	// say how to point at a bigger one. Last block, so it is the first to
	// go when the terminal is short.
	var few string
	if c.t >= 0.8 && r.Scan.Repos >= 1 && r.Scan.Repos <= 2 {
		root := clean(c.opt.Root)
		if r.Scan.Repos == 1 {
			few = fmt.Sprintf(t.FewOne, root)
		} else {
			few = fmt.Sprintf(t.FewRepos, c.num(r.Scan.Repos), root)
		}
		few = fg(c.th.Muted).Render(few)
	}
	return stack(c.h,
		center(c.w, year),
		center(c.w, sub),
		center(c.w, strings.Join(lines, "\n")),
		center(c.w, who),
		centerIf(c.w, few),
	)
}
