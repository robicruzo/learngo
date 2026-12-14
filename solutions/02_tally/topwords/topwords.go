// Solution: topwords.
package topwords

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
)

// TopWords returns the n most frequent words in text.
//
//   - A word is a run of letters (any alphabet) and apostrophes, so
//     "don't" is one word and "e-mail" is two.
//   - Words are compared case-insensitively and returned in lower case.
//   - More frequent words come first; equally frequent words are in
//     alphabetical order.
//   - If text has fewer than n distinct words, return all of them.
//   - n <= 0 is an error.
func TopWords(text string, n int) ([]string, error) {
	if n <= 0 {
		return nil, fmt.Errorf("n must be positive, got %d", n)
	}

	notWord := func(r rune) bool { return !unicode.IsLetter(r) && r != '\'' }
	counts := make(map[string]int)
	for _, w := range strings.FieldsFunc(text, notWord) {
		counts[strings.ToLower(w)]++
	}

	words := slices.Collect(maps.Keys(counts))
	slices.SortFunc(words, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(counts[b], counts[a]), // more frequent first
			strings.Compare(a, b),             // then alphabetical
		)
	})
	return words[:min(n, len(words))], nil
}
