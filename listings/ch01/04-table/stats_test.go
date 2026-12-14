package stats

import "testing"

func TestMean(t *testing.T) {
	tests := []struct {
		name string
		xs   []float64
		want float64
	}{
		{"four values", []float64{1, 2, 3, 4}, 2.5},
		{"single value", []float64{7}, 7},
		{"negatives", []float64{-2, 2, -4}, -4.0 / 3},
		{"empty", nil, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Mean(tt.xs)
			if got != tt.want {
				t.Errorf("Mean(%v) = %v, want %v", tt.xs, got, tt.want)
			}
		})
	}
}
