// Solution: points.
package points

import "math"

// A Point is a position on a plane.
type Point struct {
	X, Y float64
}

// Dist returns the distance between p and q. It only reads p, so a value
// receiver is fine.
func (p Point) Dist(q Point) float64 {
	return math.Hypot(q.X-p.X, q.Y-p.Y)
}

// Move shifts p by (dx, dy). It modifies p, so it needs a pointer receiver.
func (p *Point) Move(dx, dy float64) {
	p.X += dx
	p.Y += dy
}

// Scale multiplies both coordinates of p by k.
func (p *Point) Scale(k float64) {
	p.X *= k
	p.Y *= k
}
