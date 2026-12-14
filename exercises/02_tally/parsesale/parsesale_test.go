package parsesale

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

func TestParseSaleGood(t *testing.T) {
	got, err := ParseSale([]string{"2026-01-09", "Harbor", "tea", "2", "2.50"})
	want := Sale{"2026-01-09", "Harbor", "tea", 2, 2.5}
	if err != nil || got != want {
		t.Errorf("ParseSale(good row) = %+v, %v; want %+v, nil", got, err, want)
	}
}

func TestParseSaleBad(t *testing.T) {
	tests := []struct {
		name    string
		rec     []string
		mention string
	}{
		{"too few fields", []string{"2026-01-09", "Harbor", "tea"}, "field"},
		{"too many fields", []string{"d", "s", "p", "1", "1", "extra"}, "field"},
		{"qty is a word", []string{"d", "s", "p", "two", "1.00"}, "qty"},
		{"qty is zero", []string{"d", "s", "p", "0", "1.00"}, "qty"},
		{"qty is negative", []string{"d", "s", "p", "-3", "1.00"}, "qty"},
		{"price is empty", []string{"d", "s", "p", "1", ""}, "unit_price"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseSale(tt.rec)
			if err == nil {
				t.Fatalf("ParseSale(%q) returned no error", tt.rec)
			}
			if !strings.Contains(err.Error(), tt.mention) {
				t.Errorf("error %q should mention %q", err, tt.mention)
			}
		})
	}
}

func TestParseSaleWrapsCause(t *testing.T) {
	_, err := ParseSale([]string{"d", "s", "p", "two", "1.00"})
	if !errors.Is(err, strconv.ErrSyntax) {
		t.Errorf("error %v should wrap the strconv error with %%w", err)
	}
}
