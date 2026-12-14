package main

import "fmt"

func main() {
	s := "naïve"
	fmt.Println(len(s), s[2] == 'ï')
}
