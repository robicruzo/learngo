// Exercise parsesale — Chapter 2
//
// This ParseSale trusts its input completely: it ignores conversion
// errors and indexes fields that may not exist. Make it validate the
// record the way tally's parseSale does, with errors that name the column.
package parsesale

import "strconv"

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
	qty, _ := strconv.Atoi(rec[3])
	price, _ := strconv.ParseFloat(rec[4], 64)
	return Sale{rec[0], rec[1], rec[2], qty, price}, nil
}
