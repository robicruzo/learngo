package conversions

import "testing"

func TestAverage(t *testing.T) {
	tests := []struct {
		nums []int
		want float64
	}{
		{[]int{2, 4}, 3},
		{[]int{1, 2}, 1.5}, // integer division would give 1
		{[]int{1, 2, 3, 4}, 2.5},
		{[]int{-1, -2}, -1.5},
		{nil, 0}, // no numbers: no division by zero, please
	}
	for _, tt := range tests {
		if got := Average(tt.nums); got != tt.want {
			t.Errorf("Average(%v) = %v, want %v", tt.nums, got, tt.want)
		}
	}
}
