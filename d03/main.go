// Day 3 of Advent of Code 2026.
//
//	aoc run 3     build, check the samples, run your input
//	aoc test 3    go test with the confirmed samples
//	aoc submit 3  submit the latest answer (asks first)
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
	"github.com/PeterDeKok/adventofcode-2026/lib/geo"
)

type Grid [][]rune

func part1(lines []string) (int, error) {
	var frames *draw.FramesFile
	if aoc.Drawing() {
		frames = draw.Frames("grid")
		defer frames.Close()
	}

	grid := make(Grid, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}

	var acc int
	var m int

	for y := len(grid) - 1; y >= 1; y-- {
		for x := len(grid[y]) - 1; x >= 1; x-- {
			if grid[y][x] != '#' {
				continue
			}
			m = min(y, x)
			for i := 1; i <= m; i++ {
				if grid[y-i][x-i] == '#' && grid[y-i][x] == '#' && grid[y][x-i] == '#' {
					acc++
					if aoc.Debugging() {
						dbg.Log.Debug("found",
							"y", y, "x", x, "y2", y-i, "x2", x-i)
					}
					if aoc.Drawing() {
						printGrid(frames, grid, 'O', [2]int{y, x}, [2]int{y - i, x - i}, [2]int{y - i, x}, [2]int{y, x - i})
					}
				} else if aoc.Drawing() {
					printGrid(frames, grid, 'X', [2]int{y, x}, [2]int{y - i, x - i}, [2]int{y - i, x}, [2]int{y, x - i})
				}
			}
		}
	}

	return acc, nil
}

func part2TreesList(lines []string) (acc int, err error) {
	var frames *draw.FramesFile
	if aoc.Drawing() {
		frames = draw.Frames("grid")
		defer frames.Close()
	}

	bounds := geo.Bounds{Y1: 0, Y2: len(lines) - 1, X1: 0, X2: len(lines[0]) - 1}
	trees := make([]geo.Point, 0, 100)

	// a, b, c, and d are the 4 corners of the square, starting at the right bottom corner, counterclockwise.
	var a, b, c, d geo.Point
	var dy, dx int
	var tmp []geo.Point

	for y, line := range lines {
		for x, r := range line {
			if r != '#' {
				continue
			}

			if cap(trees) <= len(trees) {
				tmp = make([]geo.Point, len(trees), cap(trees)+100)
				copy(tmp[:], trees[:])
				trees = tmp
			}

			b = geo.P(y, x)
			trees = append(trees, b)

			if len(trees) < 2 {
				if aoc.Debugging() {
					dbg.Log.Debug("first tree (y,x)", "a", b) // Yeah... `a` is named `b` here...
				}
				continue
			}

			a = trees[0]

			if b.X <= a.X {
				if aoc.Debugging() {
					dbg.Log.Debug("out-of-range (y,x)", "a", a, "b", b) // Yeah... `a` is named `b` here...
				}
				continue
			}

			// Finish the square from the line (counter clock wise)
			dy, dx = a.Y-b.Y, a.X-b.X
			c.Y, c.X = b.Y+dx, b.X-dy
			d.Y, d.X = a.Y+dx, a.X-dy

			if !bounds.Contains(c) || !bounds.Contains(d) {
				if aoc.Debugging() {
					dbg.Log.Debug("out-of-bounds (y,x)", "a", a, "b", b, "c", c, "d", d)
				}
				continue
			}

			if lines[c.Y][c.X] != '#' || lines[d.Y][d.X] != '#' {
				if aoc.Debugging() {
					dbg.Log.Debug("not a square (y,x)", "a", a, "b", b, "c", c, "d", d)
				}
				continue
			}

			if aoc.Debugging() {
				dbg.Log.Debug("found (y,x)", "a", a, "b", b, "c", c, "d", d)
			}
			if aoc.Drawing() {
				frames.Frame(fmt.Sprintf("a=%s b=%s c=%s d=%s acc=%d", a, b, c, d, acc),
					lines,
					draw.Highlight("#c00", a, b, c, d),
					draw.Highlight("#00c", trees...),
					draw.Poly("#0c0", a, b, c, d),
					draw.Fade(5),
				)
			}

			acc++
		}
	}

	for ia := 1; ia < len(trees); ia++ {
		a = trees[ia]
		for ib := ia + 1; ib < len(trees); ib++ {
			b = trees[ib]

			if a.X >= b.X {
				continue
			}

			// Finish the square from the line (counter clock wise)
			dy, dx = a.Y-b.Y, a.X-b.X
			c.Y, c.X = b.Y+dx, b.X-dy
			d.Y, d.X = a.Y+dx, a.X-dy

			if !bounds.Contains(c) || !bounds.Contains(d) {
				if aoc.Debugging() {
					dbg.Log.Debug("out-of-bounds (y,x)", "a", a, "b", b, "c", c, "d", d)
				}
				continue
			}

			if lines[c.Y][c.X] != '#' || lines[d.Y][d.X] != '#' {
				if aoc.Debugging() {
					dbg.Log.Debug("not a square (y,x)", "a", a, "b", b, "c", c, "d", d)
				}
				continue
			}

			if aoc.Debugging() {
				dbg.Log.Debug("found (y,x)", "a", a, "b", b, "c", c, "d", d)
			}
			if aoc.Drawing() {
				frames.Frame(fmt.Sprintf("a=%s b=%s c=%s d=%s acc=%d", a, b, c, d, acc),
					lines,
					draw.Highlight("#c00", a, b, c, d),
					draw.Highlight("#00c", trees[:ia]...),
					draw.Poly("#0c0", a, b, c, d),
					draw.Fade(5),
				)
			}

			acc++
		}
	}

	return acc, nil
}

