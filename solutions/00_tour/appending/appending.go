// Solution: appending.
package appending

// Evens returns the even numbers from nums, in order.
func Evens(nums []int) []int {
	var out []int // a nil slice is ready to append to
	for _, n := range nums {
		if n%2 == 0 {
			out = append(out, n)
		}
	}
	return out
}
