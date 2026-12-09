# Art direction: one scene per story

Every story has its own bold background, a **scene**, like a Spotify Wrapped
slide: its own colours, shapes and motion. Neighbouring scenes are linked by a
shared shape in the transition between them. The scenes are loud; the text
stays the loudest thing on screen, by rule and by test.

Status: **3 Streak** and **4 Rhythm** are built (the showcase, with the linked
transition between them). The other nine are planned below, ready to be built
in parallel.

## When scenes show

Full motion, a terminal of 80×24 or more, 256+ colours, a theme with a palette
(Omarchy: `red`, `green`, `yellow`, `blue`, `magenta`, `cyan` in colors.toml or
alacritty.toml; `orange` is optional) and a known background. Otherwise the
story keeps its plain look (or the subtle ambient layer of wave 0, e.g. the
intro's hex rain on the ANSI theme). `--no-motion` and reduced motion show the
exact static screens.

## The spotlight rule (what keeps it readable)

`fx.Stage` puts a scene under a story; whatever the scene paints:

1. **Content wins.** Text cells are written back byte for byte.
2. **Scrim.** Within 1.5 rows (two columns = one row) of any text, the screen
   is exactly the theme's background: text sits on a card cut out of the scene
   with a soft edge that fades over 2 rows. While a story animates, the card is
   cut from its settled frame, so it is there before the text types in.
3. **Contrast.** Near text, a scene colour that would come within 4.5:1 (WCAG
   AA) of any text colour on screen is pulled towards the background; the bound
   relaxes over 2.5 more rows. Theme colours that already fail 4.5:1 on the
   theme's own background (a dim muted grey, calendar shades) cannot be fixed by
   a background, so rule 2 keeps them on exactly that background: never worse.
4. **Bold elsewhere.** Up to 90 % of the way from the background to the
   scene's colour, with large flat fields, gradients and shapes.
5. **No flashing.** No point may swing in luminance by 10 % or more more than 6
   times a second (3 flashes); big areas move slowly (a few cells a second at
   most, rotations of a few hundredths of a turn a second).

**The test.** `TestScenesKeepTextReadable` renders every scene at several
clocks and animation points, at 80×24, 120×40 and 200×60, with a dark and a
light Omarchy-like theme (and one with a dim muted grey), and measures, for
every text cell, the contrast of its glyph colour against the composed colours
of its own cell and every cell within 4 columns and 2 rows (both halves of a
half block, a decoration glyph's colour too). It fails under 4.5:1 (3:1 for
block glyphs: headline digits, bars, calendar squares). `TestScenesDoNotFlash`
counts luminance swings per half cell at 60 fps. Add your scene to both.

## The Scene API

```go
// internal/tui/scene.go
type Scene struct {
	Name   string                                       // "fire"
	Colors func(c canvas) []fx.RGB                       // 4–6 colours from c.pal
	Paint  func(c canvas, cv *fx.Canvas, col []fx.RGB)   // the whole screen
	Motif  func(c canvas, w, h int, col []fx.RGB) fx.Motif // dominant shape (pixels)
}
```

- `c.pal` is the theme's `fx.Palette` (Base, Fg, Red, Orange, Yellow, Green,
  Cyan, Blue, Magenta, Accent). Pick a hue family from it and derive the rest
  with `fx.Blend`, `fx.Shift` (hue), `fx.Tone` (lightness, saturation),
  `fx.Brighten`, `fx.Dim`. Never hard-code RGB: the scene must look native to
  any theme, dark or light.
- `Paint` draws in pixels: `cv.PW()` × `cv.PH()`, a pixel is half a cell and
  about square. Only `c.clock` (seconds, keeps running), `c.t` (the story's
  entry progress 0→1), `c.seed` and the report may decide the picture.
- Shapes (`internal/fx/shapes.go`): `Disc`, `Ring`, `Glow`, `Rays`,
  `LinearGradient`, `RadialGradient`, `Waves` (hills, seas, sine bands),
  `Blobs` (metaballs), `Stripes`, `Box`, `Polygon`, `Triangle`, `Skyline`,
  `Halftone`, `Orbit`/`OrbitPoint`, `Flames`, `Sparks` (embers),
  `Starfield`, `Noise`. Decoration glyphs go in marks (`cv.Mark`); they only
  show where the scrim is nearly gone.
- `Motif` is the disc a linked transition carries: centre, radius, colour.

Transitions (`internal/tui/scenes.go`, the shared registry): pairs of story ids
→ `fx.Kind` and length (350–500 ms). Unlisted pairs where both stories have a
scene use an iris from the incoming motif; anything else slides. Kinds: slide,
iris, stripes, blinds, morph (the outgoing motif swells, travels and recolours
into the incoming one, then opens like an iris), wipe, dissolve. Any key ends a
transition, and the last frame is always the incoming screen itself.

