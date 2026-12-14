package main

import "fmt"

// Constants are computed at compile time. Untyped constants like Pi
// take on whatever numeric type the context needs.
const Pi = 3.14159

func main() {
	// := declares and initialises; the type is inferred.
	name := "Ada"
	age := 36
	height := 1.68

	// var declares without initialising. Every type has a zero value:
	// 0, 0.0, "", false, nil. There is no "undefined" or None.
	var count int
	var label string
	var ok bool

	fmt.Println(name, age, height)
	fmt.Printf("%q %d %t\n", label, count, ok)

	// %v prints any value, %T prints its type.
	fmt.Printf("%v is a %T, %v is a %T\n", age, age, height, height)

	// Variables can be reassigned with =, but never change type.
	age = age + 1
	area := Pi * 2 * 2 // the untyped constant becomes a float64 here
	fmt.Printf("age %d, area %.2f\n", age, area)
}
