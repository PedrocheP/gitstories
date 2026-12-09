package fx

import "testing"

// XCOrbit paints exactly what Orbit paints, only faster.
func TestXCOrbitMatchesOrbit(t *testing.T) {
	for _, o := range [][5]float64{
		{40, 20, 30, 12, 1}, {10, 30, 60, 25, 1}, {80, 5, 150, 40, 2}, {40, 20, 3, 2, 1},
		{-20, 10, 90, 70, 1}, {40, 20, 0.5, 0.5, 3}, {40, 20, 20, 1.5, 1}, {40.3, 24.7, 33.3, 11.1, 1.5},
	} {
		a, b := NewCanvas(80, 24, RGB{10, 10, 30}), NewCanvas(80, 24, RGB{10, 10, 30})
		Orbit(a, o[0], o[1], o[2], o[3], o[4], RGB{200, 180, 90}, 0.7)
		XCOrbit(b, o[0], o[1], o[2], o[3], o[4], RGB{200, 180, 90}, 0.7)
		for y := range a.PH() {
			for x := range a.PW() {
				ca, aa := a.Pixel(x, y)
				cb, ab := b.Pixel(x, y)
				if ca != cb || aa != ab {
					t.Fatalf("%v: pixel %d,%d: %v %v vs %v %v", o, x, y, ca, aa, cb, ab)
				}
			}
		}
	}
}

// XCLiquid and XCSphere stay inside the canvas, take any input and paint.
func TestXCShapesAreSafe(t *testing.T) {
	for _, sz := range [][2]int{{0, 0}, {1, 1}, {80, 24}} {
		c := NewCanvas(sz[0], sz[1], RGB{})
		XCLiquid(c, nil, 0.2, 1)
		XCLiquid(c, []Blob{{X: 40, Y: 24, R: 10, Color: RGB{200, 0, 0}}, {X: 1e9, Y: -1e9, R: 3}, {R: 0}, {X: 40, Y: 24, R: -2}}, 0.3, 1)
		XCSphere(c, 40, 24, 8, 0, 0, RGB{255, 255, 255}, RGB{}, 1)
		XCSphere(c, 40, 24, 0, 1, 1, RGB{255, 255, 255}, RGB{}, 1)
		if sz[0] == 80 {
			if _, a := c.Pixel(40, 24); a < 0.99 {
				t.Errorf("nothing painted at the centre: %v", a)
			}
			if _, a := c.Pixel(0, 0); a != 0 {
				t.Errorf("painted far away: %v", a)
			}
		}
	}
	// Lit from the left: the left side is lighter than the right.
	c := NewCanvas(40, 20, RGB{})
	XCSphere(c, 20, 20, 10, -1, 0, RGB{255, 255, 255}, RGB{}, 1)
	l, _ := c.Pixel(13, 20)
	r, _ := c.Pixel(27, 20)
	if Luminance(l) <= Luminance(r) {
		t.Errorf("lit side %v, dark side %v", l, r)
	}
}
