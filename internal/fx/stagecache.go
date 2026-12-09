package fx

import (
	"math"
	"sync"
)

// Stage runs on every frame, but the screens it protects (the story's
// settled text, which is also what a transition holds) rarely change from
// one frame to the next. What it reads from them (their cells, where text
// is, the luminance band text allows and the distance of every cell to the
// nearest text) depends only on the screen text, its size and the theme,
// so it is kept for the last few screens. Everything cached is read-only.

// parsedKey is what a parsed screen depends on besides its text.
type parsedKey struct {
	w, h       int
	base, text RGB
}

// parsed is one screen of content cut into cells, with what Stage needs.
type parsed struct {
	src    string
	key    parsedKey
	f      frame
	solid  []bool  // cells that show content
	lo, hi float64 // the luminance band its text colours allow (see Stage)
}

func newParsed(s string, key parsedKey) *parsed {
	p := &parsed{src: s, key: key, f: parseFrame(s, key.w, key.h)}
	p.solid = make([]bool, key.w*key.h)
	p.lo, p.hi = 0, 1
	lb := lum(key.base)
	seen := make([]bool, len(p.f.pens))
	for i := range p.f.cells {
		c := &p.f.cells[i]
		if !c.solid {
			continue
		}
		p.solid[i] = true
		if seen[c.pen] {
			continue
		}
		seen[c.pen] = true
		pl := resolvePen(p.f.pens[c.pen])
		if pl.hasBg || pl.reverse {
			continue // on a background of its own: not ours to protect
		}
		fg := key.text
		if pl.hasFg {
			fg = pl.fg
		}
		l := lum(fg)
		if contrastL(l, lb) < MinContrast {
			continue // the theme's own low-contrast colour: the margin guards it
		}
		const t = MinContrast + 0.15 // room for 8-bit rounding
		if l > lb {
			p.hi = min(p.hi, (l+0.05)/t-0.05)
		} else {
			p.lo = max(p.lo, t*(l+0.05)-0.05)
		}
	}
	return p
}

// parsedCache keeps the most recently used parsed screens.
type parsedCache struct {
	mu sync.Mutex
	l  []*parsed // most recent first
}

const parsedCacheSize = 8

var stageParsed parsedCache

func (c *parsedCache) get(s string, key parsedKey) *parsed {
	c.mu.Lock()
	for i, p := range c.l {
		if p.key == key && p.src == s {
			copy(c.l[1:i+1], c.l[:i])
			c.l[0] = p
			c.mu.Unlock()
			return p
		}
	}
	c.mu.Unlock()
	p := newParsed(s, key)
	c.mu.Lock()
	if len(c.l) < parsedCacheSize {
		c.l = append(c.l, nil)
	}
	copy(c.l[1:], c.l)
	c.l[0] = p
	c.mu.Unlock()
	return p
}

// distKey is a pair of screens (b may be nil).
type distKey struct{ a, b *parsed }

type distEntry struct {
	key  distKey
	reac float64
	dist []float32
}

type distCache struct {
	mu sync.Mutex
	l  []distEntry // most recent first
}

const distCacheSize = 4

var stageDist distCache

// get is scrimDistance of the cells where a or b show content.
func (c *distCache) get(a, b *parsed, reach float64) []float32 {
	key := distKey{a, b}
	c.mu.Lock()
	for i, e := range c.l {
		if e.key == key && e.reac == reach {
			copy(c.l[1:i+1], c.l[:i])
			c.l[0] = e
			c.mu.Unlock()
			return e.dist
		}
	}
	c.mu.Unlock()
	w, h := a.key.w, a.key.h
	solid := a.solid
	if b != nil {
		solid = make([]bool, w*h)
		for i := range solid {
			solid[i] = a.solid[i] || b.solid[i]
		}
	}
	d := scrimDistance(solid, w, h, int(math.Ceil(reach)))
	e := distEntry{key, reach, d}
	c.mu.Lock()
	if len(c.l) < distCacheSize {
		c.l = append(c.l, distEntry{})
	}
	copy(c.l[1:], c.l)
	c.l[0] = e
	c.mu.Unlock()
	return d
}

// Scratch screens: the overlay of one frame is as big as the screen and
// short-lived, so frames reuse them.
var overlayPool sync.Pool

func getOverlays(n int) []overlay {
	if v, ok := overlayPool.Get().(*[]overlay); ok && cap(*v) >= n {
		o := (*v)[:n]
		clear(o)
		return o
	}
	return make([]overlay, n)
}

func putOverlays(o []overlay) { overlayPool.Put(&o) }

// Scratch cells for frames that live for one call (a transition frame and
// the incoming screen it is cut from).
var cellPool sync.Pool

// getCells returns n cells, not cleared: callers set every one.
func getCells(n int) []pcell {
	if v, ok := cellPool.Get().(*[]pcell); ok && cap(*v) >= n {
		return (*v)[:n]
	}
	return make([]pcell, n)
}

func putCells(c []pcell) { cellPool.Put(&c) }
