// Package fx is the visual engine of the stories: easing, colour, living
// backgrounds and transitions for a terminal screen.
//
// Everything here is pure and deterministic: no I/O, no global state, no
// clock reads. Time comes in as a number of seconds ("clock") or a progress
// 0…1, randomness as a seed (math/rand/v2 PCG, one stream per particle), so
// the same arguments always give the same frame and every frame can be
// tested.
//
// # The attention rule
//
// Backgrounds must look alive but never take the eye from the numbers.
// Compose enforces it, whatever an effect draws:
//
//  1. Under, never over: background shows only in blank cells of the
//     content; a cell that shows anything is written back byte for byte.
//  2. Calm zones: around each Attention.Focus rect (by default the
//     content's bounding box) plus a margin, a cell shows at most MaxCalm
//     (25 %) of the peak, then rises smoothly over a few rows.
//  3. Hands off the text: no background glyph right beside content on its
//     row, nor in gaps of up to Gap blank cells (between words, between
//     the columns of a table), where it would read as part of the text.
//  4. Low contrast: a background cell is the screen's background blended
//     towards its colour by at most MaxPeak (40 %) of the way.
//  5. No flashing: effects change any cell's brightness smoothly and never
//     faster than MaxHz (3 Hz); moving particles glide (Layer.Splat).
//     TestEffectsDoNotFlash measures it for every effect.
//  6. Theme colours: effects take their colours as arguments; the stories
//     pass the theme's, so an Omarchy theme looks native.
//
// Effects also need enough colours: check Profile.Rich (256+) before
// drawing a background, and use Profile.Gradient / Profile.Shimmer, which
// fall back to a solid colour or plain text on poorer terminals.
//
// # The pieces
//
//   - Easing: Linear, OutCubic, OutQuart, InOutCubic, InOutSine, Smoothstep,
//     OutBack, OutElastic, Spring; Phase, Lerp, Clamp01; Breathe and Sweep
//     turn a clock into a slow pulse or a shimmer position.
//   - Colour: RGB, ToRGB, Exact, Blend, Brighten, Dim, Stops (At, Loop),
//     Gradient and Shimmer for text, Profile for degrading.
//   - Backgrounds: Layer (cells of rune + colour + intensity; Plot, Splat),
//     the effects Rain, Stars, Embers, Confetti and Aurora, and Compose to
//     put a Layer under a rendered screen with the rule above.
//   - Transitions: Slide, Wipe and Dissolve between two rendered screens.
//
// # How to add an effect
//
// Write a function that draws into a *Layer:
//
//	func Snow(l *Layer, seed uint64, clock float64, c color.Color) {
//		for i := range l.W * l.H / 80 {
//			r := newRng(seed, uint64(i))           // particle i's own numbers
//			x := r.float() * float64(l.W)
//			y := fmod(r.float()*float64(l.H)+clock*0.8, float64(l.H))
//			l.Splat(x, y, '·', c, 0.6)             // glides between cells
//		}
//	}
//
// Rules: only the arguments decide the frame (no state between calls, no
// time.Now); draw with full theme colours and intensities 0…1 and let
// Compose make them faint; use single-width runes; keep motion slow and
// large (a few cells per second at most); move particles with Splat; fade
// in and out over at least a third of a second. Then add a determinism test
// and add the effect to TestEffectsDoNotFlash.
//
// A story uses it like this (see internal/tui):
//
//	l := fx.NewLayer(w, h)
//	fx.Rain(l, seed, clock, theme.Accent)
//	screen = fx.Compose(screen, l, fx.Attention{Base: background, Focus: rects})
package fx
