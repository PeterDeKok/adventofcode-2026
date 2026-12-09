package mtrx

import (
	"testing"

	"github.com/PeterDeKok/adventofcode-2026/lib/geo"
)

func TestOrientationApply(t *testing.T) {
	p := geo.P(2, 5) // y=2, x=5
	want := map[Orientation]geo.Point{
		Identity:         geo.P(2, 5),
		Rotate90:         geo.P(5, -2),
		Rotate180:        geo.P(-2, -5),
		Rotate270:        geo.P(-5, 2),
		HorizontalFlip:   geo.P(2, -5),
		VerticalFlip:     geo.P(-2, 5),
		MainDiagonalFlip: geo.P(5, 2),
		AntiDiagonalFlip: geo.P(-5, -2),
	}
	if len(AllTransforms) != 8 {
		t.Fatalf("AllTransforms has %d entries", len(AllTransforms))
	}
	for _, o := range AllTransforms {
		if got := o.Apply(p); got != want[o] {
			t.Errorf("%s.Apply(%v) = %v, want %v", o, p, got, want[o])
		}
	}
}

func TestRotate90IsClockwise(t *testing.T) {
	// Screen directions, y down: up -> right -> down -> left -> up.
	up, right, down, left := geo.D(-1, 0), geo.D(0, 1), geo.D(1, 0), geo.D(0, -1)
	seq := []geo.Direction{up, right, down, left, up}
	for i := 0; i < 4; i++ {
		if got := Rotate90.ApplyDirection(seq[i]); got != seq[i+1] {
			t.Errorf("Rotate90(%v) = %v, want %v", seq[i], got, seq[i+1])
		}
		if got := Rotate270.ApplyDirection(seq[i+1]); got != seq[i] {
			t.Errorf("Rotate270(%v) = %v, want %v", seq[i+1], got, seq[i])
		}
		if got := Rotate90.ApplyDirection(seq[i]); got != seq[i].TurnRight() {
			t.Errorf("Rotate90 disagrees with Direction.TurnRight for %v", seq[i])
		}
	}
}

func TestString(t *testing.T) {
	seen := map[string]bool{}
	for _, o := range AllTransforms {
		s := o.String()
		if s == "" || seen[s] {
			t.Errorf("bad or duplicate name %q for %v", s, o.o)
		}
		seen[s] = true
		if len(s) != len(names[Identity.o]) {
			t.Errorf("name %q has length %d, want %d", s, len(s), len(names[Identity.o]))
		}
	}
}

func TestLogValue(t *testing.T) {
	for _, o := range AllTransforms {
		if got := o.LogValue().String(); got != o.String() {
			t.Errorf("%v: LogValue %q != String %q", o.o, got, o.String())
		}
	}
}

func TestGroup(t *testing.T) {
	pts := []geo.Point{geo.P(2, 5), geo.P(-3, 7), geo.P(0, 1)}
	for _, o := range AllTransforms {
		for _, p := range pts {
			if got := o.Inverse().Apply(o.Apply(p)); got != p {
				t.Errorf("%s inverse: got %v want %v", o, got, p)
			}
		}
		if o.Then(o.Inverse()) != Identity || o.Inverse().Then(o) != Identity {
			t.Errorf("%s.Then(inverse) != identity", o)
		}
		for _, q := range AllTransforms {
			c := o.Then(q)
			if c.o < Identity.o || c.o > AntiDiagonalFlip.o {
				t.Fatalf("%s.Then(%s) = %v outside the group", o, q, c.o)
			}
			for _, p := range pts {
				if got, want := c.Apply(p), q.Apply(o.Apply(p)); got != want {
					t.Errorf("%s.Then(%s) = %s: %v != %v", o, q, c, got, want)
				}
			}
		}
	}
	if Rotate90.Then(Rotate90) != Rotate180 || Rotate90.Then(Rotate180) != Rotate270 {
		t.Error("rotation composition wrong")
	}
	if HorizontalFlip.Then(VerticalFlip) != Rotate180 {
		t.Error("H then V should be Rotate180")
	}
}

