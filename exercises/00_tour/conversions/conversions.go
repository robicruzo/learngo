// Exercise conversions — Chapter 0.2
//
// Average should return the mean of some whole numbers as a float64.
// Go never mixes numeric types silently, so this does not compile yet.
// When it does compile, make sure the tests pass too: there are two traps.
package conversions

// Average returns the mean of nums, or 0 for an empty slice.
func Average(nums []int) float64 {
	sum := 0
	for _, n := range nums {
		sum += n
	}
	return sum / len(nums)
}
