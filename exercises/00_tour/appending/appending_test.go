package appending

import (
	"slices"
	"testing"
)

func TestEvens(t *testing.T) {
	tests := []struct {
		nums, want []int
	}{
		{[]int{1, 2, 3, 4, 5, 6}, []int{2, 4, 6}},
		{[]int{-2, 0, 7}, []int{-2, 0}},
		{[]int{1, 3}, nil},
		{nil, nil},
	}
	for _, tt := range tests {
		got := Evens(tt.nums)
		if !slices.Equal(got, tt.want) { // slices.Equal treats nil and empty alike
			t.Errorf("Evens(%v) = %v, want %v", tt.nums, got, tt.want)
		}
	}
}
