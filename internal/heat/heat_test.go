package heat

import (
	"fmt"
	"testing"
)

func TestRanges(t *testing.T) {
	cases := []struct {
		days []int
		want string
	}{
		{nil, "[]"},
		{[]int{0, 0}, "[]"},
		{[]int{1, 1, 1}, "[{1 1}]"},
		{[]int{0, 1, 2, 3, 4, 5, 6, 7, 8}, "[{1 2} {3 4} {5 6} {7 8}]"},
		{[]int{1, 1, 1, 1, 1, 1, 9}, "[{1 1} {2 9}]"},
		{[]int{5}, "[{1 5}]"},
	}
	for _, c := range cases {
		if got := fmt.Sprint(Ranges(c.days)); got != c.want {
			t.Errorf("Ranges(%v) = %s, want %s", c.days, got, c.want)
		}
	}
}

func TestLevel(t *testing.T) {
	rg := []Range{{1, 1}, {2, 9}}
	for n, want := range map[int]int{-1: 0, 0: 0, 1: 3, 2: 4, 9: 4, 50: 4} {
		if got := Level(n, rg); got != want {
			t.Errorf("Level(%d) = %d, want %d", n, got, want)
		}
	}
	if Level(3, nil) != 4 {
		t.Error("a day with commits but no ranges must still show")
	}
}
