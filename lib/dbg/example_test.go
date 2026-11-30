package dbg_test

import (
	"fmt"
	"os"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
)

// Log a value in debug and draw runs. The lines go to stderr as JSON, e.g.
//
//	{"time":"…","level":"DEBUG","msg":"step","n":3,"queue":17}
//
// In a speed run Log discards everything; the guard also skips computing
// the arguments, which matters in a hot loop.
func Example_log() {
	queue := []int{4, 8, 15, 16, 23, 42}
	for n := range 3 {
		queue = append(queue[1:], queue[0]*2)
		if aoc.Debugging() {
			dbg.Log.Debug("step", "n", n, "queue", len(queue))
		}
	}
	dbg.Log.Info("done", "front", queue[0])
}

// Assert checks an invariant in debug and draw runs and panics with the
// message and key/value pairs when it does not hold. In a speed run it does
// nothing, so it can stay in the solution.
func ExampleAssert() {
	grid := []string{"#..#", ".##.", "#..#"}
	count := 0
	for y, row := range grid {
		dbg.Assert(len(row) == len(grid[0]), "ragged grid", "row", y, "len", len(row))
		for _, c := range row {
			if c == '#' {
				count++
			}
		}
	}
	fmt.Println("walls:", count)
	// Output: walls: 6
}

// A failed assertion panics with the message and the values. AOC_MODE is set
// here so the example panics in every build; a speed run would carry on.
func ExampleAssert_failure() {
	defer func(old string) { _ = os.Setenv("AOC_MODE", old) }(os.Getenv("AOC_MODE"))
	_ = os.Setenv("AOC_MODE", "debug")

	defer func() { fmt.Println(recover()) }()
	x, maxX := 5, 4
	//goland:noinspection GoBoolExpressions
	dbg.Assert(x <= maxX, "in bounds", "x", x, "max", maxX)
	// Output: assertion failed: in bounds x=5 max=4
}
