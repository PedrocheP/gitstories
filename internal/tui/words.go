package tui

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/PedrocheP/gitstories/internal/fx"
	"github.com/PedrocheP/gitstories/internal/stats"
)

// 9 · Commit words and kinds

var wordsPage = story{id: "words", render: wordsStory, scene: &wordsScene}

// wordsScene is "cloud" (docs/ART-DIRECTION.md, 9): a calm magenta haze
// with soft clouds drifting through it, and your own top commit words
// drifting across the margins, very faintly. The top words go by as giant
// pixel letters made of colour (near, a little faster), the rest as small
// faint words (far, slower): slow parallax. They are decoration and must
// never pass for content: low contrast, no styles, never on the text's
// card (a word fades out whole before it gets near the card), and they
// come in only as the story settles.
var wordsScene = Scene{Name: "cloud", Colors: cloudColors, Paint: paintCloud, Motif: cloudMotif}

func init() {
	// The rain of + and − dissolves into the cloud (docs/ART-DIRECTION.md,
	// 8 → 9), and the cloud opens onto the mountains in blinds (9 → 10).
	sceneLinks[[2]string{"lines", "words"}] = linkSpec{fx.KindDissolve, 0.45}
	sceneLinks[[2]string{"words", "vs-last-year"}] = linkSpec{fx.KindBlinds, 0.45}
}

// cloudColors: two haze colours, the clouds, the small words' ink, the
// giant words' colour and a pink, all magentas from the theme: deeper than
// the theme's magenta on a dark theme, lighter on a light one, a calm field.
func cloudColors(c canvas) []fx.RGB {
	p := c.pal
	dl := -0.32
	if !p.Dark() {
		dl = 0.22
	}
	puff := fx.Tone(p.Magenta, dl/2, 0.9)
	return []fx.RGB{
		fx.Tone(fx.Blend(p.Magenta, p.Blue, 0.2), dl-0.06, 0.8),
		fx.Tone(fx.Blend(p.Magenta, p.Red, 0.25), dl, 0.85),
		puff,
		fx.Blend(puff, p.Fg, 0.35),
		fx.Blend(puff, p.Fg, 0.2),
		fx.Tone(fx.Shift(p.Magenta, -25), dl/2, 1),
	}
}

// cloudBand is a lane of rows free of text, open for a giant word: pixels
// y0…y1, its letters scale pixels per font pixel.
type cloudBand struct{ y0, y1, scale float64 }

// cloudWords are the report's top words the cloud can show: clean, one
// cell per letter.
func cloudWords(r *stats.Report) []stats.WordCount {
	var ws []stats.WordCount
	for _, w := range r.Words.Top {
		s := strings.TrimSpace(clean(w.Word))
		if s == "" || ansi.StringWidth(s) != utf8.RuneCountInString(s) {
			continue
		}
		ws = append(ws, stats.WordCount{Word: s, Count: max(w.Count, 1)})
	}
	return ws
}

// cloudClear is how many rows a drifting word keeps from any text: past
// the card and its soft edge (fx.ScrimMargin + fx.ScrimFeather).
const cloudClear = 4

// cloudLayout maps the settled text and finds the lanes above and below
// it, cloudClear rows from any text, tall enough for giant letters (5 rows
// or more).
func cloudLayout(c canvas, w, h int) (contentMap, []cloudBand) {
	cm := settledContent(c, w, h, wordsStory)
	var bands []cloudBand
	lanes := [][2]int{{cloudClear, h - 1 - cloudClear}}
	if cm.top <= cm.bottom {
		lanes = [][2]int{{cloudClear, cm.top - cloudClear}, {cm.bottom + cloudClear, h - 1 - cloudClear}}
	}
	for _, l := range lanes {
		rows := l[1] - l[0] + 1
		scale := math.Floor(math.Min(float64(2*rows)/5, 4))
		if scale < 2 {
			continue
		}
		mid := float64(l[0] + l[1] + 1) // pixels
		bands = append(bands, cloudBand{mid - 2.5*scale, mid + 2.5*scale, scale})
	}
	return cm, bands
}

