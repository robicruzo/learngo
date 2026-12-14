package mean

import (
	"errors"
	"testing"
)

func TestMean(t *testing.T) {
	tests := []struct {
		name string
		xs   []float64
		want float64
	}{
		{"several", []float64{1, 2, 3, 4}, 2.5},
		{"one", []float64{-7}, -7},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Mean(tt.xs)
			if err != nil {
				t.Fatalf("Mean(%v) error: %v", tt.xs, err)
			}
			if got != tt.want {
				t.Errorf("Mean(%v) = %v, want %v", tt.xs, got, tt.want)
			}
		})
	}
}

func TestMeanEmpty(t *testing.T) {
	for _, xs := range [][]float64{nil, {}} {
		got, err := Mean(xs)
		if !errors.Is(err, ErrEmpty) {
			t.Errorf("Mean(%#v) = %v, %v; want error ErrEmpty", xs, got, err)
		}
	}
}
