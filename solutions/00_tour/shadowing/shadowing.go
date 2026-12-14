// Solution: shadowing.
package shadowing

// Total returns the sum of nums.
func Total(nums []int) int {
	total := 0
	for _, n := range nums {
		total += n // assign to the outer variable; := would declare a new one
	}
	return total
}
