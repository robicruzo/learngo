package main

import "fmt"

func main() {
	total := 10
	count := 4
	price := 2.5

	// int / int is integer division, exactly like Python's //.
	fmt.Println(total / count) // 2

	// Convert explicitly to get a float result. T(x) converts x to type T.
	average := float64(total) / float64(count)
	cost := float64(count) * price
	fmt.Println(average, cost)

	// Converting the other way truncates toward zero.
	f := 2.99
	fmt.Println(int(f), int(-f))
}
