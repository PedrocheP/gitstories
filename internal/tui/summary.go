package tui

import (
	"fmt"
	"math"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// 11 · Summary and "save your card"

var summaryPage = story{id: "summary", render: summaryStory, scene: &summaryScene}

// summaryScene is "collector card" (docs/ART-DIRECTION.md, 11): the final
// reveal. The whole screen is a holographic foil whose colour bands slide
// slowly, in the hues of your persona (the night owl's indigo and violet,
// the early bird's sunrise…), with two soft sheens drifting over it and
// fine foil lines; a rounded border runs around the card, its colours
// turning and a glint travelling along it; and confetti bursts once as
// the card comes in, then floats at the edges. The table sits on its card.
var summaryScene = Scene{Name: "holo", Colors: holoColors, Paint: paintHolo, Motif: holoMotif}

func init() {
	// The higher of the two mountains swells into the card's foil
	// (docs/ART-DIRECTION.md, 10 → 11). The vs-last-year story's own file
	// may declare this pair too: then that declaration stands.
	k := [2]string{"vs-last-year", "summary"}
	if _, ok := sceneLinks[k]; !ok {
		sceneLinks[k] = linkSpec{fx.KindMorph, 0.45}
	}
}

// holoHues are the persona's four hues, its own colour first.
func holoHues(c canvas) [4]fx.RGB {
	p := c.pal
	switch personaID(c) {
	case stats.PersonaNightOwl:
		return [4]fx.RGB{p.Blue, p.Magenta, p.Cyan, fx.Blend(p.Blue, p.Fg, 0.35)}
	case stats.PersonaEarlyBird:
		return [4]fx.RGB{p.Orange, p.Yellow, p.Magenta, p.Red}
	case stats.PersonaWeekendWarrior:
		return [4]fx.RGB{p.Magenta, p.Cyan, p.Blue, p.Yellow}
	case stats.PersonaStreakMachine:
		return [4]fx.RGB{p.Red, p.Orange, p.Yellow, p.Magenta}
	case stats.PersonaCodeSurgeon:
		return [4]fx.RGB{p.Cyan, fx.Blend(p.Cyan, p.Fg, 0.45), p.Blue, p.Green}
	case stats.PersonaSteadyShipper:
		return [4]fx.RGB{p.Green, p.Cyan, p.Yellow, p.Blue}
	}
	return [4]fx.RGB{p.Accent, p.Magenta, p.Cyan, p.Yellow}
}

// holoColors: the four foil hues (the persona's), the backdrop, the sheen.
func holoColors(c canvas) []fx.RGB {
	h := holoHues(c)
	sheen := fx.Brighten(h[0], 0.5)
	if !c.pal.Dark() {
		sheen = fx.Tone(h[0], -0.1, 1.1)
	}
	return []fx.RGB{h[0], h[1], h[2], h[3], sceneDepth(c.pal, h[0], 0.4), sheen}
}

func paintHolo(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	foil := fx.Stops{col[0], col[1], col[2], col[3]}
	back, sheen := col[4], col[5]

	// The foil: colour bands sliding 0.02 sweeps a second, gently rippled,
	// with fine diagonal lines pressed into it.
	fx.AHolo(cv, 0.5, math.Max(pw, ph)*0.9, 0.18, c.clock*0.15, c.clock*0.02, 0.05, foil, back, 0.62)
	// Two soft sheens drifting over it, very slowly.
	s1x := pw * (0.3 + 0.12*math.Sin(c.clock*0.13))
	s1y := ph * (0.3 + 0.1*math.Cos(c.clock*0.11))
	s2x := pw * (0.7 + 0.12*math.Cos(c.clock*0.09+1))
	s2y := ph * (0.7 + 0.1*math.Sin(c.clock*0.12+2))
	fx.Glow(cv, s1x, s1y, math.Max(pw, ph)*0.35, sheen, 0.3)
	fx.Glow(cv, s2x, s2y, math.Max(pw, ph)*0.3, fx.Blend(sheen, col[2], 0.5), 0.25)

	// The card's edge: a rounded border whose colours turn around it, with
	// a glint going round every 15 s; it comes in with the story.
	in := fx.OutCubic(phase(c.t, 0, 0.7))
	fx.ABorder(cv, 2, 6, pw-2, ph-5, 6, 2, c.clock*0.02, c.clock/15, 0.06,
		fx.Stops{sheen, col[0], col[1], col[2], col[3]}, in)

	// Confetti, once, out of the middle as the card comes in.
	fx.AConfetti(cv, c.seed, phase(c.t, 0.1, 1), c.clock, float64(cv.W)/2, float64(cv.H)/2,
		24+cv.W*cv.H/120, fx.Stops{sheen, col[0], col[1], col[2], col[3]})
}

// holoMotif is the card itself: a disc in the middle in the persona's hue.
func holoMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	return fx.Motif{X: float64(w) / 2, Y: float64(h), R: math.Max(float64(min(w, 2*h))*0.25, 6), Color: col[0]}
}

