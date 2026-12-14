// Exercise points — Chapter 0.6
//
// Move and Scale are supposed to change the point they are called on,
// but the changes disappear. Fix the methods (not the tests).
package points

import "math"

// A Point is a position on a plane.
type Point struct {
	X, Y float64
}

// Dist returns the distance between p and q.
func (p Point) Dist(q Point) float64 {
	return math.Hypot(q.X-p.X, q.Y-p.Y)
}

// Move shifts p by (dx, dy).
func (p Point) Move(dx, dy float64) {
	p.X += dx
	p.Y += dy
}

// Scale multiplies both coordinates of p by k.
func (p Point) Scale(k float64) {
	p.X *= k
	p.Y *= k
}