### Adding a scene to one story (only that story's file + one registry line)

1. In `internal/tui/<story>.go`, declare `var xScene = Scene{...}` and set
   `scene: &xScene` on the story's `story{...}`. Keep all text and numbers as
   they are; do not touch `render`.
2. Write `Colors`, `Paint`, `Motif` (pure, slow, theme colours only).
3. Optionally add one line to `sceneLinks` in `scenes.go` for the pair with
   your neighbour.
4. Add your story (and a variant per palette branch) to the variants of
   `TestScenesKeepTextReadable` and `TestScenesDoNotFlash`, and to the ids in
   `TestScenesFitEverySize` (all in `scene_test.go`).
5. `gofmt -l .`, `go vet ./...`, `go test -race ./...`, and the benchmarks
   (`go test ./internal/tui -bench Scene`): one 200×60 frame under ~4 ms.

## The eleven scenes

Each line: palette source · shapes · motion · link to the next story · how the
scrim keeps its text readable.

1. **Intro: "scan".** Accent, with its hue shifted ±20° and darkened for
   depth. Hex rain (as now) that slows and condenses into a soft grid of
   halftone dots behind the year. Rain falls 1–3 rows/s, condenses over the
   first second. Link → 2: iris from the year's centre, rim in accent. The
   year (block digits) gets its card; rain only shows past the feather.
