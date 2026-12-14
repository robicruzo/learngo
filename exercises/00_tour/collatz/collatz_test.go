package collatz

import "testing"

func TestSteps(t *testing.T) {
	tests := []struct{ n, want int }{
		{1, 0},
		{2, 1},
		{3, 7},
		{6, 8},
		{27, 111},
		{97, 118},
	}
	for _, tt := range tests {
		if got := Steps(tt.n); got != tt.want {
			t.Errorf("Steps(%d) = %d, want %d", tt.n, got, tt.want)
		}
	}
}
