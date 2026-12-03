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
		return part2(lines)
	}
	return 0, fmt.Errorf("no part %d", part)
}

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
	input, err := os.ReadFile(os.Args[2])
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	start := time.Now()
	answer, err := solve(part, string(input))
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
