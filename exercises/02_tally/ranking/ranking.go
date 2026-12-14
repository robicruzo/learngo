// Exercise ranking — Chapter 2
//
// Rank should produce a leaderboard: biggest total first, and equal
// totals in alphabetical order so the output never changes between runs.
// Right now it sorts the wrong way and ignores ties.
package ranking

import (
	"cmp"
	"slices"
)

// A Row is one entry in the leaderboard.
type Row struct {
	Key   string
	Total float64
}

// Rank turns totals into rows sorted by Total (descending), then Key
// (ascending).
func Rank(totals map[string]float64) []Row {
	rows := make([]Row, 0, len(totals))
	for k, v := range totals {
		rows = append(rows, Row{k, v})
	}
	slices.SortFunc(rows, func(a, b Row) int {
		return cmp.Compare(a.Total, b.Total)
	})
	return rows
}
