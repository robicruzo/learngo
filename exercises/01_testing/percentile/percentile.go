// Exercise percentile — Chapter 1
//
// Percentile gives the right answers, but one test says it damages the
// caller's data. Find out why (it is the same bug Chapter 1 hit with
// Median) and fix it without changing the results.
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
// is less than or equal to.
func Percentile(xs []float64, p float64) (float64, error) {
	if len(xs) == 0 {
		return 0, ErrEmpty
	}
	slices.Sort(xs)
	rank := int(math.Ceil(p / 100 * float64(len(xs))))
	return xs[max(rank, 1)-1], nil
}
