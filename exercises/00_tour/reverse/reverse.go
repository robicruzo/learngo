// Exercise reverse — Chapter 0.2 (strings)
//
// Reverse works for plain ASCII but mangles "héllo" and emoji. Go strings
// are UTF-8 bytes; find the type that holds whole characters.
package reverse

// Reverse returns s with its characters (Unicode code points) reversed.
func Reverse(s string) string {
	b := []byte(s)
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
	return string(b)
}
