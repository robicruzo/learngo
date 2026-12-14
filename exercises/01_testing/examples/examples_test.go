package examples

import "testing"

// This test pins the behaviour, so the fix has to go in the examples.
func TestBehaviour(t *testing.T) {
	if got := Shout("go"); got != "GO!" {
		t.Errorf("Shout(go) = %q", got)
	}
	if got := Initials("rob pike"); got != "RP" {
		t.Errorf("Initials(rob pike) = %q", got)
	}
}