func TestAround(t *testing.T) {
	pivot := geo.P(10, 20)
	right := pivot.Right()
	tests := []struct {
		o    Orientation
		want geo.Point // image of pivot's right neighbour
	}{
		{Identity, right},
		{Rotate90, pivot.Down()},
		{Rotate180, pivot.Left()},
		{Rotate270, pivot.Up()},
		{HorizontalFlip, pivot.Left()},
		{VerticalFlip, right},
		{MainDiagonalFlip, pivot.Down()},
		{AntiDiagonalFlip, pivot.Up()},
	}
	for _, tt := range tests {
		tr := Around(tt.o, pivot)
		if got := tr.Apply(pivot); got != pivot {
			t.Errorf("%s: pivot moved to %v", tt.o, got)
		}
		if got := tr.Apply(right); got != tt.want {
			t.Errorf("%s: right neighbour -> %v, want %v", tt.o, got, tt.want)
		}
		if got := tr.Apply(pivot.Up()); got != tt.o.Apply(geo.P(-1, 0)).To(geo.Direction(pivot)) {
			t.Errorf("%s: up neighbour -> %v", tt.o, got)
		}
	}
}

func TestInBox(t *testing.T) {
	sizes := [][2]int{{1, 1}, {3, 3}, {4, 4}, {2, 5}, {5, 2}, {3, 4}}
	tops := []geo.Point{{}, geo.P(7, -3)}
	for _, top := range tops {
		for _, sz := range sizes {
			h, w := sz[0], sz[1]
			for _, o := range AllTransforms {
				var tr Transform
				if top == (geo.Point{}) {
					tr = InBox(o, h, w)
				} else {
					tr = InRect(o, top, h, w)
				}
				oh, ow := h, w
				if o.SwapsAxes() {
					oh, ow = w, h
				}
				// Corners: the image of each corner must be the corner the
				// orientation sends it to, inside the oh×ow target box.
				for _, c := range []geo.Point{geo.P(0, 0), geo.P(0, w-1), geo.P(h-1, 0), geo.P(h-1, w-1)} {
					got := tr.Apply(c.To(geo.Direction(top))).To(top.Diff(geo.Point{}))
					// Relative direction from the box centre must be o applied
					// to the source corner's relative direction (doubled to stay integral).
					sy, sx := 2*c.Y-(h-1), 2*c.X-(w-1)
					ry, rx := matrices[o.o].apply(sy, sx)
					wy, wx := (ry+oh-1)/2, (rx+ow-1)/2
					if got != geo.P(wy, wx) {
						t.Errorf("top %v %dx%d %s: corner %v -> %v, want %v", top, h, w, o, c, got, geo.P(wy, wx))
					}
				}
				// Bijection onto the target box.
				seen := map[geo.Point]bool{}
				for y := 0; y < h; y++ {
					for x := 0; x < w; x++ {
						q := tr.Apply(geo.P(top.Y+y, top.X+x))
						if q.Y < top.Y || q.Y >= top.Y+oh || q.X < top.X || q.X >= top.X+ow {
							t.Fatalf("top %v %dx%d %s: (%d,%d) -> %v outside target", top, h, w, o, y, x, q)
						}
						if seen[q] {
							t.Fatalf("top %v %dx%d %s: %v hit twice", top, h, w, o, q)
						}
						seen[q] = true
					}
				}
				// Inverse maps the target box back.
				inv := tr.Inverse()
				for y := 0; y < h; y++ {
					for x := 0; x < w; x++ {
						p := geo.P(top.Y+y, top.X+x)
						if got := inv.Apply(tr.Apply(p)); got != p {
							t.Fatalf("top %v %dx%d %s: inverse %v -> %v", top, h, w, o, p, got)
						}
					}
				}
			}
		}
	}
}

func TestInBoxClassicForms(t *testing.T) {
	// The old n-1 formulas for a square n×n box.
	const n = 5
	p := geo.P(1, 3)
	y, x := p.Y, p.X
	want := map[Orientation]geo.Point{
		Identity:         geo.P(y, x),
		Rotate90:         geo.P(x, n-1-y),
		Rotate180:        geo.P(n-1-y, n-1-x),
		Rotate270:        geo.P(n-1-x, y),
		HorizontalFlip:   geo.P(y, n-1-x),
		VerticalFlip:     geo.P(n-1-y, x),
		MainDiagonalFlip: geo.P(x, y),
		AntiDiagonalFlip: geo.P(n-1-x, n-1-y),
	}
	for o, w := range want {
		if got := InBox(o, n, n).Apply(p); got != w {
			t.Errorf("%s: %v, want %v", o, got, w)
		}
	}
}

