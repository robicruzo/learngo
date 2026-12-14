package stats

import "testing"

func TestMean(t *testing.T) {
	got := Mean([]float64{1, 2, 3, 4})
	want := 2.5
	if got != want {
		t.Errorf("Mean([1 2 3 4]) = %v, want %v", got, want)
	}
}
