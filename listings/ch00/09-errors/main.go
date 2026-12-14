package main

import (
	"errors"
	"fmt"
	"strconv"
)

// A function that can fail returns an error as its last result.
// nil means "no error".
func parsePercent(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		// Add context and wrap the cause with %w.
		return 0, fmt.Errorf("parse percent %q: %w", s, err)
	}
	if n < 0 || n > 100 {
		return 0, fmt.Errorf("percent %d out of range 0..100", n)
	}
	return n, nil
}

func main() {
	for _, in := range []string{"42", "abc", "250"} {
		p, err := parsePercent(in)
		if err != nil {
			fmt.Println("error:", err)
			continue
		}
		fmt.Println("ok:", p)
	}

	// Wrapped errors can still be inspected.
	_, err := parsePercent("x")
	fmt.Println(errors.Is(err, strconv.ErrSyntax))
}
