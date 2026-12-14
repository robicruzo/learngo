package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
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

// Revenue is what the sale brought in.
func (s Sale) Revenue() float64 {
	return float64(s.Qty) * s.UnitPrice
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

// readSales reads a sales CSV that starts with a header row. Rows that do
// not parse are skipped and described in bad; err is for problems that
// stop the whole read.
func readSales(r io.Reader) (sales []Sale, bad []error, err error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1 // ragged rows are reported by parseSale instead
	if _, err := cr.Read(); err != nil {
		return nil, nil, fmt.Errorf("reading header: %w", err)
	}
	for {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			return sales, bad, nil
		}
		if err != nil {
			return nil, nil, err
		}
		s, err := parseSale(rec)
		if err != nil {
			line, _ := cr.FieldPos(0)
			bad = append(bad, fmt.Errorf("line %d: %w", line, err))
			continue
		}
		sales = append(sales, s)
	}
}
