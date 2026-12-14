package tables

import "testing"

// One row per boundary and per "interesting" kind of input.
var clampCases = []struct {
	name      string
	x, lo, hi int
	want      int
}{
	{"inside the range", 5, 0, 10, 5},
	{"below lo", -5, 0, 10, 0},
	{"above hi", 15, 0, 10, 10},
	{"exactly lo", 0, 0, 10, 0},
	{"exactly hi", 10, 0, 10, 10},
	{"empty-width range", 7, 3, 3, 3},
	{"negative inside", -5, -10, 10, -5},
}

func TestClamp(t *testing.T) {
	for _, tc := range clampCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Clamp(tc.x, tc.lo, tc.hi); got != tc.want {
				t.Errorf("Clamp(%d, %d, %d) = %d, want %d", tc.x, tc.lo, tc.hi, got, tc.want)
			}
		})
	}
}
