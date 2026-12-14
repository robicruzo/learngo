// Command gen writes the synthetic datasets used by the book.
//
//	go run ./datasets/gen
//
// Output is deterministic (fixed random seed), so the book's printed
// results never drift. The data is invented; no real shops were harmed.
package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"
)

type product struct {
	name  string
	price float64
}

var (
	stores   = []string{"Downtown", "Harbor", "Uptown", "Airport"}
	products = []product{
		{"espresso", 2.80}, {"latte", 4.20}, {"cappuccino", 4.00},
		{"cold brew", 4.50}, {"tea", 2.50}, {"croissant", 3.25}, {"muffin", 2.95},
	}
)

func main() {
	if err := writeCoffee(filepath.Join("datasets", "coffee.csv")); err != nil {
		log.Fatal(err)
	}
}

// writeCoffee writes one month of sales for four coffee shops, with a
// handful of deliberately broken rows for the error-handling lessons.
func writeCoffee(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	rng := rand.New(rand.NewPCG(2026, 1))
	w := csv.NewWriter(f)
	w.Write([]string{"date", "store", "product", "qty", "unit_price"})

	day := time.Date(2026, time.January, 1, 0, 0, 0, 0, time.UTC)
	row := 0
	for range 31 {
		for _, store := range stores {
			for range 4 + rng.IntN(3) {
				p := products[rng.IntN(len(products))]
				qty := 1 + rng.IntN(12)
				rec := []string{day.Format(time.DateOnly), store, p.name, fmt.Sprint(qty), fmt.Sprintf("%.2f", p.price)}
				row++
				switch row { // messy data, on purpose
				case 57:
					rec[3] = "two"
				case 211:
					rec[4] = ""
				case 389:
					rec = rec[:3]
				case 502:
					rec[3] = "-3"
				}
				w.Write(rec)
			}
		}
		day = day.AddDate(0, 0, 1)
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return err
	}
	return f.Close()
}
