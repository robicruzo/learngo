// Solution: examples (the fix is in example_test.go).
//
// The code in this file is correct. The example in example_test.go is
// not: its "// Output:" comment does not match what the example prints.
// Example functions are documentation AND tests. Fix the comment.
package examples

import "strings"

// Shout returns s in upper case with an exclamation mark.
func Shout(s string) string {
	return strings.ToUpper(s) + "!"
}

// Initials returns the first letter of each word, upper-cased.
func Initials(name string) string {
	var b strings.Builder
	for _, w := range strings.Fields(name) {
		b.WriteString(strings.ToUpper(w[:1]))
	}
	return b.String()
}
