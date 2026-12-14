// Exercise tables — Chapter 1 (checkpoint)
//
// Clamp is correct. This time YOUR TEST is graded: check_test.go runs the
// rows of clampCases (in clamp_test.go) against several buggy versions of
// Clamp, called mutants, and fails until every mutant gets caught by at
// least one row. Edit clamp_test.go only.
package tables

// Clamp limits x to the range [lo, hi]. It assumes lo <= hi.
func Clamp(x, lo, hi int) int {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
