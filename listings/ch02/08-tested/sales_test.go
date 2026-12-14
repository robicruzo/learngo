package main

import (
	"strings"
	"testing"
)

func TestParseSale(t *testing.T) {
	good := []string{"2026-01-02", "Harbor", "latte", "3", "4.20"}
	got, err := parseSale(good)
	if err != nil {
		t.Fatalf("parseSale(%q) error: %v", good, err)
	}
	want := Sale{Date: "2026-01-02", Store: "Harbor", Product: "latte", Qty: 3, UnitPrice: 4.20}
	if got != want { // structs of comparable fields can be compared with ==
		t.Errorf("parseSale(%q) = %+v, want %+v", good, got, want)
	}
}

func TestParseSaleErrors(t *testing.T) {
	tests := []struct {
		name    string
		rec     []string
		wantErr string // a substring the error must contain
	}{
		{"short row", []string{"2026-01-02", "Harbor", "latte"}, "want 5 fields"},
		{"qty not a number", []string{"d", "s", "p", "two", "1.00"}, "qty"},
		{"negative qty", []string{"d", "s", "p", "-1", "1.00"}, "not positive"},
		{"missing price", []string{"d", "s", "p", "1", ""}, "unit_price"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseSale(tt.rec)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("parseSale(%q) error = %v, want it to mention %q", tt.rec, err, tt.wantErr)
			}
		})
	}
}

func TestReadSales(t *testing.T) {
	in := strings.NewReader("date,store,product,qty,unit_price\n" +
		"2026-01-01,Harbor,tea,2,2.50\n" +
		"2026-01-01,Harbor,tea,oops,2.50\n" +
		"2026-01-02,Uptown,latte,1,4.20\n")
	sales, bad, err := readSales(in)
	if err != nil {
		t.Fatal(err)
	}
	if len(sales) != 2 || len(bad) != 1 {
		t.Fatalf("got %d sales and %d bad rows, want 2 and 1", len(sales), len(bad))
	}
	if !strings.HasPrefix(bad[0].Error(), "line 3:") {
		t.Errorf("bad row error %q should start with its line number", bad[0])
	}
}
