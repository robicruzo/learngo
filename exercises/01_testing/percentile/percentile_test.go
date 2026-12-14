package percentile

import (
	"slices"
	"testing"
)

func TestPercentile(t *testing.T) {
	data := []float64{15, 20, 35, 40, 50}
	tests := []struct{ p, want float64 }{
		{0, 15}, {5, 15}, {30, 20}, {40, 20}, {50, 35}, {100, 50},
	}
	for _, tt := range tests {
		got, err := Percentile(slices.Clone(data), tt.p)
		if err != nil || got != tt.want {
			t.Errorf("Percentile(%v, %v) = %v, %v; want %v", data, tt.p, got, err, tt.want)
		}
	}
}

func TestPercentileLeavesInputAlone(t *testing.T) {
	xs := []float64{40, 15, 50, 20, 35}
	before := slices.Clone(xs)
	if _, err := Percentile(xs, 50); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(xs, before) {
		t.Errorf("Percentile reordered the caller's slice: before %v, after %v", before, xs)
	}
}

func TestPercentileEmpty(t *testing.T) {
	if _, err := Percentile(nil, 50); err != ErrEmpty {
		t.Errorf("Percentile(nil) error = %v, want ErrEmpty", err)
	}
}
