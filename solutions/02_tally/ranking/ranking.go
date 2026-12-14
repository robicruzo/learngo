// Solution: ranking.
package ranking

import (
	"cmp"
	"slices"
	"strings"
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
		return cmp.Or(
			cmp.Compare(b.Total, a.Total), // b before a: descending
			strings.Compare(a.Key, b.Key), // tie-break: A→Z
		)
	})
	return rows
}
