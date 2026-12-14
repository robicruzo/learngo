// Solution: parseage.
package parseage

import (
	"errors"
	"fmt"
	"strconv"
)

// ErrNegativeAge is returned for ages below zero.
var ErrNegativeAge = errors.New("age cannot be negative")

// ParseAge converts s to an age. It returns an error that wraps the
// strconv error for non-numbers, and ErrNegativeAge for negative numbers.
func ParseAge(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parse age %q: %w", s, err)
	}
	if n < 0 {
		return 0, ErrNegativeAge
	}
	return n, nil
}
