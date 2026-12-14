// Solution: wordcount.
package wordcount

import "strings"

// Count returns how many times each word appears in text. Words are
// separated by whitespace and compared case-insensitively.
func Count(text string) map[string]int {
	counts := make(map[string]int)
	for _, w := range strings.Fields(text) {
		counts[strings.ToLower(w)]++
	}
	return counts
}
