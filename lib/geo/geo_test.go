package geo

import "testing"

func TestZeroIsOrigin(t *testing.T) {
	var p Point
	if p != P(0, 0) {
		t.Errorf("zero Point = %v, want origin", p)
	}
	if !p.Equals(P(0, 0)) {
		t.Errorf("zero Point does not Equal the origin")
	}
	if got := p.String(); got != "(0,0)" {
		t.Errorf("zero Point String = %q", got)
	}
	if got := p.To(D(2, -3)); got != P(2, -3) {
		t.Errorf("origin.To(2,-3) = %v", got)
	}
	var d Direction
	if got := P(4, 5).To(d); got != P(4, 5) {
		t.Errorf("To(zero Direction) moved the point to %v", got)
	}
}

func TestEquals(t *testing.T) {
	if !P(3, -1).Equals(P(3, -1)) {
		t.Error("equal points not Equal")
	}
	if P(3, -1).Equals(P(-1, 3)) {
		t.Error("swapped points Equal")
	}
}

func TestContains(t *testing.T) {
	b := Bounds{Y1: 2, Y2: -1, X1: 0, X2: 4} // corners given out of order
	in := []Point{{}, P(-1, 0), P(2, 4), P(1, 2)}
	out := []Point{P(3, 0), P(0, 5), P(-2, 2), P(0, -1)}
	for _, p := range in {
		if !b.Contains(p) || !p.IsBound(b) {
			t.Errorf("%v should be in %v", p, b)
		}
	}
	for _, p := range out {
		if b.Contains(p) {
			t.Errorf("%v should not be in %v", p, b)
		}
	}
	if (Bounds{Y1: 1, Y2: 2, X1: 1, X2: 2}).Contains(Point{}) {
		t.Error("origin inside a box that excludes it")
	}
}

func TestMoves(t *testing.T) {
	p := P(5, 7)
	if p.Up() != P(4, 7) || p.Down() != P(6, 7) || p.Left() != P(5, 6) || p.Right() != P(5, 8) {
		t.Error("Up/Down/Left/Right wrong")
	}
	if got := p.Diff(P(2, 9)); got != D(-3, 2) {
		t.Errorf("Diff = %v", got)
	}
	if got := DyDx(p, P(2, 9)); got != D(-3, 2) {
		t.Errorf("DyDx = %v", got)
	}
	if got := D(-6, 4).Norm(); got != D(-1, 1) {
		t.Errorf("Norm = %v", got)
	}
	if got := D(-6, 4).Flip(); got != D(6, -4) {
		t.Errorf("Flip = %v", got)
	}
	if got := D(-1, 0).TurnRight(); got != D(0, 1) {
		t.Errorf("TurnRight(up) = %v", got)
	}
	if got := D(-1, 0).TurnLeft(); got != D(0, -1) {
		t.Errorf("TurnLeft(up) = %v", got)
	}
}

func TestDirectionStringValues(t *testing.T) {
	var zero Direction
	if got := zero.StringValues(); got != "(0,0)" {
		t.Errorf("zero Direction StringValues = %q", got)
	}
	// No named directions in the package: the eight units String() draws.
	units := map[Direction]string{
		D(-1, -1): "(-1,-1)", D(-1, 0): "(-1,0)", D(-1, 1): "(-1,1)",
		D(0, -1): "(0,-1)", D(0, 1): "(0,1)",
		D(1, -1): "(1,-1)", D(1, 0): "(1,0)", D(1, 1): "(1,1)",
	}
	for d, want := range units {
		if got := d.StringValues(); got != want {
			t.Errorf("%v StringValues = %q, want %q", d, got, want)
		}
	}
	if got := D(-6, 4).StringValues(); got != "(-6,4)" {
		t.Errorf("non-unit StringValues = %q", got)
	}
	if got := D(-12, -305).StringValues(); got != "(-12,-305)" {
		t.Errorf("negative StringValues = %q", got)
	}
	// Y comes first, like Point.String; Y≠X so a swap shows.
	if got := D(2, 7).StringValues(); got != "(2,7)" {
		t.Errorf("D(2,7) StringValues = %q, want Y then X", got)
	}
	if got, p := D(3, -8).StringValues(), P(3, -8).String(); got != p {
		t.Errorf("StringValues %q differs from Point.String %q", got, p)
	}
}
