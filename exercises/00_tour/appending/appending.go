// Exercise appending — Chapter 0.5
//
// In Python, list.append changes the list in place. Go's append is a
// function that RETURNS a slice. The compiler will not let you forget.
package appending

// Evens returns the even numbers from nums, in order.
func Evens(nums []int) []int {
	var out []int
	for _, n := range nums {
		if n%2 == 0 {
			append(out, n)
		}
	}
	return out
}