2. **Commits: "growth".** Greens (Green, Tone(Green ±), Shift(Green, +30) toward
   teal). Skyline of bars rising from the bottom (one per month, height = that
   month's commits) and slow waves below them. Bars grow with the counter,
   waves drift 0.03 rad/s. Link → 3: the tallest bar's colour field becomes the
   fire (blinds opening upward, rim in Orange). The calendar sits on its card;
   bars rise only in the free margins.
3. **Streak: "fire"** (built). Yellow → Orange → Red → deep red, white-hot core
   = Brighten(Yellow). Flames from the bottom, height = streak / 31 days
   (full height at 31+), plus embers (Sparks) and a warm glow over a crimson
   sky. Flames grow with the counter; tongues flicker at ≤ 1 Hz noise. Link → 4:
   **morph**: the fire's heart (orange disc, low centre) swells, travels to
   where the sun or moon will stand and turns into its colour, then opens onto
   the sky. The big number and the bar sit on a card; flames are pulled toward
   the background near text.
4. **Rhythm: "sky of the day"** (built). By the report's peak hour: dawn 5–8
   peach/pink (Orange+Yellow, Magenta+Red), day 8–17 blue/cyan with a Yellow
   sun, dusk 17–21 orange/purple (Orange, Magenta, Blue+Magenta), night 21–5
   deep indigo (Shift(Blue) darkened) with twinkling stars and a crescent moon.
   Sky gradient, sun/moon on an arc that hugs the screen edges (so it is not
   under the card), slow rays (0.015 turns/s), two rows of drifting hills. The
   sun rises into place during the entry. Link → 5: iris from the sun.
   The hour grid and its legend sit on one card; the calendar shades are kept
   on exactly the theme background.
5. **Persona: "stage".** A colour per persona: owl indigo + moon (Blue, Fg),
   early bird sunrise (Orange, Yellow), weekend warrior neon (Magenta, Cyan),
   streak machine red-orange (Red, Orange), code surgeon clinical cyan/white
   (Cyan, Fg), steady shipper green (Green). Two spotlight beams (Triangles with
   Glow pools) sweeping slowly, concentric Rings, confetti (marks) once the
   name is typed. Beams sweep ±10° over 6 s. Link → 6: the spotlight pool
   becomes the biggest language blob (morph). The name's frame and the "why"
   line sit on the card.
6. **Languages: "liquid".** Each language's own colour (a fixed map, blended
   30 % toward the theme's nearest palette colour so it stays native). Blobs
   (metaballs) sized by share, drifting and merging slowly (≤ 2 px/s). Link →
   7: the largest blob becomes the sun of the orbit (morph). Bars and
   percentages on the card; blobs fill the margins.
7. **Projects: "orbit".** Yellow sun, planets in Blue, Magenta, Cyan, Green.
   Top project as a sun (Disc + Glow), the others as planets on Orbit rings
   (OrbitPoint), radius by rank, size by commits. Planets turn 0.01–0.03
   turns/s. Link → 8: stripes in Green and Red, the colours of the next story.
   The project list sits on its card.
8. **Lines: "rain".** Green and Red. Green "+" marks rising and red "−" marks
   falling, in the real ratio of added to deleted lines, as Sparks-like
   particles. 1–3 rows/s. Link → 9: dissolve into the word cloud (rim in Fg).
   The numbers sit on the card; rain only in the margins.
9. **Words: "cloud".** Fg and Muted at very low strength plus one accent hue.
   The user's top words drifting very faintly across the margins, as marks
   (never touching the card). 0.5 cells/s. Link → 10: blinds.
10. **Vs last year: "two mountains".** Teal (Shift(Cyan)) and gold
    (Yellow+Orange). Last year as a ghost silhouette (Polygon, 30 %), this year
    on top (Polygon, full), heights by commits. Mountains rise with the counter;
    a slow cloud band (Waves, band) drifts. Link → 11: iris from the higher
    peak, rim in gold. The delta and numbers on the card.
11. **Summary: "collector card".** All palette colours: a holographic gradient
    mesh (two RadialGradients + Stripes at low opacity, hue phase drifting 0.02
    turns/s), a rotating border (Ring/Stripes along the screen edge), confetti
    once. The summary table sits on its card; the hologram only around it.

## Wave 2C notes

- **6 Languages "liquid"** (built, `languages.go`). A lava lamp: deep plum
  liquid (Magenta+Red, darkened; a pale tint on light themes) with a heat
  glow from below, one wax blob per language (up to 8) whose area is that
  language's share of the lines. Colours are not brand RGB: each language
  maps to the theme palette slot nearest its brand colour (Go → Cyan, Rust →
  Orange, Python → Blue…), turned or toned a little; two blobs that would look
  alike are turned apart. Blobs bob in lanes in the side margins (across the
  width when the margins are thin) at ≤ 2 px/s, each with a droplet that drips
  off and rejoins. Drawn with `fx.XCLiquid` (metaballs with smooth colour
  mixing, no dots, compact reach so it is cheap). Motif: the biggest blob.
  Link → 7: **morph** (0.45 s) from the biggest blob into the sun.
- **7 Projects "orbit"** (built, `projects.go`). Top project = gold sun
  (halo, slowly breathing corona, white-hot core) in the left margin (top-left
  on narrow screens); up to 7 more projects as planets on ellipses with the sun
  at the left focus, further out the lower they rank, radius √(commits / top),
  shaded on the side away from the sun (`fx.XCSphere`), the runner-up with a
  ring; 0.01–0.03 turns/s. Deep blue/violet space, two drifting nebulae,
  sparse stars. Rings drawn with `fx.XCOrbit` (same pixels as `fx.Orbit`,
  visits only the ring). Motif: the sun. Link → 8: **stripes** (0.4 s), rim in
  the lines scene's motif colour.

## Wave 2A notes

- **1 Intro "scan"** (built, `intro.go`). Accent family on a deep (pale on
  light themes) diagonal backdrop with a halo behind the year. Hex rain
  (`fx.AHexRain`: pixel streaks plus digit marks) pours during the entry and
  thins to a drizzle while a halftone dot grid condenses around the year
  (dot size by distance to the year); a soft scanner beam (`fx.ABand`) sweeps
  down at 3 rows/s and swells the dots it passes. The year's own shimmer
  glint is off while the scene is on (it made `fx.Stage`'s contrast bound
  jitter on light themes); its slow gradient stays. Motif: a disc behind the
  year, in the accent. Link 1 → 2: **morph** (0.45 s), from the year to the
  busiest month's bar, accent turning green.
- **2 Commits "growth"** (built, `commits.go`). Greens and teal. Twelve
  bars, one per month, height = that month's commits (busiest = tallest,
  crowned with a slow glow; lit tops), rising staggered with the counter;
  behind them a fainter skyline of every week's commits (from the calendar);
  graph paper whose columns are the months; two wave bands drifting both
  ways at the base. Motif: the busiest month's bar, in Green. Link 2 → 3:
  **blinds** (0.45 s), rim in the fire's orange.
- **11 Summary "collector card"** (built, `summary.go`). Holographic foil
  (`fx.AHolo`) in the persona's four hues (night owl blue/magenta/cyan,
  early bird orange/yellow, weekend warrior magenta/cyan, streak machine
  red/orange, code surgeon cyan/white, steady shipper green), sliding 0.02
  sweeps/s with fine diagonal lines, two drifting sheens, a rounded border
  (`fx.ABorder`) whose colours turn around it with a glint every 15 s, and
  confetti (`fx.AConfetti`) that bursts once on entry and then rests at the
  edges, swaying. Motif: the card's centre in the persona's hue. Link
  10 → 11: **morph** (0.45 s), registered only if `vslast.go` has not
  declared the pair.
- Tests: `scene_intro_test.go`, `scene_commits_test.go`,
  `scene_summary_test.go` (contrast at 3 sizes × dark/light/dim × 4 entry
  points × 5 clocks, flash rate, fit, determinism, Off/Reduced, links,
  data-driven shapes, benchmarks).

