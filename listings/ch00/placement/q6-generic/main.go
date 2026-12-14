package main

import "fmt"

func Sum[T int | float64](xs ...T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	fmt.Println(Sum(1, 2, 3), Sum(1.5, 2))
}