func TestTransformCompose(t *testing.T) {
	ts := []Transform{
		Around(Rotate90, geo.P(3, 4)),
		InBox(MainDiagonalFlip, 3, 7),
		InRect(AntiDiagonalFlip, geo.P(-2, 5), 4, 2),
		New(HorizontalFlip, geo.P(1, -9)),
		New(Identity, geo.P(0, 0)),
	}
	pts := []geo.Point{geo.P(0, 0), geo.P(2, 5), geo.P(-3, 7)}
	for _, a := range ts {
		for _, b := range ts {
			c := a.Then(b)
			for _, p := range pts {
				if got, want := c.Apply(p), b.Apply(a.Apply(p)); got != want {
					t.Errorf("%v.Then(%v): %v != %v", a, b, got, want)
				}
			}
		}
		if id := a.Then(a.Inverse()); id != New(Identity, geo.P(0, 0)) {
			t.Errorf("%v.Then(inverse) = %v", a, id)
		}
	}
	// Four quarter turns around a pivot is the identity.
	r := Around(Rotate90, geo.P(3, 4))
	if got := r.Then(r).Then(r).Then(r); got != New(Identity, geo.P(0, 0)) {
		t.Errorf("rotate90^4 = %v", got)
	}
}

func TestZeroOrientationInvalid(t *testing.T) {
	var z Orientation
	if got := z.String(); got != "unknown__" {
		t.Errorf("zero String = %q, want unknown__", got)
	}
	if len(z.String()) != len(Identity.String()) {
		t.Errorf("unknown__ width %d != %d", len(z.String()), len(Identity.String()))
	}
	if got := z.LogValue().String(); got != "unknown__" {
		t.Errorf("zero LogValue = %q", got)
	}
	if z.Inverse() != z {
		t.Errorf("zero Inverse = %v, want invalid", z.Inverse())
	}
	if z.Then(z) != z {
		t.Errorf("zero.Then(zero) = %v, want invalid", z.Then(z))
	}
	for _, o := range AllTransforms {
		if o == z {
			t.Errorf("AllTransforms contains the invalid orientation")
		}
		if got := z.Then(o); got != z {
			t.Errorf("zero.Then(%v) = %v, want invalid", o, got)
		}
		if got := o.Then(z); got != z {
			t.Errorf("%v.Then(zero) = %v, want invalid", o, got)
		}
	}
	if AllTransforms[0] != Identity {
		t.Errorf("AllTransforms[0] = %v, want Identity", AllTransforms[0])
	}
	if got := z.Apply(geo.P(3, -4)); got != (geo.Point{}) {
		t.Errorf("zero.Apply = %v, want origin", got)
	}
}

func TestZeroTransform(t *testing.T) {
	var tr Transform
	if got := tr.String(); got != "unknown__+(0,0)" {
		t.Errorf("zero Transform String = %q", got)
	}
	if tr.Orientation() != (Orientation{}) {
		t.Errorf("zero Transform orientation = %v", tr.Orientation())
	}
	if tr != New(Orientation{}, geo.Point{}) {
		t.Errorf("New(invalid, origin) != zero Transform")
	}
}

var sink geo.Point

func BenchmarkOrientationApply(b *testing.B) {
	o := Rotate90
	p := geo.P(1, 2)
	for i := 0; i < b.N; i++ {
		p = o.Apply(p)
		p.X += i & 1
	}
	sink = p
}

func BenchmarkTransformApply(b *testing.B) {
	t := Around(Rotate90, geo.P(50, 50))
	p := geo.P(1, 2)
	for i := 0; i < b.N; i++ {
		p = t.Apply(p)
		p.X += i & 1
	}
	sink = p
}

func BenchmarkTransformApplyGrid(b *testing.B) {
	const h, w = 141, 141
	t := InBox(Rotate270, h, w)
	var acc int
	for i := 0; i < b.N; i++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				q := t.Apply(geo.P(y, x))
				acc += q.Y ^ q.X
			}
		}
	}
	sink.Y = acc
}
