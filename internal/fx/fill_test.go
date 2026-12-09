package fx

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// TestFill: every cell of the result sets its own colours (two terminals
// with opposite defaults see the same screen), and every cell shows what
// the original showed on a terminal whose defaults are the fill colours:
// same grapheme, same foreground, same background.
func TestFill(t *testing.T) {
	fg, bg := RGB{205, 214, 244}, RGB{30, 30, 46}
	cases := map[string]string{
		"plain":       "hello\nworld",
		"short lines": "a\n\nbc",
		"few lines":   "only one",
		"empty":       "",
		"fg only":     "\x1b[38;2;255;0;0mred\x1b[m and plain",
		"bg only":     "\x1b[48;2;0;80;0m green bg \x1b[m",
		"both":        "\x1b[38;2;1;2;3;48;2;4;5;6mx\x1b[0m y",
		"ansi16":      "\x1b[31mr\x1b[42mg\x1b[39mh\x1b[49mi\x1b[0m",
		"bright":      "\x1b[91;102mB\x1b[m",
		"256":         "\x1b[38;5;196mA\x1b[48;5;22mB\x1b[m",
		"reset mid":   "\x1b[1;38;2;9;9;9mbold\x1b[0;4munder\x1b[m",
		"reverse":     "\x1b[7mrev\x1b[27m \x1b[7;38;2;200;0;0mR\x1b[m",
		"open style":  "\x1b[38;2;0;255;0mnever closed\nnext",
		"wide":        "日本語 ok\n\x1b[38;2;9;99;9m漢字\x1b[m",
		"combining":   "été",
		"blocks":      "\x1b[38;2;1;1;1m▀▄█░▒▓·━\x1b[m",
		"block runs":  "a▀▀b·́▄x́█",
		"star marks":  "\x1b[38;2;1;1;1;48;2;9;9;9m✦★\x1b[m✶ ",
		"link":        "\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\ x",
		"too long":    strings.Repeat("x", 30) + "\n" + strings.Repeat("日", 20),
		"underline":   "\x1b[4m   \x1b[m   ",
		"cr":          "line\r\nnext\r",
		"stage like":  "\x1b[38;2;10;20;30;48;2;40;50;60m▀\x1b[m\x1b[38;2;1;2;3m \x1b[m",
	}
	const w, h = 12, 3
	for name, s := range cases {
		got := Fill(s, w, h, fg, bg)
		if lines := strings.Split(got, "\n"); len(lines) != h {
			t.Fatalf("%s: %d lines", name, len(lines))
		} else {
			for i, l := range lines {
				if n := ansi.StringWidth(l); n != w {
					t.Errorf("%s: line %d is %d columns: %q", name, i, n, l)
				}
			}
		}
		want := Inspect(s, w, h, fg, bg)
		a := Inspect(got, w, h, RGB{0, 0, 0}, RGB{255, 255, 255})
		b := Inspect(got, w, h, RGB{255, 255, 255}, RGB{0, 0, 0})
		for i := range want {
			if a[i].Text != want[i].Text || a[i].Fg != want[i].Fg || a[i].Bg != want[i].Bg {
				t.Errorf("%s: cell %d,%d %+v, want %+v (%q)", name, i%w, i/w, a[i], want[i], got)
			}
			if a[i] != b[i] {
				t.Errorf("%s: cell %d,%d follows the terminal's colours: %+v vs %+v", name, i%w, i/w, a[i], b[i])
			}
		}
		if again := Fill(got, w, h, fg, bg); again != got {
			t.Errorf("%s: not idempotent:\n%q\n%q", name, got, again)
		}
	}
}

// TestFillColonColours: a colour in the colon form (38:2::r:g:b) is the
// cell's own, so Fill adds none (Inspect does not read that form, so it is
// checked here on the bytes).
func TestFillColonColours(t *testing.T) {
	fill := RGB{1, 2, 3}
	want := "\x1b[38:2::10:20:30;48:5:17mC\x1b[m"
	if got := Fill(want, 1, 1, fill, fill); got != want {
		t.Fatalf("%q, want %q", got, want)
	}
}

// TestFillKeepsContentBytes: every grapheme and every sequence of the
// input is in the output, in order (Fill only adds).
func TestFillKeepsContentBytes(t *testing.T) {
	s := "\x1b[38;2;255;0;0mred\x1b[m mid \x1b[1;48;2;0;0;9m█\x1b[m\n  \x1b[7mx\x1b[m"
	got := Fill(s, 10, 2, RGB{200, 200, 200}, RGB{10, 10, 10})
	rest := got
	for _, piece := range []string{"\x1b[38;2;255;0;0m", "red", "\x1b[m", " mid ", "\x1b[1;48;2;0;0;9m", "█", "\x1b[m", "\n", "  ", "\x1b[7m", "x", "\x1b[m"} {
		i := strings.Index(rest, piece)
		if i < 0 {
			t.Fatalf("%q missing (or out of order) in %q", piece, got)
		}
		rest = rest[i+len(piece):]
	}
}

// BenchmarkFill is the pass on a busy 200×60 scene-like frame: a colour
// change in almost every cell, as Stage writes it.
func BenchmarkFill(b *testing.B) {
	var sb strings.Builder
	for y := range 60 {
		if y > 0 {
			sb.WriteByte('\n')
		}
		for x := range 200 {
			if (x/7+y)%3 == 0 {
				sb.WriteString("\x1b[38;2;200;200;200mA\x1b[m")
				continue
			}
			sb.WriteString("\x1b[38;2;")
			sb.WriteString(strings.Repeat("1", 1+x%3))
			sb.WriteString(";20;30;48;2;40;50;60m▀\x1b[m")
		}
	}
	s := sb.String()
	b.SetBytes(int64(len(s)))
	b.ReportAllocs()
	for b.Loop() {
		_ = Fill(s, 200, 60, RGB{205, 214, 244}, RGB{30, 30, 46})
	}
}
