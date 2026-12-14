package main

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

func main() {
	// map[K]V is Go's dict. Keys must be comparable (==).
	ages := map[string]int{"ada": 36, "alan": 41}
	ages["grace"] = 85
	delete(ages, "alan")

	// A missing key gives the zero value, never a KeyError.
	fmt.Println(ages["ada"], ages["nobody"])

	// "comma ok" tells you whether the key was really there.
	if age, ok := ages["grace"]; ok {
		fmt.Println("grace is", age)
	}

	// Counting is idiomatic because missing keys start at 0.
	counts := map[string]int{}
	for _, w := range strings.Fields("the quick cat and the lazy dog and the bat") {
		counts[w]++
	}

	// Iteration order is RANDOM, on purpose. Sort keys for stable output.
	for _, w := range slices.Sorted(maps.Keys(counts)) {
		fmt.Printf("%s=%d ", w, counts[w])
	}
	fmt.Println(len(counts))

	// A map of slices: grouping.
	byLen := map[int][]string{}
	for w := range counts {
		byLen[len(w)] = append(byLen[len(w)], w)
	}
	for _, n := range slices.Sorted(maps.Keys(byLen)) {
		group := byLen[n]
		slices.Sort(group)
		fmt.Println(n, group)
	}
}
