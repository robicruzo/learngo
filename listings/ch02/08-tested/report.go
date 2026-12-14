package main

import (
	"cmp"
	"fmt"
	"io"
	"slices"
	"strings"
	"text/tabwriter"
)

// A Row is one line of the report: a group and its totals.
type Row struct {
	Key     string
	Sales   int
	Revenue float64
}

// groupers maps each -by value to the function that picks the group key.
var groupers = map[string]func(Sale) string{
	"store":   func(s Sale) string { return s.Store },
	"product": func(s Sale) string { return s.Product },
	"date":    func(s Sale) string { return s.Date },
}

// summarize groups sales by key and orders the groups by revenue, highest
// first, breaking ties alphabetically so the output is always the same.
func summarize(sales []Sale, key func(Sale) string) []Row {
	groups := make(map[string]Row)
	for _, s := range sales {
		k := key(s)
		r := groups[k] // the zero Row if k is new
		r.Key = k
		r.Sales++
		r.Revenue += s.Revenue()
		groups[k] = r // write the updated copy back
	}

	rows := make([]Row, 0, len(groups))
	for _, r := range groups {
		rows = append(rows, r)
	}
	slices.SortFunc(rows, func(a, b Row) int {
		return cmp.Or(
			cmp.Compare(b.Revenue, a.Revenue), // descending
			strings.Compare(a.Key, b.Key),     // then A→Z
		)
	})
	return rows
}

// printTable writes rows as an aligned, right-justified table.
func printTable(w io.Writer, by string, rows []Row) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	fmt.Fprintf(tw, "%s\tsales\trevenue\t\n", by)
	var sales int
	var revenue float64
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%d\t%.2f\t\n", r.Key, r.Sales, r.Revenue)
		sales += r.Sales
		revenue += r.Revenue
	}
	fmt.Fprintf(tw, "TOTAL\t%d\t%.2f\t\n", sales, revenue)
	return tw.Flush()
}