## Wave 2D notes

- **8 Lines "rain"** (built, `lines.go`). Two-tone field: green (Tone(Green))
  rises from the bottom to the share of lines added, red (Tone(Red)) hangs
  over the rest, a slow meniscus wave where they meet (deep tones on dark
  themes, pale on light). One-pixel streaks with a soft head and fading
  tail: green `+` rising 1–2.25 rows/s, red `−` falling 1.5–3 rows/s,
  in the real ratio (held at 8–92 % so both show; a side with zero lines
  shows none; no lines at all: an even, quieter drizzle). More streaks
  towards the sides. Motif: where the fields meet, in the larger side's
  colour. Links: → words dissolve, → vs-last-year blinds (both 450 ms,
  registered from `lines.go`'s `init`).
- **10 Vs last year "two mountains"** (built, `vslast.go`). Last year: a
  ghost on the left (faint fill, dashed outline drawn over everything);
  this year: teal on the right with a gold-lit summit and contour lines,
  rising with the counter. Heights ∝ commits (winner 70 % of the screen,
  the other held at ≥ 12 % of that); no commits last year: one mountain.
  Gold sun high on the winner's side (out of the headline's card: the
  counting headline moves the card's edge, a sun or dark sky there would
  shimmer), slow glow, three drifting mist bands. On light themes the sky
  is kept pale for the same reason. Motif: the winner's summit, gold.
  Link → summary: morph, 450 ms.
- New primitives in `internal/fx/x_d_scenes.go`: `XDTrails` (glyph rain
  streaks), `XDRidge`, `XDContours`, `XDRidgeLine` (mountains), `XDRand`.

## Wave 2B notes

- **5 Persona "stage"** (built, `persona.go`). A theatre: side drapes tied
  back, a festooned valance, and a main curtain that rises during the entry
  (its folds are fixed in x, so the reveal never flickers) while the lights
  come on. Two soft spotlight cones (`fx.XBCone`) from lamps above the
  screen sweep ±7° over 12 s onto the name, with pools on the floor; rings
  ripple out from the text's card (`fx.XBRipples`, rounded rectangles,
  1.2 px/s); sparse confetti (W·H/110 pieces, ~1 row/s) after the name is
  typed, pastel near the text and vivid far from it. One world per persona
  id: night owl indigo, crescent moon, stars uncovered by the curtain; early
  bird a sunrise behind the stage, its rays around the name; weekend
  warrior neon magenta/cyan beams and a synthwave floor grid; streak
  machine red-orange with a slow sunburst; code surgeon clinical cyan/white
  graph paper and a heartbeat line; steady shipper green with crates on a
  conveyor. The light falls where the settled text is (`settledContent`).
  Motif: the spotlight on the name, in the light's colour. Links (declared
  in `persona.go`): rhythm → persona and persona → languages, both morph.
- **9 Words "cloud"** (built, `words.go`). A calm magenta haze with soft
  clouds drifting (< 1 px/s). The top words drift as giant 3×5 pixel
  letters (`fx.XBPixelText`, 22 % paint) in the lanes above and below the
  text; the rest as small faint marks (no styles, at most 2:1 against their
  cell) 0.2–0.4 cells/s, a whole cell at a time. A word fades out whole when
  any letter comes within 4 rows of text (tested), so none ever sits on
  the card or its soft edge. Words come in as the story settles. Links
  (declared in `words.go`): lines → words dissolve, words → vs-last-year
  blinds.

## Built-in presets

Without an Omarchy theme, `--theme auto` (the default) uses a built-in theme
when the terminal has 256+ colours, `NO_COLOR` is unset and motion is on, so
the scenes run everywhere (`internal/tui/preset.go`). Two presets, both from
Catppuccin (MIT): **dark** = Mocha, **light** = Latte with its mauve, pink and
green deepened for text. Every text colour (muted included) reads at 4.5:1 or
more on its background, also after 256-colour rounding; the calendar ramp
goes from the background to green, its quietest shade at 3:1. Dark is the
default; when the terminal answers the background query with a light colour
(luminance > 0.5) the model switches to light on that message (the first
frame waits up to 150 ms for it; the story and clock carry on through a
switch, the scene's held card is redrawn). A preset owns the screen
(`Theme.Fill`): View runs `fx.Fill` last, which gives every cell without a
background the preset's background (and its text colour where none is set)
and pads every line, keeping each cell's grapheme and colours byte for byte.
Stage and Compose run before it and still see blank cells as blank, so the
spotlight rule's "exactly the theme background" holds, now explicitly.
`--theme ansi`, `NO_COLOR` and `--no-motion` keep the 16-colour look byte for
byte. Tests: `theme_preset_test.go` (contrast, flash and fit of all 11
scenes with both presets, the fill, the switch).
