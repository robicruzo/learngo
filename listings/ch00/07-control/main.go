package main

import "fmt"

func main() {
	// for is Go's only loop. Classic three-part form:
	for i := 0; i < 3; i++ {
		fmt.Print(i, " ")
	}
	fmt.Println()

	// range over an integer: i = 0, 1, 2 (like Python's range(3)).
	for i := range 3 {
		fmt.Print(i*i, " ")
	}
	fmt.Println()

	// A condition alone makes a while loop.
	n := 27
	steps := 0
	for n != 1 {
		if n%2 == 0 {
			n /= 2
		} else {
			n = 3*n + 1
		}
		steps++
	}
	fmt.Println("collatz steps:", steps)

	// if can run a short statement first; x lives only inside the if/else.
	if x := steps % 7; x == 0 {
		fmt.Println("divisible by 7")
	} else {
		fmt.Println("remainder", x)
	}

	// switch: no fallthrough, no break needed, cases can be lists.
	for _, day := range []string{"sat", "tue"} {
		switch day {
		case "sat", "sun":
			fmt.Println(day, "weekend")
		default:
			fmt.Println(day, "weekday")
		}
	}

	// A switch with no tag is a tidy if/else-if chain.
	temp := 31
	switch {
	case temp > 30:
		fmt.Println("hot")
	case temp > 15:
		fmt.Println("mild")
	default:
		fmt.Println("cold")
	}
}
