// Package heat turns commits per day into the 0–4 shades of a contribution
// calendar, with the real commit ranges behind each shade so a legend can say
// "1–2, 3, 4–6, 7–11 commits a day" instead of "less … more". The TUI and the
// SVG card share it, so both always agree.
package heat

import "sort"

// Range is an inclusive span of commits per day.
type Range struct{ Lo, Hi int }

// Ranges splits the commit counts of active days into at most four ranges by
// quartile, e.g. [1,2] [3,3] [4,6] [7,11]. Ranges never overlap, so with few
// distinct counts there are fewer ranges. Nil when no day has commits.
func Ranges(days []int) []Range {
	var nz []int
	for _, n := range days {
		if n > 0 {
			nz = append(nz, n)
		}
	}
	if len(nz) == 0 {
		return nil
	}
	sort.Ints(nz)
	var out []Range
	lo := 1
	for k := 1; k <= 4; k++ {
		hi := nz[(k*len(nz)+3)/4-1] // upper bound of quartile k
		if hi >= lo {
			out = append(out, Range{lo, hi})
			lo = hi + 1
		}
	}
	return out
}

// Level is the shade 0–4 of a day with n commits: 0 = none, and the busiest
// range is always 4, so the darkest shade always means "your busiest days".
func Level(n int, ranges []Range) int {
	if n <= 0 {
		return 0
	}
	for i, rg := range ranges {
		if n <= rg.Hi {
			return RangeLevel(i, ranges)
		}
	}
	return 4
}

// RangeLevel is the shade of ranges[i].
func RangeLevel(i int, ranges []Range) int { return 4 - (len(ranges) - 1 - i) }
