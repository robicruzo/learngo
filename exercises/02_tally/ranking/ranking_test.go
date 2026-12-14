package ranking

import (
	"slices"
	"testing"
)

func TestRank(t *testing.T) {
	totals := map[string]float64{
		"Harbor": 30, "Airport": 10, "Uptown": 30, "Docks": 30, "Mall": 50, "Bridge": 10,
	}
	want := []Row{
		{"Mall", 50}, {"Docks", 30}, {"Harbor", 30}, {"Uptown", 30}, {"Airport", 10}, {"Bridge", 10},
	}
	for range 10 { // map order is random: a correct Rank gives the same answer every time
		if got := Rank(totals); !slices.Equal(got, want) {
			t.Fatalf("Rank =\n  %v\nwant\n  %v", got, want)
		}
	}
}

func TestRankEmpty(t *testing.T) {
	if got := Rank(nil); len(got) != 0 {
		t.Errorf("Rank(nil) = %v, want no rows", got)
	}
}