func paintCloud(c canvas, cv *fx.Canvas, col []fx.RGB) {
	pw, ph := float64(cv.PW()), float64(cv.PH())
	hazeA, hazeB, puff, ink, giant, pink := col[0], col[1], col[2], col[3], col[4], col[5]

	// A calm haze, and soft clouds drifting through it (under a pixel a
	// second).
	fx.LinearGradient(cv, 0, 0, pw, ph, fx.Stops{hazeA, hazeB}, 0.75)
	for i := range 6 {
		var p rand.PCG
		p.Seed(c.seed, uint64(i)+100)
		u := func() float64 { return float64(p.Uint64()>>11) / (1 << 53) }
		r := (0.2 + 0.15*u()) * ph
		x := math.Mod(u()*(pw+2*r)+c.clock*(0.3+0.4*u()), pw+2*r) - r
		y := (0.1 + 0.8*u()) * ph
		cl := puff
		if i%2 == 1 {
			cl = pink
		}
		fx.Glow(cv, x, y, r, cl, 0.3)
	}

	words := cloudWords(c.r)
	if len(words) == 0 {
		return
	}
	in := fx.Smoothstep(phase(c.t, 0.3, 1))
	cm, bands := cloudLayout(c, cv.W, cv.H)

	// Giant words (near): one per lane, the top word first, drifting left
	// above the text and right below it, 0.6 pixels a second.
	for i, b := range bands {
		word := words[min(i, len(words)-1)].Word
		wpx := fx.XBPixelTextWidth(word, b.scale)
		span := pw + wpx + 24
		off := math.Mod(float64(c.seed>>uint(8*i)&0xff)/255*span+c.clock*0.6, span)
		x := pw + 12 - off
		if i%2 == 1 {
			x = off - wpx - 12
		}
		fx.XBPixelText(cv, x, b.y0, b.scale, word, giant, 0.22*in)
	}

	// Small words (far): two per even row outside the lanes, drifting left
	// 0.2–0.4 cells a second, a whole cell at a time (letters never blur
	// into each other). A word fades out whole before it nears the card.
	top := float64(words[0].Count)
	for y := 2; y < cv.H-1; y += 2 {
		inLane := false
		for _, b := range bands {
			if float64(2*y+2) > b.y0-2 && float64(2*y) < b.y1+2 {
				inLane = true
			}
		}
		if inLane {
			continue
		}
		for k := range 2 {
			var p rand.PCG
			p.Seed(c.seed, uint64(y*2+k)+1000)
			u := func() float64 { return float64(p.Uint64()>>11) / (1 << 53) }
			wc := words[int(u()*float64(len(words)))%len(words)]
			letters := []rune(wc.Word)
			n := len(letters)
			span := float64(cv.W + n + 8)
			speed := 0.2 + 0.2*u()
			start := u()
			x := int(math.Floor(float64(cv.W) + 4 - math.Mod((start+float64(k)/2)*span+speed*c.clock, span)))
			near := math.Inf(1)
			for j := range n {
				near = min(near, cm.dist(float64(x+j), float64(y), 2*cloudClear))
			}
			a := in * (0.22 + 0.18*float64(wc.Count)/top) * fx.Smoothstep((near-cloudClear)/2)
			if !(a > 0) {
				continue
			}
			cl := ink
			if (y/2+k)%2 == 1 {
				cl = pink
			}
			for j, r := range letters {
				cv.Mark(x+j, y, r, cl, a)
			}
		}
	}
}

