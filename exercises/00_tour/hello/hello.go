// Exercise hello — Chapter 0.1
//
// Your first exercise does not compile. Run `learngo` and read the error:
// Go's compiler messages are short and precise, so get in the habit of
// reading them slowly. Make the test pass without changing hello_test.go.
package hello

// Greeting returns a friendly greeting for name.
func Greeting(name string) string {
	return fmt.Sprintf("Hello, %s!", name)
}
