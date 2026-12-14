// Package stats computes simple summary statistics.
package stats

import (
	"errors"
	"slices"
)

// ErrEmpty is returned when a statistic is requested for no data.
var ErrEmpty = errors.New("stats: no data")

// Mean returns the arithmetic mean of xs, or ErrEmpty if xs is empty.
func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs)), nil
}

// Median returns the middle value of xs, or the mean of the two middle
// values when len(xs) is even.
func Median(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	slices.Sort(xs)
	mid := len(xs) / 2
	if len(xs)%2 == 1 {
		return xs[mid], nil
	}
	return (xs[mid-1] + xs[mid]) / 2, nil
}
