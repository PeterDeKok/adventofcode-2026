package geo

import (
	"fmt"
	"log/slog"

	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

type Point struct {
	Y, X int
}

var _ slog.LogValuer = Point{}
var _ draw.YXer

func (p Point) LogValue() slog.Value {
	return slog.StringValue(p.String())
}

func (p Point) String() string {
	return fmt.Sprintf("(%d,%d)", p.Y, p.X)
}

func (p Point) IsBound(b Bounds) bool {
	return b.Contains(p)
}

func (p Point) YX() (int, int) {
	return p.Y, p.X
}
