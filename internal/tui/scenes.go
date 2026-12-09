package tui

import "github.com/PedrocheP/gitstories/internal/fx"

// The shared scene registry: how neighbouring stories hand over when both
// have scenes. Each story's Scene lives in its own file; only the pairs live
// here, so two agents adding scenes to two stories touch their own files
// and, at most, one line each below. See docs/ART-DIRECTION.md.

// linkSpec is the transition between two stories, the same both ways (the
// motifs swap: it always goes from the outgoing scene's shape to the
// incoming one's).
type linkSpec struct {
	kind fx.Kind
	time float64 // seconds, fx.MinLinkTime…fx.MaxLinkTime
}

// sceneLinks lists the pairs that do not use the default (an iris from the
// incoming scene's motif). Key: the two story ids in story order.
var sceneLinks = map[[2]string]linkSpec{
	// The fire's colour field swells, travels up and turns into the sun or
	// moon of the day's sky (docs/ART-DIRECTION.md, 3 → 4).
	{"streak", "rhythm"}: {fx.KindMorph, 0.45},
}

// sceneLink is the registry entry for a and b, in either order.
func sceneLink(a, b string) (linkSpec, bool) {
	if s, ok := sceneLinks[[2]string{a, b}]; ok {
		return s, true
	}
	s, ok := sceneLinks[[2]string{b, a}]
	return s, ok
}
