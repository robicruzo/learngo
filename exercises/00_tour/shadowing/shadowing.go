// Exercise shadowing — Chapter 0.2
//
// Total should add up the numbers, but it does not compile. The compiler
// is pointing at a real bug, not being fussy: read what it says about
// the variable inside the loop.
package shadowing

// Total returns the sum of nums.
func Total(nums []int) int {
	total := 0
	for _, n := range nums {
		total := total + n
	}
	return total
}
