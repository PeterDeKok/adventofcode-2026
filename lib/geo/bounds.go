package geo

import "fmt"

type Bounds struct {
	Y1, Y2, X1, X2 int
}

func (b Bounds) String() string {
	return fmt.Sprintf("(%d, %d) -> (%d, %d)", b.X1, b.Y1, b.X2, b.Y2)
}

func (b Bounds) Contains(p Point) bool {
	return p.Y >= min(b.Y1, b.Y2) && p.Y <= max(b.Y1, b.Y2) && p.X >= min(b.X1, b.X2) && p.X <= max(b.X1, b.X2)
}
