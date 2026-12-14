// Solution: grades.
package grades

// Grade converts a 0–100 score to a letter: 90+ A, 80+ B, 70+ C, 60+ D,
// anything lower F.
func Grade(score int) string {
	switch { // the first true case wins, so test the highest bar first
	case score >= 90:
		return "A"
	case score >= 80:
		return "B"
	case score >= 70:
		return "C"
	case score >= 60:
		return "D"
	default:
		return "F"
	}
}
