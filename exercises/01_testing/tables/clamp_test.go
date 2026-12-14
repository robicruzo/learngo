package tables

import "testing"

// clampCases is the table you are building. Add rows until check_test.go
// is satisfied. Every row must also be right for the real Clamp.
var clampCases = []struct {
	name      string
	x, lo, hi int
	want      int
}{
	{"inside the range", 5, 0, 10, 5},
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
