package revenue

import (
	"maps"
	"testing"
)

var sales = []Sale{
	{"Harbor", "tea", 2, 2.5},
	{"Uptown", "latte", 1, 4.25},
	{"Harbor", "latte", 3, 4.25},
}

func TestRevenue(t *testing.T) {
	if got := Revenue(sales[0]); got != 5 {
		t.Errorf("Revenue(%+v) = %v, want 5", sales[0], got)
	}
}

func TestRevenueBy(t *testing.T) {
	byStore := RevenueBy(sales, func(s Sale) string { return s.Store })
	if want := map[string]float64{"Harbor": 17.75, "Uptown": 4.25}; !maps.Equal(byStore, want) {
		t.Errorf("by store = %v, want %v", byStore, want)
	}
	byProduct := RevenueBy(sales, func(s Sale) string { return s.Product })
	if want := map[string]float64{"tea": 5, "latte": 17}; !maps.Equal(byProduct, want) {
		t.Errorf("by product = %v, want %v", byProduct, want)
	}
	if got := RevenueBy(nil, func(s Sale) string { return s.Store }); got == nil || len(got) != 0 {
		t.Errorf("no sales: got %#v, want an empty, non-nil map", got)
	}
}
