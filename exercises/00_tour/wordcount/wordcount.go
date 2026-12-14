// Exercise wordcount — Chapter 0.5
//
// This compiles, but the tests panic. Read the panic message, then fix
// the map so that counting works. Counting should ignore case.
package wordcount

import "strings"

// Count returns how many times each word appears in text. Words are
// separated by whitespace and compared case-insensitively.
func Count(text string) map[string]int {
	var counts map[string]int
	for _, w := range strings.Fields(text) {
		counts[w]++
	}
	return counts
}
