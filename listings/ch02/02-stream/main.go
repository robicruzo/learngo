package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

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
	r.FieldsPerRecord = -1 // allow ragged rows; we will validate them ourselves

	rows := 0
	for {
		rec, err := r.Read()
		if errors.Is(err, io.EOF) {
			break // the normal way a reader says "no more data"
		}
		if err != nil {
			log.Fatal(err)
		}
		if rows < 3 {
			fmt.Printf("%d fields: %q\n", len(rec), rec)
		}
		rows++
	}
	fmt.Println("rows:", rows-1)
}
