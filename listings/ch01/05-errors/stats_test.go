package stats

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
		{"four values", []float64{1, 2, 3, 4}, 2.5},
		{"single value", []float64{7}, 7},
		{"negatives", []float64{-2, 2, -4}, -4.0 / 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Mean(tt.xs)
			if err != nil {
				t.Fatalf("Mean(%v) returned error: %v", tt.xs, err)
			}
			if got != tt.want {
				t.Errorf("Mean(%v) = %v, want %v", tt.xs, got, tt.want)
			}
		})
	}
}

func TestMeanEmpty(t *testing.T) {
	_, err := Mean(nil)
	if !errors.Is(err, ErrEmpty) {
		t.Errorf("Mean(nil) error = %v, want ErrEmpty", err)
	}
}
