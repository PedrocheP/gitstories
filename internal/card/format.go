package card

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"
)

// esc XML-escapes text so Report strings and labels are safe in XML elements and attributes.
func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// cleanText replaces control characters with spaces and trims surrounding whitespace.
func cleanText(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsControl(r) {
			b.WriteByte(' ')
		} else {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

// truncateRunes truncates s to at most maxRunes runes, appending '…' if shortened.
func truncateRunes(s string, maxRunes int) string {
	s = cleanText(s)
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= maxRunes {
		return s
	}
	if maxRunes == 1 {
		return "…"
	}
	return string(runes[:maxRunes-1]) + "…"
}

// safeFloat returns 0 if v is NaN or Inf.
func safeFloat(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

// clampFloat clamps v (or 0 if NaN/Inf) into [lo, hi].
func clampFloat(v, lo, hi float64) float64 {
	v = safeFloat(v)
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// formatInt formats an integer with comma thousands separators (e.g. 1234 -> "1,234").
func formatInt(n int) string {
	neg := n < 0
	if neg {
		if n == math.MinInt {
			return "-9,223,372,036,854,775,808"
		}
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		if neg {
			return "-" + s
		}
		return s
	}
	var out []byte
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
		if len(s) > rem {
			out = append(out, ',')
		}
	}
	for i := rem; i < len(s); i += 3 {
		out = append(out, s[i:i+3]...)
		if i+3 < len(s) {
			out = append(out, ',')
		}
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}

// formatCompact formats non-negative counts compactly for tight KPI spaces (e.g. 48210 -> "48.2k").
// Rounding is done on integers (half up) so boundaries are exact: 9_950 -> "10k"
// and 999_950 -> "1M", never "9.9k" / "1000k".
func formatCompact(n int) string {
	if n < 0 {
		n = 0
	}
	if n < 1_000 {
		return fmt.Sprintf("%d", n)
	}
	if k := roundTenths(n, 1_000); k < 10_000 { // below 1000.0k
		return tenthsString(k) + "k"
	}
	return tenthsString(roundTenths(n, 1_000_000)) + "M"
}

// roundTenths returns n/unit rounded half up to one decimal, as tenths (12 = 1.2).
func roundTenths(n, unit int) int {
	return (n*10 + unit/2) / unit
}

func tenthsString(t int) string {
	return trimDotZero(fmt.Sprintf("%d.%d", t/10, t%10))
}

func trimDotZero(s string) string {
	return strings.TrimSuffix(s, ".0")
}

// formatPct formats a percentage cleanly (e.g. 54.0 -> "54%", 54.2 -> "54.2%").
func formatPct(p float64) string {
	p = clampFloat(p, 0, 100)
	rounded := math.Round(p*10) / 10
	if rounded == 0 {
		return "0%"
	}
	s := fmt.Sprintf("%.1f", rounded)
	s = strings.TrimSuffix(s, ".0")
	return s + "%"
}

// formatDeltaPct formats a signed year-over-year percentage change.
func formatDeltaPct(p float64) string {
	p = safeFloat(p)
	rounded := math.Round(p*10) / 10
	if rounded == 0 {
		return "0%"
	}
	sign := "+"
	if rounded < 0 {
		sign = "-"
		rounded = -rounded
	}
	s := fmt.Sprintf("%.1f", rounded)
	s = strings.TrimSuffix(s, ".0")
	return sign + s + "%"
}

// formatDateShort formats "YYYY-MM-DD" as "Mar 4" using the supplied month names.
func formatDateShort(iso string, months [12]string) string {
	t, err := time.Parse(time.DateOnly, strings.TrimSpace(iso))
	if err != nil {
		return ""
	}
	m := int(t.Month())
	if m < 1 || m > 12 {
		return ""
	}
	return fmt.Sprintf("%s %d", months[m-1], t.Day())
}

func daysInYear(year int) int {
	if year < 1 {
		return 365
	}
	return time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC).YearDay()
}

func jan1WeekdayMondayFirst(year int) int {
	if year < 1 {
		return 0
	}
	w := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC).Weekday()
	return (int(w) + 6) % 7
}
