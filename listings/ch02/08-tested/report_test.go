package main

import (
	"bytes"
	"slices"
	"testing"
)

func TestSummarize(t *testing.T) {
	sales := []Sale{
		{Store: "B", Qty: 1, UnitPrice: 10},
		{Store: "A", Qty: 2, UnitPrice: 5},
		{Store: "C", Qty: 1, UnitPrice: 1},
		{Store: "B", Qty: 1, UnitPrice: 2},
	}
	got := summarize(sales, groupers["store"])
	want := []Row{
		{"B", 2, 12},
		{"A", 1, 10},
		{"C", 1, 1},
	}
	if !slices.Equal(got, want) {
		t.Errorf("summarize:\n got %v\nwant %v", got, want)
	}
}

func TestRunRejectsUnknownGrouping(t *testing.T) {
	var out, errOut bytes.Buffer
	err := run(&out, &errOut, "coffee.csv", "flavour", 0)
	if err == nil {
		t.Fatal("want an error for -by flavour")
	}
}

func TestRunTop(t *testing.T) {
	var out, errOut bytes.Buffer
	if err := run(&out, &errOut, "coffee.csv", "store", 2); err != nil {
		t.Fatal(err)
	}
	want := `   store  sales  revenue
  Uptown    161  3784.50
  Harbor    155  3589.55
   TOTAL    316  7374.05
`
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out.String(), want)
	}
}
