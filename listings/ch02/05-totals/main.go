package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
)

// A Sale is one row of the sales file.
type Sale struct {
	Date      string
	Store     string
	Product   string
	Qty       int
	UnitPrice float64
}

// parseSale turns one CSV record into a Sale, or explains what is wrong.
func parseSale(rec []string) (Sale, error) {
	if len(rec) != 5 {
		return Sale{}, fmt.Errorf("want 5 fields, got %d", len(rec))
	}
	qty, err := strconv.Atoi(rec[3])
	if err != nil {
		return Sale{}, fmt.Errorf("qty: %w", err)
	}
	if qty <= 0 {
		return Sale{}, fmt.Errorf("qty: %d is not positive", qty)
	}
	price, err := strconv.ParseFloat(rec[4], 64)
	if err != nil {
		return Sale{}, fmt.Errorf("unit_price: %w", err)
	}
	return Sale{Date: rec[0], Store: rec[1], Product: rec[2], Qty: qty, UnitPrice: price}, nil
}

func main() {
	log.SetFlags(0)
	log.SetPrefix("tally: ")

	if len(os.Args) != 2 {
		log.Fatal("usage: tally FILE.csv")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	r := csv.NewReader(f)
	r.FieldsPerRecord = -1
	if _, err := r.Read(); err != nil { // skip the header
		log.Fatal(err)
	}

	var sales []Sale
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		s, err := parseSale(rec)
		if err != nil {
			line, _ := r.FieldPos(0) // where did this record start?
			fmt.Fprintf(os.Stderr, "skipping line %d: %v\n", line, err)
			continue
		}
		sales = append(sales, s)
	}
	revenue := make(map[string]float64) // or: map[string]float64{}
	for _, s := range sales {
		revenue[s.Store] += float64(s.Qty) * s.UnitPrice
	}

	// Ranging over a map visits keys in random order. Sort them first.
	for _, store := range slices.Sorted(maps.Keys(revenue)) {
		fmt.Printf("%-10s %9.2f\n", store, revenue[store])
	}
}
