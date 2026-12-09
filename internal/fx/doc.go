// Package fx is the visual engine of the stories: easing, colour, living
// backgrounds and transitions for a terminal screen.
//
// Everything here is pure and deterministic: no I/O, no global state, no
// clock reads. Time comes in as a number of seconds ("clock") or a progress
// 0…1, randomness as a seed (math/rand/v2 PCG, one stream per particle), so
// the same arguments always give the same frame and every frame can be
// tested.
//
// There are two kinds of background:
//
//   - Scenes (Canvas + Stage): bold, full-colour pictures, one per story,
//     Spotify-Wrapped style. Shapes are painted at twice the vertical
//     resolution (half blocks) with truecolour backgrounds. Stage keeps
//     them safe with the spotlight rule below. They need exact theme
//     colours (an Omarchy palette) and a known background.
//   - Ambient layers (Layer + Compose): faint glyphs (rain, stars…) for
//     themes without a palette. Compose keeps them subtle with the
//     attention rule below.
//
// # The spotlight rule (scenes)
//
// A scene may be as bold as it likes away from the text; the text always
// wins. Stage enforces it, whatever a scene paints:
//
//  1. Content wins: every cell of content that shows anything is written
//     back byte for byte; the scene shows only in blank cells.
//  2. Scrim: within ScrimMargin (1.5 rows; two columns count as one row)
//     of any content cell the screen is exactly the theme's background, so
//     text sits on a "card" of its own background with a soft edge that
//     fades into the scene over ScrimFeather rows. Words and table columns
//     never sit on patches of colour.
//  3. Contrast: near text, a scene colour that would come within
//     MinContrast (4.5:1, WCAG AA) of any text colour on screen is pulled
//     towards the background until it does not; the bound lets go
//     smoothly over ContrastReach rows. A colour the theme itself gives
//     less than 4.5:1 on its background (a dim "muted") cannot be fixed by
//     a background: rule 2 keeps it on exactly that background, so a scene
//     never makes it worse.
//  4. Bold away from text: up to MaxScenePeak (90 %) of the way from the
//     background to the scene's colour.
//  5. No flashing: no point of the screen swings in luminance by 10 % or
//     more (FlashSwing) more than 2·MaxHz times a second; large areas move
//     slowly. Swings measures it; the tests run it on every primitive and
//     every scene.
//
// internal/tui's TestScenesKeepTextReadable measures rule 3 on the real
// stories: every text cell's colour against the composed colours of its
// own cell and every cell 4 columns / 2 rows around it, at several clocks,
// three sizes and a dark and a light theme.
//
// # The attention rule (ambient layers)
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
//     Gradient and Shimmer for text, Profile for degrading; Palette (a
//     theme's own colours), HSL, Shift (hue), Tone (lightness, saturation),
//     Luminance and Contrast (WCAG).
//   - Scenes: Canvas (pixels, two per cell, painted with an opacity, plus
//     Marks: decoration glyphs) and its shapes, all in pixel coordinates:
//     Disc, Ring, Glow, Rays, LinearGradient, RadialGradient, Waves (also
//     a sine band), Blobs (metaballs), Stripes, Box, Polygon, Triangle,
//     Skyline, Halftone, Orbit (and OrbitPoint), Flames, Sparks, Starfield,
//     Noise. Stage puts a Canvas under a rendered screen with the
//     spotlight rule.
//   - Ambient layers: Layer (cells of rune + colour + intensity; Plot,
//     Splat), the effects Rain, Stars, Embers, Confetti and Aurora, and
//     Compose to put a Layer under a rendered screen with the attention
//     rule.
//   - Transitions: Slide, Wipe and Dissolve between two rendered screens;
//     Link describes a transition between two stories (Kind: slide, iris,
//     stripes, blinds, morph, wipe, dissolve; 350–500 ms) whose shape may
//     carry a Motif (a scene's dominant shape) from one scene to the next.
//     Link.Play (or PlayFrozen with a Freeze'd outgoing screen) always ends
//     on exactly the incoming screen.
//   - Measuring: Inspect resolves what each cell of a rendered screen
//     shows (glyph, colours); Swings counts luminance swings (flashes).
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
//
// # How to add a shape
//
// Write a function that paints into a *Canvas in pixel coordinates
// (c.PW()×c.PH(); pixel centres at x+0.5, y+0.5), bounded by c.box, with
// coverage from cover(signedDistance) for anti-aliased edges, and a colour
// and an opacity from the caller. Same rules as effects: pure, seeded,
// slow. Add it to the shapes map in shapes_test.go (determinism, bounds,
// tiny sizes) and, if it moves, to TestShapesDoNotFlash.
//
// A scene (see internal/tui/scene.go and docs/ART-DIRECTION.md) uses it
// like this:
//
//	cv := fx.NewCanvas(w, h, background)
//	fx.LinearGradient(cv, 0, 0, 0, float64(cv.PH()), fx.Stops{top, bottom}, 1)
//	fx.Disc(cv, x, y, r, sun, 1)
//	screen = fx.Stage(screen, cv, fx.Spotlight{Base: background, Text: theme.Text})
package fx
