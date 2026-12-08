package fx

import (
	"math"
	"testing"
)

func TestEasings(t *testing.T) {
	const eps = 1e-12
	for _, e := range []struct {
		name      string
		f         func(float64) float64
		monotonic bool
		overshoot bool // goes past 1 on the way
	}{
		{"Linear", Linear, true, false},
		{"OutCubic", OutCubic, true, false},
		{"OutQuart", OutQuart, true, false},
		{"InOutCubic", InOutCubic, true, false},
		{"InOutSine", InOutSine, true, false},
		{"Smoothstep", Smoothstep, true, false},
		{"Spring0", func(t float64) float64 { return Spring(t, 0) }, true, false},
		{"Spring0.6", func(t float64) float64 { return Spring(t, 0.6) }, false, true},
		{"OutBack", OutBack, false, true},
		{"OutElastic", OutElastic, false, true},
	} {
		t.Run(e.name, func(t *testing.T) {
			if v := e.f(0); math.Abs(v) > eps {
				t.Errorf("f(0) = %v", v)
			}
			if v := e.f(1); math.Abs(v-1) > eps {
				t.Errorf("f(1) = %v", v)
			}
			// Out of range and NaN inputs are clamped.
			if e.f(-3) != e.f(0) || e.f(7) != e.f(1) || e.f(math.NaN()) != e.f(0) {
				t.Errorf("not clamped: f(-3)=%v f(7)=%v f(NaN)=%v", e.f(-3), e.f(7), e.f(math.NaN()))
			}
			prev, peak := 0.0, 0.0
			for i := 1; i <= 1000; i++ {
				v := e.f(float64(i) / 1000)
				if e.monotonic && v < prev-eps {
					t.Fatalf("goes back at t=%v: %v < %v", float64(i)/1000, v, prev)
				}
				if !e.monotonic && (v < -0.5 || v > 1.5) {
					t.Fatalf("wild value at t=%v: %v", float64(i)/1000, v)
				}
				prev, peak = v, max(peak, v)
			}
			if e.overshoot != (peak > 1+1e-9) {
				t.Errorf("overshoot = %v, want %v (peak %v)", peak > 1, e.overshoot, peak)
			}
		})
	}
}

func TestPhaseLerpClamp(t *testing.T) {
	if Phase(0.1, 0.2, 0.6) != 0 || math.Abs(Phase(0.4, 0.2, 0.6)-0.5) > 1e-12 || Phase(0.9, 0.2, 0.6) != 1 {
		t.Error("Phase")
	}
	if Phase(0.5, 0.5, 0.5) != 1 || Phase(0.4, 0.5, 0.5) != 0 {
		t.Error("Phase with an empty range")
	}
	if Lerp(2, 4, 0.25) != 2.5 || Clamp01(math.Inf(1)) != 1 || Clamp01(math.Inf(-1)) != 0 {
		t.Error("Lerp/Clamp01")
	}
}

func TestBreatheAndSweep(t *testing.T) {
	// Breathe is capped at MaxHz: asking for 50 Hz pulses at 3 Hz.
	if a, b := Breathe(0.1, 50), Breathe(0.1, MaxHz); a != b {
		t.Errorf("Breathe not capped: %v vs %v", a, b)
	}
	for c := 0.0; c < 10; c += 0.01 {
		if v := Breathe(c, 0.4); v < 0 || v > 1 {
			t.Fatalf("Breathe(%v) = %v", c, v)
		}
		s := Sweep(c, 6, 1.6)
		if s != -1 && (s < -0.25-1e-9 || s > 1.25+1e-9) {
			t.Fatalf("Sweep(%v) = %v", c, s)
		}
	}
	if Sweep(0, 6, 1.6) != -0.25 || Sweep(3, 6, 1.6) != -1 || Sweep(-5.2, 6, 1.6) == -1 {
		t.Errorf("Sweep: %v %v %v", Sweep(0, 6, 1.6), Sweep(3, 6, 1.6), Sweep(-5.2, 6, 1.6))
	}
}
