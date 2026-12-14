package examples_test

import (
	"fmt"

	"exercises/01_testing/examples"
)

func ExampleShout() {
	fmt.Println(examples.Shout("hello"))
	// Output: hello!
}

func ExampleInitials() {
	for _, name := range []string{"grace brewster hopper", "ada lovelace"} {
		fmt.Println(examples.Initials(name))
	}
	// Output:
	// GH
	// AL
}
