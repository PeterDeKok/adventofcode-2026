// Package geo holds grid points, directions, bounds and Manhattan distance.
//
// Point is a plain (Y, X) pair: its zero value is the origin, not "no point".
// Absence of a point is the caller's to express: a comma-ok return, a map
// comma-ok lookup, depth 0 for a BFS root, and so on.
package geo

import (
	"fmt"
	"log/slog"

	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

// Point is a grid position, y growing downward and x rightward. The zero
// value is the origin.
type Point struct{ Y, X int }

var _ slog.LogValuer = Point{}
var _ draw.YXer = Point{}

func P(Y, X int) Point {
	return Point{Y: Y, X: X}
}

func (p Point) LogValue() slog.Value {
	return slog.StringValue(p.String())
}

func (p Point) String() string {
	return fmt.Sprintf("(%d,%d)", p.Y, p.X)
}

func (p Point) Equals(b Point) bool {
	return p.Y == b.Y && p.X == b.X
}

func (p Point) IsBound(b Bounds) bool {
	return b.Contains(p)
}

func (p Point) YX() (int, int) {
	return p.Y, p.X
}

func (p Point) Diff(b Point) Direction {
	return Direction{Y: b.Y - p.Y, X: b.X - p.X}
}

func (p Point) Up() Point {
	return Point{Y: p.Y - 1, X: p.X}
}

func (p Point) Right() Point {
	return Point{Y: p.Y, X: p.X + 1}
}

func (p Point) Down() Point {
	return Point{Y: p.Y + 1, X: p.X}
}

func (p Point) Left() Point {
	return Point{Y: p.Y, X: p.X - 1}
}

func (p Point) To(dir Direction) Point {
	return Point{Y: p.Y + dir.Y, X: p.X + dir.X}
}
