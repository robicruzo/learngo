// Exercise topwords — Chapter 2 (checkpoint)
//
// A review problem with no starter code: everything from Chapters 0–2 in
// one function. Write it from scratch. Try it WITHOUT the hint first; that
// is what makes it a checkpoint.
package topwords

import "errors"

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
	return nil, errors.New("not implemented yet")
}
