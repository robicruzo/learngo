package topwords

import (
	"slices"
	"testing"
)

func TestTopWords(t *testing.T) {
	text := `The cat sat. The dog sat! A cat? "The" end — don't stop, DON'T.`
	tests := []struct {
		n    int
		want []string
	}{
		{1, []string{"the"}},
		{3, []string{"the", "cat", "don't"}},
		{4, []string{"the", "cat", "don't", "sat"}},
		{100, []string{"the", "cat", "don't", "sat", "a", "dog", "end", "stop"}},
	}
	for _, tt := range tests {
		got, err := TopWords(text, tt.n)
		if err != nil {
			t.Fatalf("TopWords(text, %d) error: %v", tt.n, err)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("TopWords(text, %d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestTopWordsUnicode(t *testing.T) {
	got, err := TopWords("Café, café, CAFÉ; naïve über-naïve", 2)
	want := []string{"café", "naïve"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("TopWords(unicode) = %q, %v; want %q", got, err, want)
	}
}

func TestTopWordsEdges(t *testing.T) {
	if got, err := TopWords("   ...  ", 3); err != nil || len(got) != 0 {
		t.Errorf("TopWords(no words) = %q, %v; want empty, nil", got, err)
	}
	for _, n := range []int{0, -1} {
		if _, err := TopWords("a b c", n); err == nil {
			t.Errorf("TopWords(text, %d) should return an error", n)
		}
	}
}