// cloudMotif is the cloud's first lane (where the top word drifts), or the
// middle of the screen, in the clouds' magenta.
func cloudMotif(c canvas, w, h int, col []fx.RGB) fx.Motif {
	m := fx.Motif{X: float64(w) / 2, Y: float64(h), R: float64(h) / 3, Color: col[2]}
	if _, bands := cloudLayout(c, w, h); len(bands) > 0 && len(cloudWords(c.r)) > 0 {
		b := bands[0]
		m.Y, m.R = (b.y0+b.y1)/2, math.Max((b.y1-b.y0)/2, 4)
	}
	return m
}

func hasWords(r *stats.Report) bool {
	if len(r.Words.Top) > 0 {
		return true
	}
	for _, n := range r.Words.Kinds {
		if n > 0 {
			return true
		}
	}
	return false
}

func wordsStory(c canvas) string {
	t, r := c.txt.Words, c.r
	side := c.w >= 72 // two columns when there is room, one above the other if not
	colW := c.blockW()
	maxRows := 8
	if side {
		colW = (c.blockW() - 4) / 2
	} else {
		maxRows = 4
	}
	p := phase(c.t, 0.1, 0.9)

	var top string
	if len(r.Words.Top) > 0 && c.t >= 0.3 {
		w := r.Words.Top[0]
		top = fmt.Sprintf(t.TopWord, c.hl(clean(w.Word)), c.hl(c.num(w.Count)))
		if w.Count == 1 {
			top = fmt.Sprintf(t.TopWordOne, c.hl(clean(w.Word)))
		}
	}

	var wordRows []barRow
	for i, w := range r.Words.Top {
		if i >= min(maxRows, 5) {
			break
		}
		times := fmt.Sprintf(t.Times, c.num(w.Count))
		if w.Count == 1 {
			times = t.TimesOne
		}
		wordRows = append(wordRows, barRow{
			label: clean(w.Word),
			frac:  float64(w.Count) / float64(max(r.Words.Top[0].Count, 1)),
			value: times,
		})
	}

	// Kinds: only the ones that happened, in the order stats.Kinds gives.
	total := 0
	for _, n := range r.Words.Kinds {
		total += max(n, 0)
	}
	var kinds []string
	for _, k := range stats.Kinds {
		if r.Words.Kinds[k] > 0 {
			kinds = append(kinds, k)
		}
	}
	if len(kinds) > maxRows { // keep the biggest, still in the usual order
		keep := slices.Clone(kinds)
		sort.SliceStable(keep, func(i, j int) bool { return r.Words.Kinds[keep[i]] > r.Words.Kinds[keep[j]] })
		keep = keep[:maxRows]
		kinds = slices.DeleteFunc(kinds, func(k string) bool { return !slices.Contains(keep, k) })
	}
	var kindRows []barRow
	for _, k := range kinds {
		share := float64(r.Words.Kinds[k]) / float64(max(total, 1))
		name := t.Kinds[k]
		if name == "" {
			name = k
		}
		kindRows = append(kindRows, barRow{label: name, frac: share, value: fmt.Sprintf("%d%%", pct(share))})
	}

	column := func(head, why string, rows []barRow) string {
		if len(rows) == 0 {
			return ""
		}
		why = lipgloss.NewStyle().Width(colW).Render(fg(c.th.Muted).Render(why))
		return c.heading(head) + "\n" + why + "\n" + c.barRows(rows, colW, p)
	}
	left := column(t.WordsHead, t.WordsWhy, wordRows)
	right := column(t.KindsHead, t.KindsWhy, kindRows)

	var body string
	switch {
	case side && left != "" && right != "":
		gap := strings.Repeat(" ", 4)
		body = centerBlock(c.w, lipgloss.JoinHorizontal(lipgloss.Top,
			lipgloss.NewStyle().Width(colW).Render(left), gap, lipgloss.NewStyle().Width(colW).Render(right)))
	default:
		return stack(c.h, center(c.w, top), centerBlock(c.w, left), centerBlock(c.w, right))
	}
	return stack(c.h, center(c.w, top), body)
}
