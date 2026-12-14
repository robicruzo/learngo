package sortedkeys

import (
	"slices"
	"testing"
)

func TestSortedKeys(t *testing.T) {
	m := map[string]int{}
	for _, k := range []string{"pear", "fig", "apple", "kiwi", "date", "lime", "plum", "yuzu", "cherry", "banana", "mango", "grape"} {
		m[k] = len(k)
	}
	want := []string{"apple", "banana", "cherry", "date", "fig", "grape", "kiwi", "lime", "mango", "pear", "plum", "yuzu"}
	// Run several times: random iteration order rarely comes out sorted twice.
	for range 5 {
		if got := SortedKeys(m); !slices.Equal(got, want) {
			t.Fatalf("SortedKeys = %v\n                  want %v", got, want)
		}
	}
}
