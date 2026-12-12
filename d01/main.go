// Day 1 of Advent of Code 2026.
//
//	aoc run 1     build, check the samples, run your input
//	aoc test 1    go test with the confirmed samples
//	aoc submit 1  submit the latest answer (asks first)
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

const TopN = 3
const BottomN = 3

var palette = map[rune]string{
	'#': "#0c0",
	'0': "#8888",
	'1': "#8888",
	'2': "#8888",
	'3': "#8888",
	'4': "#8888",
	'5': "#8888",
	'6': "#8888",
	'7': "#8888",
	'8': "#8888",
	'9': "#8888",
}

func grow[T any](sl []T, num int) []T {
	if len(sl) <= num {
		n := make([]T, num)
		copy(n[:], sl[:])
		return n
	}
	return sl
}

func drawFrames(frames *draw.FramesFile, sums []int, step int) {
	if frames == nil {
		return
	}

	lines := make([]string, 0, len(sums))
	var maxLen int
	for i, sum := range sums {
		line := fmt.Sprintf("%4d %s", i, strings.Repeat("#", sum))
		lines = append(lines, line)
		maxLen = max(maxLen, len(line))
	}

	columns := math.Ceil(math.Sqrt(float64(len(lines)*maxLen)) / float64(maxLen))
	rows := int(math.Ceil(float64(len(lines)) / columns))

	for i, line := range lines {
		if i < rows {
			lines[i] = ""
		}
		lines[i%rows] += fmt.Sprintf("%-*s ", maxLen, line)
	}

	frames.Frame(fmt.Sprintf("step %d", step), lines[:rows])
}

// solve returns the answer to one part for the whole puzzle input. Most
// answers are numbers; for one that is not (a word, "x,y"), return a string
// instead: main and the test print whatever solve returns. Return an error
// when the input is not what you expect.
func solve(part int, input string) (int, error) {
	lines := strings.Split(strings.TrimRight(input, "\n"), "\n")
	_ = lines

	var frames *draw.FramesFile
	if aoc.Drawing() {
		frames = draw.Frames("part1")
		defer frames.Close()
		frames.Palette(palette)
	}

	sums := make([]int, 10)
	for l, line := range lines {
		if line == "" {
			continue
		}

		num, err := strconv.Atoi(line)
		if err != nil {
			return 0, err
		}

		sums = grow(sums, num+1)

		if aoc.Debugging() {
			dbg.Log.Debug("slice", "len", len(sums), "num", num)
		}

		sums[num]++

		if aoc.Drawing() {
			drawFrames(frames, sums, l)
		}
	}

	switch part {
	case 1:
		top := make([][2]int, TopN)

		for num, sum := range sums {
			for i := range TopN {
				if sum > top[i][1] {
					copy(top[i+1:], top[i:])
					top[i] = [2]int{num, sum}
					break
				}
			}
		}

		return top[0][0] * top[1][0] * top[2][0], nil
	case 2:
		bottom := make([][2]int, BottomN)
		for i := range BottomN {
			bottom[i] = [2]int{0, math.MaxInt}
		}

		for num, sum := range sums {
			if sum <= 0 {
				continue
			}

			for i := range TopN {
				if sum < bottom[i][1] {
					copy(bottom[i+1:], bottom[i:])
					bottom[i] = [2]int{num, sum}
					break
				}
			}
		}

		return bottom[0][0] * bottom[1][0] * bottom[2][0], nil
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
		_, _ = fmt.Fprintln(os.Stderr, "usage: d01 PART INPUT")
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
