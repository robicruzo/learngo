package main

import (
	"fmt"
	"slices"
)

func main() {
	// A slice is a growable view of an array: Go's list.
	nums := []int{5, 2, 8}
	nums = append(nums, 1, 9) // append returns the new slice: keep it!
	fmt.Println(nums, len(nums))

	// Slicing is half-open, like Python: [low:high). No negative indices.
	fmt.Println(nums[1:3], nums[:2], nums[3:])
	fmt.Println(nums[len(nums)-1]) // the last element, Go style

	// The slices package has the everyday algorithms.
	sorted := slices.Sorted(slices.Values(nums)) // sorted copy
	fmt.Println(sorted, slices.Contains(nums, 8), slices.Index(nums, 8))
	fmt.Println(slices.Max(nums), slices.Min(nums))

	// range gives index and value. Use _ for the one you do not need.
	for i, n := range nums {
		if n > 4 {
			fmt.Printf("nums[%d]=%d ", i, n)
		}
	}
	fmt.Println()

	// A slice of slices: a grid.
	grid := [][]rune{[]rune("#.#"), []rune("..#")}
	grid[1][0] = '@'
	for _, row := range grid {
		fmt.Println(string(row))
	}

	// The zero value of a slice is nil, and nil slices are fine to append to.
	var evens []int
	for _, n := range nums {
		if n%2 == 0 {
			evens = append(evens, n)
		}
	}
	fmt.Println(evens, evens == nil)
}
