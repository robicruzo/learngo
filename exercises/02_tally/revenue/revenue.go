// Exercise revenue — Chapter 2
//
// Two classic Go stumbles in one file: one stops the build, the other
// panics at run time. Fix both.
package revenue

// A Sale is one row of the sales file.
type Sale struct {
	Store     string
	Product   string
	Qty       int
	UnitPrice float64
}

// Revenue is quantity times unit price.
func Revenue(s Sale) float64 {
	return s.Qty * s.UnitPrice
}

// RevenueBy totals revenue per group; key picks each sale's group.
func RevenueBy(sales []Sale, key func(Sale) string) map[string]float64 {
	var totals map[string]float64
	for _, s := range sales {
		totals[key(s)] += Revenue(s)
	}
	return totals
}
