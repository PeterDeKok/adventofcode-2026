package aoc_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
)

// Pick behaviour by the run's mode. The runner sets AOC_MODE; it is set here
// only so the example prints the same in every build.
func ExampleMode() {
	defer func(old string) { _ = os.Setenv("AOC_MODE", old) }(os.Getenv("AOC_MODE"))
	_ = os.Setenv("AOC_MODE", "debug")

	switch aoc.Mode() {
	case aoc.Speed:
		fmt.Println("just the answer")
	case aoc.Debug:
		fmt.Println("answer, plus checks and logs")
	case aoc.Draw:
		fmt.Println("answer, plus drawings")
	}
	fmt.Println("mode:", aoc.Mode())
	// Output:
	// answer, plus checks and logs
	// mode: debug
}

// Guard costly checks with Debugging: in a speed build the block is left
// out of the binary. In a hot or small function, guard with aoc.DebugTag
// instead; Debugging explains why.
func ExampleDebugging() {
	crates := []int{3, 1, 4, 1, 5, 9, 2, 6}
	total := 0
	for _, c := range crates {
		total += c
	}

	if aoc.Debugging() {
		// A slow second opinion, only in debug and draw builds.
		check := 0
		for _, crate := range slices.Backward(crates) {
			check += crate
		}
		if check != total {
			panic("sums disagree")
		}
	}

	fmt.Println("total:", total)
	// Output: total: 31
}

// Guard work that only feeds a drawing with Drawing, so speed and debug
// builds do not even build the rows. (The draw package has the full
// animation loop.)
func ExampleDrawing() {
	lit := map[[2]int]bool{{0, 0}: true, {1, 2}: true, {3, 1}: true}

	if aoc.Drawing() {
		rows := make([]string, 3)
		for y := range rows {
			var b strings.Builder
			for x := range 4 {
				if lit[[2]int{x, y}] {
					b.WriteByte('#')
				} else {
					b.WriteByte('.')
				}
			}
			rows[y] = b.String()
		}
		_ = rows // hand them to draw.Frames(...).Frame
	}

	fmt.Println("lit:", len(lit))
	// Output: lit: 3
}

// Write extra files next to the run only when the runner gave it a folder;
// benchmarks and runs by hand have none.
func ExampleOutDir() {
	if dir := aoc.OutDir(); dir != "" {
		report := "visited 42 rooms\n"
		_ = os.WriteFile(filepath.Join(dir, "rooms.txt"), []byte(report), 0o644)
	}
}

// Use the real puzzle's constant as the default, and give the sample the
// example's in its params (steps = 6). A run on your input has no params,
// so it gets 64. Read the param once, before the loop.
func ExampleParam() {
	steps := aoc.Param("steps", 64)

	reached := 1
	for range steps {
		reached += 2
	}
	fmt.Println("reached:", reached)
}

// A param that is not one number ("11,7"): read it as a string and parse it.
func ExampleParamString() {
	w, h, _ := strings.Cut(aoc.ParamString("size", "101,103"), ",")
	fmt.Println("grid:", w, "by", h)
}

// Tell a sample run from one on your input, e.g. to print more about a
// small example.
func ExampleSample() {
	if aoc.Sample() {
		fmt.Println("a sample: small enough to print the whole grid")
	}
}
