// Solution: collatz.
package collatz

// Steps returns how many Collatz steps it takes for n to reach 1.
// n is always at least 1.
func Steps(n int) int {
	steps := 0
	for n != 1 { // Go's "while"
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
		steps++
	}
	return steps
}