func summaryStory(c canvas) string {
	t, r := c.txt.Summary, c.r
	type kv struct{ k, v string }
	var rows []kv
	add := func(k, v string) { rows = append(rows, kv{k, v}) }

	add(t.Commits, c.num(r.Totals.Commits))
	add(t.ActiveDays, c.num(r.Totals.ActiveDays))
	if n := activeProjects(r); n > 0 {
		add(t.Projects, c.num(n))
	}
	if d := r.LongestStreak.Days; d > 0 {
		days := fmt.Sprintf(t.Days, c.num(d))
		if d == 1 {
			days = t.DaysOne
		}
		add(t.Streak, days)
	}
	add(t.Persona, c.lang.Personas[personaID(c)])
	if len(r.Languages) > 0 {
		add(t.TopLang, clean(r.Languages[0].Name)+" ("+fmtFloat1(r.Languages[0].Percent)+"%)")
	}
	if a, d := r.Totals.LinesAdded, r.Totals.LinesDeleted; a+d > 0 {
		add(t.Lines, "+"+c.num(a)+" / -"+c.num(d))
	}
	if hasPrevYear(r) {
		add(fmt.Sprintf(t.VsLast, r.PreviousYear.Year), signedPct(*r.PreviousYear.CommitsChangePct))
	}

	keyW := 0
	for _, row := range rows {
		keyW = max(keyW, lipgloss.Width(row.k))
	}
	shown := min(len(rows), int(phase(c.t, 0, 0.8)*float64(len(rows))+0.999))
	lines := make([]string, shown)
	for i, row := range rows[:shown] {
		lines[i] = fg(c.th.Muted).Render(padRight(row.k, keyW)) + "   " + c.hl(row.v)
	}

	var hint, status string
	if c.t >= 0.8 {
		hint = fmt.Sprintf(t.SaveHint, c.hl(t.SaveKey), c.hl(cardFile(r.Year))) + "\n" +
			fg(c.th.Muted).Render(t.Privacy)
	}
	switch {
	case c.saveErr != nil:
		status = fg(c.th.Bad).Bold(true).Render(fmt.Sprintf(t.SaveFailed, clean(c.saveErr.Error())))
	case c.saved != "":
		status = fg(c.th.Good).Bold(true).Render(fmt.Sprintf(t.Saved, clean(c.saved)))
	}
	return stack(c.h,
		center(c.w, c.heading(fmt.Sprintf(t.Title, r.Year))),
		centerBlock(c.w, strings.Join(lines, "\n")),
		center(c.w, hint),
		center(c.w, status),
	)
}

// cardFile is the name the saved card gets, like `gitstories card` does.
func cardFile(year int) string { return fmt.Sprintf("gitstories-%d.svg", year) }
