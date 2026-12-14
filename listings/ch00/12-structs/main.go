package main

import (
	"fmt"
	"math"
)

// A struct groups fields. Capitalised names are exported (public).
type Point struct {
	X, Y float64
}

// A method is a function with a receiver. Value receiver: p is a copy.
func (p Point) Dist(q Point) float64 {
	return math.Hypot(q.X-p.X, q.Y-p.Y)
}

// Pointer receiver: the method can modify the caller's Point.
func (p *Point) Move(dx, dy float64) {
	p.X += dx
	p.Y += dy
}

// String makes Point satisfy fmt.Stringer, so fmt prints it nicely.
func (p Point) String() string {
	return fmt.Sprintf("(%g, %g)", p.X, p.Y)
}

func main() {
	a := Point{X: 1, Y: 2}
	var b Point // zero value: (0, 0)
	fmt.Println(a, b, a.Dist(b))

	a.Move(2, 2) // Go passes &a for you because Move wants a *Point
	fmt.Println(a)

	// Structs are values: assignment copies.
	c := a
	c.X = 100
	fmt.Println(a, c)

	// A pointer shares. & takes an address, * follows it.
	p := &a
	p.X = 7 // shorthand for (*p).X = 7
	fmt.Println(a)

	// Anonymous structs are handy for one-off tables of data.
	cities := []struct {
		Name string
		Pop  int
	}{{"Oslo", 709_000}, {"Lima", 10_150_000}}
	for _, c := range cities {
		fmt.Printf("%-5s %10d\n", c.Name, c.Pop)
	}
}
