// Solution: revenue.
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
	return float64(s.Qty) * s.UnitPrice // no implicit int→float64
}

// RevenueBy totals revenue per group; key picks each sale's group.
func RevenueBy(sales []Sale, key func(Sale) string) map[string]float64 {
	totals := make(map[string]float64) // a nil map cannot be written to
	for _, s := range sales {
		totals[key(s)] += Revenue(s)
	}
	return totals
}
