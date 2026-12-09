package geo

import "github.com/PeterDeKok/adventofcode-2026/lib/calc"

func Manhattan(a, b Point) int {
	return calc.AbsInt(a.X-b.X) + calc.AbsInt(a.Y-b.Y)
}
