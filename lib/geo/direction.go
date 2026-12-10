package geo

import (
	"fmt"
	"log/slog"

	"github.com/PeterDeKok/adventofcode-2026/lib/calc"
	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

type Direction Point

func D(Y, X int) Direction {
	return Direction(P(Y, X))
}

func DyDx(a, b Point) Direction {
	return Direction{Y: b.Y - a.Y, X: b.X - a.X}
}

var _ slog.LogValuer = Direction{}
var _ draw.YXer = Point{}

func (d Direction) LogValue() slog.Value {
	return slog.StringValue(d.String())
}

func (d Direction) String() string {
	// ↖ ↑ ↗
	// ← • →
	// ↙ ↓ ↘
	switch {
	case d.Y < 0:
		switch {
		case d.X < 0:
			return "↖"
		case d.X == 0:
			return "↑"
		case d.X > 0:
			return "↗"
		}
	case d.Y == 0:
		switch {
		case d.X < 0:
			return "←"
		case d.X == 0:
			return "•"
		case d.X > 0:
			return "→"
		}
	case d.Y > 0:
		switch {
		case d.X < 0:
			return "↙"
		case d.X == 0:
			return "↓"
		case d.X > 0:
			return "↘"
		}
	}

	return "•"
}

func (d Direction) StringValues() string {
	return fmt.Sprintf("(%d,%d)", d.Y, d.X)
}

func (d Direction) Norm() Direction {
	var y, x int
	if d.Y != 0 {
		y = d.Y / calc.AbsInt(d.Y)
	}
	if d.X != 0 {
		x = d.X / calc.AbsInt(d.X)
	}
	return Direction{Y: y, X: x}
}

func (d Direction) NormDiff(b Direction) Direction {
	aNorm, bNorm := d.Norm(), b.Norm()
	return Direction{Y: bNorm.Y - aNorm.Y, X: bNorm.X - aNorm.X}
}

func (d Direction) Turn(direction int) Direction {
	// Direction +1
	// -1,  0 ->  0, +1
	//  0, +1 -> +1,  0
	// +1,  0 ->  0, -1
	//  0, -1 -> -1,  0
	// (y, x) -> (x, -y)

	// Direction -1
	// -1,  0 ->  0, -1
	//  0, +1 -> -1,  0
	// +1,  0 ->  0, +1
	//  0, -1 -> +1,  0
	// (y, x) -> (-x, y)

	if direction == 0 {
		return d
	}

	dd := d

	for ; direction >= 1; direction-- {
		dd = Direction{Y: dd.X, X: -dd.Y}
	}

	for ; direction <= -1; direction++ {
		dd = Direction{Y: -dd.X, X: dd.Y}
	}

	return dd
}

func (d Direction) TurnLeft() Direction {
	return d.Turn(-1)
}

func (d Direction) TurnRight() Direction {
	return d.Turn(1)
}

func (d Direction) Flip() Direction {
	return Direction{Y: -d.Y, X: -d.X}
}
