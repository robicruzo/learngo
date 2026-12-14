// Exercise parseage — Chapter 0.4
//
// ParseAge ignores the error from strconv.Atoi, so "abc" quietly becomes
// age 0. In Go, errors are values you return and check, not exceptions
// that fly past you. Handle both kinds of bad input.
package parseage

import (
	"errors"
	"strconv"
)

// ErrNegativeAge is returned for ages below zero.
var ErrNegativeAge = errors.New("age cannot be negative")

// ParseAge converts s to an age. It returns an error that wraps the
// strconv error for non-numbers, and ErrNegativeAge for negative numbers.
func ParseAge(s string) (int, error) {
	n, _ := strconv.Atoi(s)
	return n, nil
}
