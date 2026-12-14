// Exercise divmod — Chapter 0.4
//
// Python instinct alert. In Python, divmod(-7, 2) == (-4, 1) because //
// rounds toward negative infinity. Go's / rounds toward zero, so -7/2 is
// -3 and -7%2 is -1. Write FloorDivMod so it behaves like Python's divmod.
//
// This matters in real code: wrapping an index around a circular buffer
// with i % n goes wrong for negative i in Go.
package divmod

// FloorDivMod returns q, r such that a == q*b + r, where q is rounded
// toward negative infinity and r has the same sign as b (or is zero).
// b is never zero.
func FloorDivMod(a, b int) (q, r int) {
	return a / b, a % b
}
