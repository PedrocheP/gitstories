package fx

import (
	"image/color"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestBlendAndFriends(t *testing.T) {
	a, b := lipgloss.Color("#000000"), lipgloss.Color("#ff8040")
	if got := Blend(a, b, 0); got != (RGB{}) {
		t.Errorf("Blend 0 = %v", got)
	}
	if got := Blend(a, b, 1); got != (RGB{255, 128, 64}) {
		t.Errorf("Blend 1 = %v", got)
	}
	if got := Blend(a, b, 0.5); got != (RGB{128, 64, 32}) {
		t.Errorf("Blend 0.5 = %v", got)
	}
	if got := Brighten(b, 1); got != white {
		t.Errorf("Brighten 1 = %v", got)
	}
	if got := Dim(b, 1); got != black {
		t.Errorf("Dim 1 = %v", got)
	}
	if got := ToRGB(b).Hex(); got != "#ff8040" {
		t.Errorf("Hex = %s", got)
	}
	if ToRGB(nil) != (RGB{}) {
		t.Error("nil should be black")
	}
}

func TestExact(t *testing.T) {
	for _, c := range []color.Color{lipgloss.Color("#123456"), RGB{1, 2, 3}, color.RGBA{1, 2, 3, 255}} {
		if !Exact(c) {
			t.Errorf("%T should be exact", c)
		}
	}
	for _, c := range []color.Color{nil, lipgloss.Color("4"), lipgloss.Color("200"), lipgloss.NoColor{}} {
		if Exact(c) {
			t.Errorf("%T should not be exact", c)
		}
	}
}

func TestStops(t *testing.T) {
	s := Stops{RGB{0, 0, 0}, RGB{200, 100, 0}, RGB{200, 200, 200}}
	if s.At(0) != (RGB{}) || s.At(1) != (RGB{200, 200, 200}) || s.At(0.5) != (RGB{200, 100, 0}) || s.At(0.25) != (RGB{100, 50, 0}) {
		t.Errorf("At: %v %v %v %v", s.At(0), s.At(1), s.At(0.5), s.At(0.25))
	}
	if s.At(-1) != s.At(0) || s.At(9) != s.At(1) {
		t.Error("At is not clamped")
	}
	// Loop goes there and back: no jump when the phase wraps.
	if s.Loop(1.5) != s.At(0.5) || s.Loop(2) != s.At(0) || s.Loop(2.25) != s.At(0.25) || s.Loop(-0.25) != s.At(0.25) {
		t.Error("Loop")
	}
	if (Stops{}).At(0.5) != (RGB{}) || (Stops{RGB{9, 9, 9}}).At(0.7) != (RGB{9, 9, 9}) {
		t.Error("short stops")
	}
}

func TestGradientKeepsText(t *testing.T) {
	text := "█▀█ ▀▀█\n█ █  ▀█\n▀▀▀ ▀▀▀\n日本 x"
	stops := Stops{lipgloss.Color("#f5c2e7"), lipgloss.Color("#89b4fa")}
	for _, out := range []string{
		Gradient(text, stops, 0.3),
		Shimmer(text, stops, 0.3, 0.5),
		TrueColor.Shimmer(text, stops, 0.3, 0.5),
		ANSI256.Gradient(text, stops, 0),
		ANSI16.Shimmer(text, stops, 0, 0.5),
		NoColor.Shimmer(text, stops, 0, 0.5),
	} {
		if got := ansi.Strip(out); got != text {
			t.Fatalf("text changed:\n%q\n%q", got, text)
		}
	}
	// Colours vary across a line with 256+ colours, not with 16, none at all
	// without colour.
	if n := strings.Count(Gradient(text, stops, 0), "38;2;"); n < 5 {
		t.Errorf("gradient uses %d colours", n)
	}
	if out := ANSI16.Gradient(text, stops, 0); strings.Contains(out, "38;2;137;180;250") {
		t.Errorf("16 colours should use the first stop only: %q", out)
	}
	if out := NoColor.Gradient(text, stops, 0); out != text {
		t.Errorf("no colour should be plain: %q", out)
	}
	// The glint brightens the cells it passes.
	plain, glint := Gradient("████████", stops, 0), Shimmer("████████", stops, 0, 0.5)
	if plain == glint {
		t.Error("shimmer did nothing")
	}
}

func TestFromColorProfile(t *testing.T) {
	for in, want := range map[colorprofile.Profile]Profile{
		colorprofile.TrueColor: TrueColor, colorprofile.ANSI256: ANSI256, colorprofile.ANSI: ANSI16,
		colorprofile.ASCII: NoColor, colorprofile.NoTTY: NoColor, colorprofile.Unknown: NoColor,
	} {
		if got := FromColorProfile(in); got != want {
			t.Errorf("%v → %v, want %v", in, got, want)
		}
	}
	if !TrueColor.Rich() || !ANSI256.Rich() || ANSI16.Rich() || NoColor.Rich() {
		t.Error("Rich")
	}
}
