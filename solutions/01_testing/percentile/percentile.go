// Solution: percentile.
package percentile

import (
	"errors"
	"math"
	"slices"
)

// ErrEmpty is returned when there is no data.
var ErrEmpty = errors.New("percentile: no data")

// Percentile returns the p-th percentile of xs (0 <= p <= 100) using the
// nearest-rank method: the smallest value that at least p% of the data
// is less than or equal to. xs is not modified.
func Percentile(xs []float64, p float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	s := slices.Sorted(slices.Values(xs)) // a sorted copy
	rank := int(math.Ceil(p / 100 * float64(len(s))))
	return s[max(rank, 1)-1], nil
}
