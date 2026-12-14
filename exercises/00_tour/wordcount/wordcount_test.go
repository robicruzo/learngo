package wordcount

import (
	"maps"
	"testing"
)

func TestCount(t *testing.T) {
	got := Count("the cat and The hat\nand THE bat")
	want := map[string]int{"the": 3, "cat": 1, "and": 2, "hat": 1, "bat": 1}
	if !maps.Equal(got, want) {
		t.Errorf("Count(...) = %v, want %v", got, want)
	}
}

func TestCountEmpty(t *testing.T) {
	got := Count("   ")
	if got == nil {
		t.Fatal("Count returned a nil map; return an empty one so callers can add to it")
	}
	if len(got) != 0 {
		t.Errorf("Count(blank) = %v, want empty", got)
	}
}
