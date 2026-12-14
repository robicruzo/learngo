package stats_test

import (
	"fmt"

	"stats"
)

func ExampleMedian() {
	m, err := stats.Median([]float64{7, 1, 4, 10})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(m)
	// Output: 5.5
}
