// Solution: parsesale.
package parsesale

import (
	"fmt"
	"strconv"
)

// A Sale is one row of the sales file: date, store, product, qty, unit_price.
type Sale struct {
	Date      string
	Store     string
	Product   string
	Qty       int
	UnitPrice float64
}

// ParseSale converts a 5-field CSV record into a Sale. It returns an error
// for a wrong field count, a qty that is not a positive whole number, or a
// unit_price that is not a number. Errors mention the column name.
func ParseSale(rec []string) (Sale, error) {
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
