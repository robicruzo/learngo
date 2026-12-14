// Exercise mean — Chapter 1
//
// Mean already returns an error, but never uses it, so the mean of no
// numbers is NaN with a nil error. Return ErrEmpty instead, the way the
// stats package in Chapter 1 does.
package mean

import "errors"

// ErrEmpty is returned when there is no data to summarise.
var ErrEmpty = errors.New("mean: no data")

// Mean returns the arithmetic mean of xs, or ErrEmpty if xs is empty.
func Mean(xs []float64) (float64, error) {
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs)), nil
}
