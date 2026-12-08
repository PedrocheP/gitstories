package fx

import (
	"image/color"
	"math"
	"math/rand/v2"
)

// Every effect below is a pure function of its arguments: it draws into l
// (which gives the size) from a seed and a clock in seconds, and the same
// arguments always draw the same frame. Effects use full theme colours and
// intensities 0…1; Compose makes them faint. They keep the "no flashing"
// rule themselves: nothing they draw changes brightness faster than MaxHz
// (moving particles use Splat, so they glide between cells).

// rng is a PCG stream per particle: particle i of seed s always gets the same
// numbers, without any state kept between frames.
type rng struct{ p rand.PCG }

func newRng(seed, stream uint64) rng {
	var r rng
	r.p.Seed(seed, stream)
	return r
}

func (r *rng) float() float64 { return float64(r.p.Uint64()>>11) / (1 << 53) }
func (r *rng) intn(n int) int { return int(r.p.Uint64() % uint64(max(n, 1))) }

// fmod is x mod m in [0, m).
func fmod(x, m float64) float64 {
	v := math.Mod(x, m)
	if v < 0 {
		v += m
	}
	return v
}

const hexDigits = "0123456789abcdef"

// Rain is slow digital rain of hexadecimal digits, like commit hashes going
// by (random digits, never real data). Streams fall in every other column at
// 1–3 rows a second; each head fades in and its tail fades out, so no cell
// blinks. c is the colour of the streams (the theme accent suits it).
func Rain(l *Layer, seed uint64, clock float64, c color.Color) {
	col := ToRGB(c)
	h := float64(l.H)
	for lane := 0; 2*lane < l.W; lane++ {
		x := 2*lane + int(seed&1)
		r := newRng(seed, uint64(lane))
		if r.float() > 0.55 {
			continue // an empty lane: rain, not a wall
		}
		speed := 1.0 + 2.0*r.float() // rows per second
		tail := 5 + r.intn(9)
		gap := h * (0.4 + 1.2*r.float())
		cycle := h + float64(tail) + gap
		head := fmod(clock*speed+r.float()*cycle, cycle) - 1
		glyphPhase := r.float()
		for y := int(math.Floor(head - float64(tail))); y <= int(math.Floor(head))+1; y++ {
			if y < 0 || y >= l.H {
				continue
			}
			d := head - float64(y) // how far the head is past this row
			var i float64
			switch {
			case d < -1 || d > float64(tail):
				continue
			case d < 0:
				i = 1 + d // the head arriving
			default:
				i = math.Pow(1-d/float64(tail), 1.6)
			}
			// The digit under a stream changes now and then, slowly.
			g := newRng(seed^0x9e3779b97f4a7c15, uint64(y)<<20|uint64(x)<<1)
			epoch := uint64(math.Floor(clock*0.4 + glyphPhase + g.float()))
			g = newRng(seed^epoch, uint64(y)<<20|uint64(x))
			glow := blend(col, white, 0.3*Clamp01(1-math.Abs(d)))
			l.plot(x, y, rune(hexDigits[g.intn(16)]), glow, i)
		}
	}
}

var starGlyphs = []rune("····∙∙+*")

// Stars are fixed points that twinkle slowly (one breath every 4–20 s).
func Stars(l *Layer, seed uint64, clock float64, c color.Color) {
	col := ToRGB(c)
	n := l.W * l.H / 70
	for i := range n {
		r := newRng(seed, uint64(i))
		x, y := r.intn(l.W), r.intn(l.H)
		hz := 0.05 + 0.2*r.float()
		low := 0.15 + 0.3*r.float()
		g := starGlyphs[r.intn(len(starGlyphs))]
		l.plot(x, y, g, col, low+(1-low)*Breathe(clock+r.float()/hz, hz))
	}
}

// Embers rise slowly from the bottom, swaying, and fade out as they climb.
// Their colour goes along stops over their life (warm to cool, say).
func Embers(l *Layer, seed uint64, clock float64, stops Stops) {
	n := max(4, l.W*l.H/110)
	h := float64(l.H)
	for i := range n {
		r := newRng(seed, uint64(i))
		life := 10 + 8*r.float() // seconds
		start := r.float()
		k := math.Floor(clock/life + start) // which life this is
		age := clock/life + start - k       // 0…1 through it
		born := newRng(seed^uint64(k)*0x632be59bd9b4e019, uint64(i))
		x0 := born.float() * float64(l.W)
		rise := h * (0.35 + 0.35*r.float())
		sway := 1 + 2*r.float()
		ph := r.float()
		x := x0 + sway*math.Sin(2*math.Pi*(age*0.7+ph))
		y := h - 0.5 - age*rise
		s := math.Sin(math.Pi * age)
		glyph := '·'
		if r.float() < 0.25 {
			glyph = '•'
		}
		l.splat(x, y, glyph, stops.At(age), (0.5+0.5*r.float())*s*math.Sqrt(s))
	}
}

var confettiGlyphs = []rune("▪•◆*+~▴")

// Confetti is one slow, floating burst from (ox, oy), elapsed seconds after
// it went off; it is gone after about 5 s. Each piece takes a colour from
// stops.
func Confetti(l *Layer, seed uint64, elapsed, ox, oy float64, stops Stops) {
	if elapsed < 0 {
		return
	}
	n := 40 + l.W/3
	const drag, gravity = 0.7, 1.2 // per second; rows per second²
	t := elapsed
	spread := (1 - math.Exp(-drag*t)) / drag
	for i := range n {
		r := newRng(seed, uint64(i))
		life := 3 + 2*r.float()
		if t > life {
			continue
		}
		ang := -math.Pi/2 + (r.float()-0.5)*math.Pi*0.9 // upwards, ±80°
		sp := 2 + 2.5*r.float()                         // rows per second
		vx, vy := 2*sp*math.Cos(ang), sp*math.Sin(ang)  // two columns ≈ one row
		x := ox + vx*spread
		y := oy + vy*spread + gravity/drag*(t-spread)
		in := Smoothstep(t / 0.35)
		out := 1 - Smoothstep((t-0.55*life)/(0.45*life))
		l.splat(x, y, confettiGlyphs[r.intn(len(confettiGlyphs))], stops.At(r.float()), in*out)
	}
}

// Aurora is a slow, wide band of light that drifts and ripples across the
// upper part of the screen, coloured along stops.
func Aurora(l *Layer, seed uint64, clock float64, stops Stops) {
	r := newRng(seed, 0)
	p1, p2, p3 := 2*math.Pi*r.float(), 2*math.Pi*r.float(), 2*math.Pi*r.float()
	h := float64(l.H)
	for x := range l.W {
		u := float64(x) / float64(max(l.W, 1))
		center := h * (0.3 + 0.12*math.Sin(2*math.Pi*u*0.9+clock*0.11+p1) + 0.06*math.Sin(2*math.Pi*u*2.3-clock*0.17+p2))
		thick := h * (0.12 + 0.05*math.Sin(2*math.Pi*u*1.7+clock*0.13+p3))
		rays := 0.55 + 0.45*math.Sin(2*math.Pi*u*5+clock*0.35+p1)
		col := stops.Loop(u*0.8 + clock*0.015)
		for y := range l.H {
			d := (float64(y) - center) / thick
			if d > 0 {
				d *= 1.6 // a sharper lower edge, like the real thing
			}
			i := math.Exp(-d*d) * rays
			if i < 0.04 {
				continue
			}
			l.plot(x, y, '░', col, i)
		}
	}
}
