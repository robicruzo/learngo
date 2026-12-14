// Command tally summarises a sales CSV file by store, product or date.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("tally: ")

	by := flag.String("by", "store", "group by `column`: store, product or date")
	top := flag.Int("top", 0, "show only the top `N` groups (0 means all)")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: tally [flags] FILE.csv")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}

	if err := run(os.Stdout, os.Stderr, flag.Arg(0), *by, *top); err != nil {
		log.Fatal(err)
	}
}

// run does the real work. It takes its inputs as arguments and writes to
// the writers it is given, which makes it easy to test.
func run(stdout, stderr io.Writer, path, by string, top int) error {
	key, ok := groupers[by]
	if !ok {
		return fmt.Errorf("cannot group by %q (want store, product or date)", by)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	sales, bad, err := readSales(f)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	for _, e := range bad {
		fmt.Fprintln(stderr, "skipping", e)
	}

	rows := summarize(sales, key)
	if top > 0 && top < len(rows) {
		rows = rows[:top]
	}
	return printTable(stdout, by, rows)
}
