package points

import "testing"

func TestDist(t *testing.T) {
	if got := (Point{0, 0}).Dist(Point{3, 4}); got != 5 {
		t.Errorf("Dist = %v, want 5", got)
	}
}

func TestMoveAndScale(t *testing.T) {
	p := Point{1, 2}
	p.Move(2, 3)
	if p != (Point{3, 5}) {
		t.Fatalf("after Move(2, 3): p = %+v, want {X:3 Y:5}", p)
	}
	p.Scale(2)
	if p != (Point{6, 10}) {
		t.Errorf("after Scale(2): p = %+v, want {X:6 Y:10}", p)
	}
}
