package divmod

import "testing"

func TestFloorDivMod(t *testing.T) {
	tests := []struct{ a, b, q, r int }{
		{7, 2, 3, 1},
		{-7, 2, -4, 1},
		{7, -2, -4, -1},
		{-7, -2, 3, -1},
		{6, 3, 2, 0},
		{-6, 3, -2, 0},
		{0, 5, 0, 0},
	}
	for _, tt := range tests {
		q, r := FloorDivMod(tt.a, tt.b)
		if q != tt.q || r != tt.r {
			t.Errorf("FloorDivMod(%d, %d) = (%d, %d), want (%d, %d) like Python's divmod",
				tt.a, tt.b, q, r, tt.q, tt.r)
		}
	}
}
