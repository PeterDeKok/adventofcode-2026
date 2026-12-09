// Package mtrx models the 8 symmetries of the square grid (the dihedral group
// D4) as 2×2 integer matrices, plus affine transforms (symmetry + offset).
//
// Convention: points are (y, x) with y growing downward and x rightward.
// Rotations are clockwise as seen on screen. A symmetry maps
//
//	y' = a·y + b·x
//	x' = c·y + d·x
//
// with a, b, c, d in {-1, 0, 1}.
package mtrx

import (
	"fmt"
	"log/slog"

	"github.com/PeterDeKok/adventofcode-2026/lib/geo"
)

// The 8 orientations. They are variables only because Go has no constants
// of struct type; treat them as constants and never assign to them.
var (
	Identity         = Orientation{1} // (y, x) -> (y, x)
	Rotate90         = Orientation{2} // (y, x) -> (x, -y)   90° clockwise
	Rotate180        = Orientation{3} // (y, x) -> (-y, -x)
	Rotate270        = Orientation{4} // (y, x) -> (-x, y)   270° clockwise (90° counter-clockwise)
	HorizontalFlip   = Orientation{5} // (y, x) -> (y, -x)   mirror left-right, x inverts
	VerticalFlip     = Orientation{6} // (y, x) -> (-y, x)   mirror top-bottom, y inverts
	MainDiagonalFlip = Orientation{7} // (y, x) -> (x, y)    transpose
	AntiDiagonalFlip = Orientation{8} // (y, x) -> (-x, -y)
)

// AllTransforms lists the 8 valid orientations, Identity first. The invalid
// zero Orientation is not in it.
var AllTransforms = []Orientation{
	Identity,
	Rotate90,
	Rotate180,
	Rotate270,
	HorizontalFlip,
	VerticalFlip,
	MainDiagonalFlip,
	AntiDiagonalFlip,
}

// The tables are indexed by Orientation.o and sized 16 so that o&15 elides
// the bounds check. Row 0 is the invalid orientation: an all-zero matrix,
// name "unknown__". Rows 9..15 are unreachable and also read as invalid.
var matrices = [16]matrix{
	1: {1, 0, 0, 1},   // Identity
	2: {0, 1, -1, 0},  // Rotate90
	3: {-1, 0, 0, -1}, // Rotate180
	4: {0, -1, 1, 0},  // Rotate270
	5: {1, 0, 0, -1},  // HorizontalFlip
	6: {-1, 0, 0, 1},  // VerticalFlip
	7: {0, 1, 1, 0},   // MainDiagonalFlip
	8: {0, -1, -1, 0}, // AntiDiagonalFlip
}

const unknownName = "unknown__"

var names = [16]string{
	0: unknownName,
	1: "identity_",
	2: "rotate+90",
	3: "rotate180",
	4: "rotate270",
	5: "horizflip",
	6: "vrtclflip",
	7: "+diagflip",
	8: "-diagflip",
}

// inverses[o] is the inverse (transpose) of o; then[o][p] is "o, then p".
// Entries involving the invalid orientation stay zero, i.e. invalid.
var (
	inverses [16]Orientation
	then     [16][16]Orientation
)

// Orientation is one of the 8 square symmetries, applied around the origin.
// Orientation is comparable and usable as a map key, but only this package
// can make one: use the Identity … AntiDiagonalFlip variables or AllTransforms.
//
// The zero value is invalid ("unknown__"): its matrix is all zero, its
// Inverse is itself, and Then with an invalid side is invalid.
type Orientation struct{ o uint8 }

var _ slog.LogValuer = Orientation{}

type matrix struct{ a, b, c, d int }

func init() {
	find := func(m matrix) Orientation {
		for _, o := range AllTransforms {
			if matrices[o.o] == m {
				return o
			}
		}
		panic("mtrx: matrix outside the square group")
	}
	for _, o := range AllTransforms {
		m := matrices[o.o]
		inverses[o.o] = find(matrix{m.a, m.c, m.b, m.d})
		for _, p := range AllTransforms {
			then[o.o][p.o] = find(matrices[p.o].mul(m))
		}
	}
	for i := len(AllTransforms) + 1; i < len(names); i++ {
		names[i] = unknownName
	}
}

// mul returns m·n (apply n first, then m).
func (m matrix) mul(n matrix) matrix {
	return matrix{
		a: m.a*n.a + m.b*n.c, b: m.a*n.b + m.b*n.d,
		c: m.c*n.a + m.d*n.c, d: m.c*n.b + m.d*n.d,
	}
}

func (m matrix) apply(y, x int) (int, int) {
	return m.a*y + m.b*x, m.c*y + m.d*x
}

// String returns the name, e.g. "rotate+90"; all names have the same width.
// The invalid zero value is "unknown__".
func (o Orientation) String() string {
	return names[o.o&15]
}

