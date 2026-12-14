// Solution: sortedkeys.
package sortedkeys

import (
	"maps"
	"slices"
)

// SortedKeys returns the keys of m in ascending order.
func SortedKeys(m map[string]int) []string {
	// maps.Keys returns an iterator; slices.Sorted collects and sorts it.
	return slices.Sorted(maps.Keys(m))
}
