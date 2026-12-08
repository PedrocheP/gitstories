package fx

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

func TestTransitionsEnds(t *testing.T) {
	const w, h = 60, 20
	a := knownScreen(w, h)
	b := lipgloss.Place(w, h, lipgloss.Left, lipgloss.Top, lipgloss.NewStyle().Foreground(lipgloss.Color("#a6e3a1")).Render("next story 日本"))
	for name, tr := range map[string]func(p float64) string{
		"slide":     func(p float64) string { return Slide(a, b, w, h, p, Forward) },
		"slideBack": func(p float64) string { return Slide(a, b, w, h, p, Back) },
		"wipe":      func(p float64) string { return Wipe(a, b, w, h, p, Forward) },
		"wipeBack":  func(p float64) string { return Wipe(a, b, w, h, p, Back) },
		"dissolve":  func(p float64) string { return Dissolve(a, b, w, h, p, 7) },
	} {
		if got := tr(0); got != Fit(a, w, h) {
			t.Errorf("%s at 0 is not the old screen", name)
		}
		if got := tr(1); got != Fit(b, w, h) {
			t.Errorf("%s at 1 is not the new screen", name)
		}
		for _, p := range []float64{-1, 0.1, 0.33, 0.5, 0.77, 0.99, 2} {
			out := tr(p)
			lines := strings.Split(out, "\n")
			if len(lines) != h {
				t.Fatalf("%s p=%v: %d lines", name, p, len(lines))
			}
			for i, l := range lines {
				if ansi.StringWidth(l) != w {
					t.Fatalf("%s p=%v: line %d is %d wide: %q", name, p, i, ansi.StringWidth(l), ansi.Strip(l))
				}
			}
			if out != tr(p) {
				t.Fatalf("%s p=%v is not deterministic", name, p)
			}
		}
	}
}

func TestSlideMovesWholeColumns(t *testing.T) {
	a := strings.Repeat("A", 10) + "\n" + strings.Repeat("A", 10)
	b := strings.Repeat("B", 10) + "\n" + strings.Repeat("B", 10)
	// Half way (InOutCubic(0.5) = 0.5): five columns of each.
	got := ansi.Strip(Slide(a, b, 10, 2, 0.5, Forward))
	if got != "AAAAABBBBB\nAAAAABBBBB" {
		t.Errorf("forward: %q", got)
	}
	got = ansi.Strip(Slide(a, b, 10, 2, 0.5, Back))
	if got != "BBBBBAAAAA\nBBBBBAAAAA" {
		t.Errorf("back: %q", got)
	}
}

func TestWideCharsAreNeverSplit(t *testing.T) {
	a := "日本語日本語日本語"
	b := "xxxxxxxxxxxxxxxxxx"
	for p := 0.0; p <= 1; p += 0.01 {
		for _, out := range []string{Slide(a, b, 18, 1, p, Forward), Dissolve(a, b, 18, 1, p, 3), Wipe(a, b, 18, 1, p, Back)} {
			if w := ansi.StringWidth(out); w != 18 {
				t.Fatalf("p=%v: width %d: %q", p, w, out)
			}
		}
	}
}
