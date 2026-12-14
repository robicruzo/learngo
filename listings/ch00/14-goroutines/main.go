package main

import (
	"fmt"
	"sync"
	"time"
)

// slowSquare pretends to be slow work, like a network call.
func slowSquare(n int) int {
	time.Sleep(100 * time.Millisecond)
	return n * n
}

func main() {
	start := time.Now()
	results := make([]int, 5)

	// wg.Go starts f in a new goroutine and tracks it;
	// wg.Wait blocks until every tracked goroutine has returned.
	var wg sync.WaitGroup
	for i := range 5 {
		wg.Go(func() {
			results[i] = slowSquare(i) // each goroutine writes its own slot
		})
	}
	wg.Wait()

	fmt.Println(results)
	// Five 100ms jobs, but they ran at the same time.
	fmt.Println("took under 300ms:", time.Since(start) < 300*time.Millisecond)
}
