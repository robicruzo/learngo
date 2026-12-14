// Exercise grades — Chapter 0.3
//
// Grade compiles, but almost every student gets a D. Figure out how a
// tagless switch chooses its case, then fix the bug.
package grades

// Grade converts a 0–100 score to a letter: 90+ A, 80+ B, 70+ C, 60+ D,
// anything lower F.
func Grade(score int) string {
	switch {
	case score >= 60:
		return "D"
	case score >= 70:
		return "C"
	case score >= 80:
		return "B"
	case score >= 90:
		return "A"
	default:
		return "F"
	}
}
