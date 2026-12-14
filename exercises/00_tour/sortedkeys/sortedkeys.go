// Exercise sortedkeys — Chapter 0.5
//
// Python dicts remember insertion order. Go maps do not, and Go
// deliberately randomises iteration order so no one relies on it.
// SortedKeys must return the keys in a stable, sorted order.
package sortedkeys

// SortedKeys returns the keys of m in ascending order.
func SortedKeys(m map[string]int) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
