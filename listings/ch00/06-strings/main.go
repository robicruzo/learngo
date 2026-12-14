package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "héllo, 世界"

	// len counts BYTES. Go strings are UTF-8 encoded byte sequences.
	fmt.Println(len(s), utf8.RuneCountInString(s))

	// Indexing gives a byte (uint8), not a character.
	fmt.Println(s[0], string(s[0]), s[1])

	// range over a string decodes runes (Unicode code points)
	// and gives you each one's byte offset.
	for i, r := range "hé世" {
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	// The strings package holds what Python keeps as str methods.
	fmt.Println(strings.ToUpper(s), strings.Contains(s, "llo"))
	fmt.Println(strings.Split("a,b,c", ","), strings.Fields("  lots   of space "))
	fmt.Println(strings.Join([]string{"x", "y", "z"}, "-"))

	// Strings are immutable. Build big strings with a strings.Builder.
	var b strings.Builder
	for i := range 3 {
		fmt.Fprintf(&b, "[%d]", i)
	}
	fmt.Println(b.String())
}