// LogValue logs an Orientation as its name (see String).
func (o Orientation) LogValue() slog.Value {
	return slog.StringValue(o.String())
}

// Apply maps p around the origin. The invalid orientation maps every point
// to the origin.
func (o Orientation) Apply(p geo.Point) geo.Point {
	m := matrices[o.o&15]
	return geo.Point{Y: m.a*p.Y + m.b*p.X, X: m.c*p.Y + m.d*p.X}
}

// ApplyDirection maps a direction vector.
func (o Orientation) ApplyDirection(v geo.Direction) geo.Direction {
	return geo.Direction(o.Apply(geo.Point(v)))
}

// Inverse returns the orientation that undoes o (the transposed matrix).
func (o Orientation) Inverse() Orientation {
	return inverses[o.o&15]
}

// Then returns the orientation equal to applying o first, then next:
// o.Then(next).Apply(p) == next.Apply(o.Apply(p)).
func (o Orientation) Then(next Orientation) Orientation {
	return then[o.o&15][next.o&15]
}

// SwapsAxes reports whether o turns an H×W box into a W×H box.
func (o Orientation) SwapsAxes() bool {
	return matrices[o.o&15].a == 0
}

// Transform is an affine square symmetry: p' = M·p + offset, where M is an
// Orientation. It is comparable. The zero value carries the invalid
// orientation and an all-zero matrix (it prints "unknown__+(0,0)"); use a
// constructor.
type Transform struct {
	a, b, c, d int // matrix of o, copied so Apply needs no table lookup
	dy, dx     int // offset
	o          Orientation
}

// New returns the transform p' = o·p + offset.
func New(o Orientation, offset geo.Point) Transform {
	m := matrices[o.o&15]
	return Transform{a: m.a, b: m.b, c: m.c, d: m.d, dy: offset.Y, dx: offset.X, o: o}
}

// Around returns o rotated/mirrored around pivot: the pivot stays fixed.
// offset = pivot − M·pivot.
func Around(o Orientation, pivot geo.Point) Transform {
	y, x := matrices[o.o&15].apply(pivot.Y, pivot.X)
	return New(o, geo.P(pivot.Y-y, pivot.X-x))
}

// InBox returns o applied in place to the h×w box of cells with its top-left
// at the origin, i.e. rows 0..h-1 and columns 0..w-1. The box maps exactly
// onto the resulting box with its top-left at the origin: h×w if o keeps the
// axes, w×h if it swaps them (see SwapsAxes). For a square n×n box this is
// the classic form, e.g. Rotate90: (y, x) -> (x, n-1-y).
func InBox(o Orientation, h, w int) Transform {
	return InRect(o, geo.Point{}, h, w)
}

// InRect is InBox for an h×w box whose top-left cell is topLeft. The result
// box has the same top-left cell.
func InRect(o Orientation, topLeft geo.Point, h, w int) Transform {
	m := matrices[o.o&15]
	// Shift so that the minimum corner of M·box lands on topLeft. Each
	// output coordinate is a sum of terms ±y or ±x; its minimum over the box
	// takes y = h-1 (resp. x = w-1) for a negative coefficient, 0 otherwise.
	ty, tx := m.apply(topLeft.Y, topLeft.X)
	minY := min(m.a, 0)*(h-1) + min(m.b, 0)*(w-1)
	minX := min(m.c, 0)*(h-1) + min(m.d, 0)*(w-1)
	return New(o, geo.P(topLeft.Y-ty-minY, topLeft.X-tx-minX))
}

// Apply returns M·p + offset. Branchless.
func (t Transform) Apply(p geo.Point) geo.Point {
	return geo.Point{Y: t.a*p.Y + t.b*p.X + t.dy, X: t.c*p.Y + t.d*p.X + t.dx}
}

// Orientation returns the linear part M.
func (t Transform) Orientation() Orientation {
	return t.o
}

// Offset returns the translation part.
func (t Transform) Offset() geo.Point {
	return geo.P(t.dy, t.dx)
}

// Inverse returns the transform that undoes t: p = Mᵀ·p' − Mᵀ·offset.
func (t Transform) Inverse() Transform {
	inv := t.o.Inverse()
	y, x := matrices[inv.o&15].apply(t.dy, t.dx)
	return New(inv, geo.P(-y, -x))
}

// Then returns the transform equal to applying t first, then next:
// t.Then(next).Apply(p) == next.Apply(t.Apply(p)).
func (t Transform) Then(next Transform) Transform {
	y, x := matrices[next.o.o&15].apply(t.dy, t.dx)
	return New(t.o.Then(next.o), geo.P(y+next.dy, x+next.dx))
}

// String returns e.g. "rotate+90+(0,4)".
func (t Transform) String() string {
	return fmt.Sprintf("%s+(%d,%d)", t.o, t.dy, t.dx)
}
