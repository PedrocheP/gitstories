package fx

import "math"

// Clamp01 limits x to 0…1 (NaN becomes 0).
func Clamp01(x float64) float64 {
	switch {
	case x > 1:
		return 1
	case x > 0:
		return x
	default:
		return 0 // also NaN
	}
}

// Lerp goes from a (t = 0) to b (t = 1). t is not clamped.
func Lerp(a, b, t float64) float64 { return a + float64((b-a)*t) }

// Phase maps a progress t to the progress of one part that runs from `from`
// to `to` (0 before, 1 after), so parts of a story can come in turn.
func Phase(t, from, to float64) float64 {
	if to <= from {
		if t >= to {
			return 1
		}
		return 0
	}
	return Clamp01((t - from) / (to - from))
}

// Every easing below takes t in 0…1 (clamped), returns 0 at t = 0 and 1 at
// t = 1. Linear, OutCubic, OutQuart, InOutCubic, InOutSine, Smoothstep and
// Spring with bounce 0 never go back; OutBack, OutElastic and a bouncy Spring
// overshoot 1 on purpose.

// Linear is no easing at all.
func Linear(t float64) float64 { return Clamp01(t) }

// OutCubic starts fast and lands softly: the default for things that arrive.
func OutCubic(t float64) float64 {
	u := 1 - Clamp01(t)
	return 1 - u*u*u
}

// OutQuart lands even softer than OutCubic.
func OutQuart(t float64) float64 {
	u := 1 - Clamp01(t)
	return 1 - u*u*u*u
}

// InOutCubic starts and ends slowly: the default for things that move across.
func InOutCubic(t float64) float64 {
	t = Clamp01(t)
	if t < 0.5 {
		return 4 * t * t * t
	}
	u := -2*t + 2
	return 1 - float64(u*u*u)/2
}

// InOutSine is the gentlest start and end; good for loops and breathing.
func InOutSine(t float64) float64 {
	return Clamp01(0.5 - 0.5*math.Cos(math.Pi*Clamp01(t)))
}

// Smoothstep is the classic 3t²−2t³.
func Smoothstep(t float64) float64 {
	t = Clamp01(t)
	return t * t * float64(3-2*t)
}

// OutBack overshoots a little (about 10 %) and settles back: a "pop".
func OutBack(t float64) float64 {
	t = Clamp01(t)
	if t == 1 {
		return 1
	}
	const c1 = 1.70158
	const c3 = c1 + 1
	u := t - 1
	return 1 + c3*u*u*u + c1*u*u
}

// OutElastic wobbles around 1 before it settles: use sparingly, for one
// headline at most.
func OutElastic(t float64) float64 {
	t = Clamp01(t)
	if t == 0 || t == 1 {
		return t
	}
	const c4 = 2 * math.Pi / 3
	return math.Pow(2, -10*t)*math.Sin(float64(t*10-0.75)*c4) + 1
}

// Spring is the step response of a damped spring over normalised time: 0 at
// t = 0, exactly 1 from t = 1 on. bounce 0 is critically damped (no
// overshoot, like the stories' counters); bounce towards 1 wobbles more.
// It is the closed form of what harmonica computes frame by frame, so a
// story can ask "where is the spring at t" without keeping state.
func Spring(t, bounce float64) float64 {
	t = Clamp01(t)
	if t == 1 {
		return 1
	}
	b := Clamp01(bounce) * 0.9
	const k = 9.0 // decay: e^-9 ≈ 0.0001 left at t = 1
	raw := func(t float64) float64 {
		if b == 0 {
			return 1 - math.Exp(-k*t)*float64(1+k*t)
		}
		w := k * b / math.Sqrt(1-b*b) // damped frequency for damping ratio √(1−b²)
		return 1 - math.Exp(-k*t)*(math.Cos(w*t)+k/w*math.Sin(w*t))
	}
	return raw(t) / raw(1)
}

// MaxHz is the fastest any brightness may pulse (the "no flashing" rule).
const MaxHz = 3.0

// Breathe is a soft 0→1→0 pulse at hz cycles per second (capped at MaxHz),
// as a pure function of a clock in seconds.
func Breathe(clock, hz float64) float64 {
	hz = math.Min(math.Abs(hz), MaxHz)
	return 0.5 - 0.5*math.Cos(2*math.Pi*hz*clock)
}

// Sweep is where a shimmer glint is, as a pure function of a clock in
// seconds: it crosses from −0.25 to 1.25 (text spans 0…1) in `travel`
// seconds, then rests off-text until the next period starts. Feed it to
// Shimmer.
func Sweep(clock, period, travel float64) float64 {
	if period <= 0 || travel <= 0 {
		return -1
	}
	travel = math.Min(travel, period)
	c := math.Mod(clock, period)
	if c < 0 {
		c += period
	}
	if c > travel {
		return -1
	}
	return -0.25 + 1.5*InOutSine(c/travel)
}