func part2(lines []string) (int, error) {
	var frames *draw.FramesFile
	if aoc.Drawing() {
		frames = draw.Frames("grid")
		defer frames.Close()
	}

	grid := make(Grid, len(lines))
	for i, line := range lines {
		grid[i] = []rune(line)
	}

	var acc int

	for y := len(grid) - 1; y >= 1; y-- {
		for x := len(grid[y]) - 1; x >= 1; x-- {
			if grid[y][x] != '#' {
				continue
			}

			for y2 := y - 1; y2 >= 0; y2-- {
				for x2 := x; x2 >= 0; x2-- {
					dy, dx := y-y2, x-x2
					y3, x3 := y2+dx, x2-dy
					y4, x4 := y+dx, x-dy

					// Bounds checks!
					if x3 < 0 || x3 >= len(grid[0]) || x4 < 0 || x4 >= len(grid[0]) || y3 < 0 || y3 >= len(grid) || y4 < 0 || y4 >= len(grid) {
						if aoc.Debugging() {
							dbg.Log.Debug("out-of-bounds", "y", y, "x", x, "y2", y2, "x2", x2, "y3", y3, "x3", x3, "y4", y4, "x4", x4, "dy", dy, "dx", dx)
						}
						continue
					}

					if grid[y2][x2] == '#' && grid[y3][x3] == '#' && grid[y4][x4] == '#' {
						acc++
						if aoc.Debugging() {
							dbg.Log.Debug("found", "y", y, "x", x, "y2", y2, "x2", x2, "y3", y3, "x3", x3, "y4", y4, "x4", x4, "dy", dy, "dx", dx)
						}
						if aoc.Drawing() {
							printGrid(frames, grid, 'O', [2]int{y, x}, [2]int{y2, x2}, [2]int{y3, x3}, [2]int{y4, x4})
						}
					} else {
						if aoc.Debugging() {
							dbg.Log.Debug("not found", "y", y, "x", x, "y2", y2, "x2", x2, "y3", y3, "x3", x3, "y4", y4, "x4", x4, "dy", dy, "dx", dx)
						}
						if aoc.Drawing() {
							printGrid(frames, grid, 'X', [2]int{y, x}, [2]int{y2, x2}, [2]int{y3, x3}, [2]int{y4, x4})
						}
					}
				}
			}
		}
	}

	return acc, nil
}

// solve returns the answer to one part for the whole puzzle input. Most
// answers are numbers; for one that is not (a word, "x,y"), return a string
// instead: main and the test print whatever solve returns. Return an error
// when the input is not what you expect.
func solve(part int, input string) (int, error) {
	lines := strings.Split(strings.TrimRight(input, "\n"), "\n")
	_ = lines

	switch part {
	case 1:
		return part1(lines)
	case 2:
		_ = part2 // Keep it from complaining static checks.
		return part2TreesList(lines)
	}
	return 0, fmt.Errorf("no part %d", part)
}

// main is aoc's plumbing: keep it as the template has it. With
// timing = "harness" in aoc.toml, speed runs and benchmarks do not use this
// main at all: aoc builds the package with a main of its own that times
// only the solve call, exactly as below (the input is read and converted
// first, outside the timing). Changing what this main times changes
// nothing aoc records; aoc warns when main differs from the template.
func main() {
	if len(os.Args) != 3 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: d03 PART INPUT")
		os.Exit(2)
	}
	part, err := strconv.Atoi(os.Args[1])
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "part:", err)
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[2])
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	input := string(raw)
	start := time.Now()
	answer, err := solve(part, input)
	// Optional: lets the runner separate algorithm time from process startup.
	_, _ = fmt.Fprintf(os.Stderr, "{\"aoc_timing_ns\": %d}\n", time.Since(start).Nanoseconds())
	if err != nil {
		// Shown by aoc as the run's reason (exit status 3: the solution said no).
		_, _ = fmt.Fprintf(os.Stderr, "part %d: %v\n", part, err)
		os.Exit(3)
	}
	// The answer is the one write that matters: if it fails, say so by exit status.
	if _, err := fmt.Println(answer); err != nil {
		os.Exit(1)
	}
}

func printGrid(frames *draw.FramesFile, grid Grid, char rune, highlights ...[2]int) {
	cGrid := make(Grid, len(grid))
	for y, row := range grid {
		cGrid[y] = make([]rune, len(row))
		copy(cGrid[y], row)
	}

	for _, highlight := range highlights {
		if highlight[0] >= 0 && highlight[0] < len(cGrid) && highlight[1] >= 0 && highlight[1] < len(cGrid[highlight[0]]) {
			cGrid[highlight[0]][highlight[1]] = char
		}
	}

	lines := make([]string, len(grid))
	for y, row := range grid {
		lines[y] = string(row)
	}

	frames.Frame("grid", lines)
}
