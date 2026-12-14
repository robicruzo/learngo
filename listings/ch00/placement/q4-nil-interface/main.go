package main

import "fmt"

type NotFound struct{}

func (*NotFound) Error() string { return "not found" }

func find() error {
	var p *NotFound // nil pointer
	return p
}

func main() {
	fmt.Println(find() == nil)
}
