package shadowing

import "testing"

func TestTotal(t *testing.T) {
	tests := []struct {
		nums []int
		want int
	}{
		{nil, 0},
		{[]int{5}, 5},
		{[]int{1, 2, 3, 4}, 10},
		{[]int{-3, 3, 10}, 10},
	}
	for _, tt := range tests {
		if got := Total(tt.nums); got != tt.want {
			t.Errorf("Total(%v) = %d, want %d", tt.nums, got, tt.want)
		}
	}
}
