package tui

import (
	"fmt"
	"strings"

	"github.com/PedrocheP/gitstories/internal/fx"
)

var introPage = story{id: "intro", render: introStory, background: introBackground, live: true}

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
	return c.prof.Shimmer(big, stops, c.clock*0.03, fx.Sweep(c.clock, 8, 2.2))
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
