package hello

import "testing"

func TestGreeting(t *testing.T) {
	if got, want := Greeting("Gopher"), "Hello, Gopher!"; got != want {
		t.Errorf("Greeting(%q) = %q, want %q", "Gopher", got, want)
	}
}
