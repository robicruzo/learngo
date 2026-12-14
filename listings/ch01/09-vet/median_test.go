package stats

import (
	"slices"
	"testing"
)

func TestMedian(t *testing.T) {
	tests := []struct {
		xs   []float64
		want float64
	}{
		{[]float64{3, 1, 2}, 2},
		{[]float64{4, 1, 3, 2}, 2.5},
		{[]float64{5}, 5},
	}
	for _, tt := range tests {
		got, err := Median(tt.xs)
		if err != nil || got != tt.want {
			t.Errorf("Median(%v) = %v, %v; want %v, nil", tt.xs, got, err, tt.want)
		}
	}
}

func TestMedianLeavesInputAlone(t *testing.T) {
	xs := []float64{3, 1, 2}
	before := slices.Clone(xs)
	Median(xs)
	if !slices.Equal(xs, before) {
		t.Errorf("Median modified its input: before %v, after %v", before, xs)
	}
}
