package tui

import (
	"github.com/PedrocheP/gitstories/internal/fx"
)

// Scene is a story's own bold background, Spotify-Wrapped style: its own
// colours, shapes and motion (see docs/ART-DIRECTION.md). A story declares
// it in its own file (streakScene in streak.go…) and sets story.scene.
//
// Scenes are drawn only when effects are on (full motion, 80×24 or more,
// 256+ colours), the theme has a palette (Omarchy) and the background is
// known; otherwise the story keeps its plain look (or its subtle
// background). A scene may paint as boldly as it likes: fx.Stage puts it
// under the text with the spotlight rule, which keeps every text cell
// readable (tested by TestScenesKeepTextReadable).
type Scene struct {
	// Name says what the scene is ("fire", "sky"), for tests and docs.
	Name string
	// Colors picks the scene's 4–6 colours from c.pal, the theme's palette,
	// so the story gets its own hue family that looks native to the theme.
	Colors func(c canvas) []fx.RGB
	// Paint draws the scene on cv, the whole screen: cv.W×cv.H cells,
	// cv.PW()×cv.PH() pixels (a pixel is half a cell, about square). Only
	// c (its clock, its progress t, the report) and col decide the picture.
	Paint func(c canvas, cv *fx.Canvas, col []fx.RGB)
	// Motif is the scene's dominant shape on a w×h-cell screen, in pixels:
	// what a linked transition carries to the next story (a sun, a fire).
	// nil = the centre of the screen in the scene's first colour.
	Motif func(c canvas, w, h int, col []fx.RGB) fx.Motif
}

// motif is s's dominant shape, never unset.
func (s *Scene) motif(c canvas, w, h int) fx.Motif {
	col := s.Colors(c)
	if s.Motif != nil {
		m := s.Motif(c, w, h, col)
		m.Set = true
		return m
	}
	m := fx.Motif{X: float64(w) / 2, Y: float64(h), R: float64(h) / 3, Set: true}
	if len(col) > 0 {
		m.Color = col[0]
	}
	return m
}

// scenesOn says whether stories may draw their scenes: effects on, a theme
// with a palette and a known background.
func (m Model) scenesOn() bool {
	return m.fxOn() && m.th.Palette != nil && m.base() != nil
}

// sceneFor is story i's scene when scenes are on, else nil.
func (m Model) sceneFor(i int) *Scene {
	if !m.scenesOn() || i < 0 || i >= len(m.stories) {
		return nil
	}
	return m.stories[i].scene
}

// stage draws the scene under the composed screen out. hold is the settled
// screen while the story still animates ("" once settled), so the text's
// card is in place before the text types in.
func (m Model) stage(sc *Scene, c canvas, out, hold string) string {
	cv := fx.AcquireCanvas(m.w, m.h, m.base())
	defer cv.Release()
	sc.Paint(c, cv, sc.Colors(c))
	sp := fx.Spotlight{Base: m.base(), Text: m.th.Text}
	if hold != "" && hold != out {
		sp.Hold = []string{hold}
	}
	return fx.Stage(out, cv, sp)
}

// linkFor is how story `from` (as it is now, canvas cf) hands over to story
// `to` (canvas ct): the pair's entry in sceneLinks when both have scenes,
// an iris when both have scenes but no entry, else a slide. Motifs are in
// pixels of the story area (the screen without its first and last row),
// where the transition plays.
func (m Model) linkFor(from, to int, cf, ct canvas) fx.Link {
	l := fx.Link{Kind: fx.KindSlide, Base: m.base()}
	a, b := m.sceneFor(from), m.sceneFor(to)
	if a == nil || b == nil {
		return l
	}
	l.Kind, l.Time = fx.KindIris, fx.MaxLinkTime-0.05
	if spec, ok := sceneLink(m.stories[from].id, m.stories[to].id); ok {
		l.Kind, l.Time = spec.kind, spec.time
	}
	l.From, l.To = a.motif(cf, m.w, m.h), b.motif(ct, m.w, m.h)
	l.From.Y -= 2 // one row: the progress bar is not part of the transition
	l.To.Y -= 2
	return l
}
