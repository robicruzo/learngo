package main

import (
	"fmt"
	"strings"
)

// Parameters of the same type can share it. The result type comes last.
func add(a, b int) int {
	return a + b
}

// Functions can return several values. This is how Go returns
// "a result and something about it" without tuples or exceptions.
func divmod(a, b int) (int, int) {
	return a / b, a % b
}

// Variadic: nums is a []int inside the function.
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// Functions are values. This one takes a function and returns a new one.
func twice(f func(string) string) func(string) string {
	return func(s string) string { return f(f(s)) }
}

func main() {
	fmt.Println(add(2, 3))

	q, r := divmod(17, 5)
	fmt.Println(q, r)

	_, onlyR := divmod(9, 4) // _ discards a value you do not need
	fmt.Println(onlyR)

	fmt.Println(sum(), sum(1, 2, 3))
	xs := []int{4, 5, 6}
	fmt.Println(sum(xs...)) // spread a slice into variadic arguments

	shout := func(s string) string { return strings.ToUpper(s) + "!" }
	fmt.Println(twice(shout)("go"))

	// A closure captures variables, not copies of them.
	counter := 0
	inc := func() { counter++ }
	inc()
	inc()
	fmt.Println("counter:", counter)
}
