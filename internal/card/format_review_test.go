package card

import "testing"

func TestFormatCompactBoundaries(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{-5, "0"},
		{0, "0"},
		{999, "999"},
		{1_000, "1k"},
		{1_049, "1k"},
		{1_050, "1.1k"},
		{1_500, "1.5k"},
		{9_949, "9.9k"},
		{9_950, "10k"},
		{9_999, "10k"},
		{10_000, "10k"},
		{48_210, "48.2k"},
		{99_949, "99.9k"},
		{99_950, "100k"},
		{999_949, "999.9k"},
		{999_950, "1M"},
		{999_999, "1M"},
		{1_000_000, "1M"},
		{1_049_999, "1M"},
		{1_050_000, "1.1M"},
		{999_949_999, "999.9M"}, // there is no B step: such counts cannot occur in one year
	}
	for _, tt := range tests {
		if got := formatCompact(tt.n); got != tt.want {
			t.Errorf("formatCompact(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}
