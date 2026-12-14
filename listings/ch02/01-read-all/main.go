package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
)

func main() {
	log.SetFlags(0) // no timestamps: this is a CLI, not a server
	log.SetPrefix("tally: ")

	if len(os.Args) != 2 {
		log.Fatal("usage: tally FILE.csv")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	records, err := csv.NewReader(f).ReadAll()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("rows:", len(records)-1) // minus the header
}
