package main

import (
	"fmt"
	"math"
)

// An interface lists behaviour. Any type with these methods satisfies it
// automatically: there is no "implements" keyword.
type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }
type Circle struct{ R float64 }

func (r Rect) Area() float64   { return r.W * r.H }
func (c Circle) Area() float64 { return math.Pi * c.R * c.R }

// totalArea works with anything that has an Area method.
func totalArea(shapes ...Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}

func main() {
	shapes := []Shape{Rect{3, 4}, Circle{1}, Rect{1, 1}}
	fmt.Printf("%.2f\n", totalArea(shapes...))

	// A type switch asks which concrete type is inside an interface value.
	for _, s := range shapes {
		switch v := s.(type) {
		case Rect:
			fmt.Println("rect", v.W, "x", v.H)
		case Circle:
			fmt.Println("circle r =", v.R)
		}
	}
}
