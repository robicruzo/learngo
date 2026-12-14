// Solution: mean.
package mean

import "errors"

// ErrEmpty is returned when there is no data to summarise.
var ErrEmpty = errors.New("mean: no data")

// Mean returns the arithmetic mean of xs, or ErrEmpty if xs is empty.
func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 { // len of a nil slice is 0, so this covers both
		return 0, ErrEmpty
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs)), nil
}
