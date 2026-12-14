// Solution: divmod.
package divmod

// FloorDivMod returns q, r such that a == q*b + r, where q is rounded
// toward negative infinity and r has the same sign as b (or is zero).
// b is never zero.
func FloorDivMod(a, b int) (q, r int) {
	q, r = a/b, a%b
	if r != 0 && (r < 0) != (b < 0) {
		q--
		r += b
	}
	return q, r
}
