// Day 4 of Advent of Code 2026.
//
//	aoc run 4     build, check the samples, run your input
//	aoc test 4    go test with the confirmed samples
//	aoc submit 4  submit the latest answer (asks first)
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
)

// "red (r), orange (o), yellow (y), green (g), blue (b), and violet (v)."
const legal = "roygbv?"

func matches(pattern, barcode rune) (match bool, patternWildcard bool, wildcardMatch rune) {
	if pattern == barcode || pattern == '?' {
		return true, pattern == '?', barcode
	}

	if barcode == '?' {
		return true, false, pattern
	}

	return false, false, 0
}

func matchSub(runes []rune, prefixLen int) bool {
	if !strings.ContainsRune(legal, runes[prefixLen-1]) {
		panic(fmt.Errorf("invalid character %c", runes[prefixLen-1]))
	}

	pattern := make([]rune, prefixLen)
	copy(pattern, runes[:])

	for i := 0; i < len(runes); i++ {
		// a	zxcvzxcv
		// ^ 	^
		// a	zxcvzxcv
		// ^ 	 ^
		// a	zxcvzxcv
		// ^ 	  ^

		// ab	zxcvzxcv
		// ^	^
		// ab	zxcvzxcv
		//  ^    ^
		// ab	zxcvzxcv
		// ^      ^

		match, patternWildcard, wildcardMatch := matches(pattern[i%prefixLen], runes[i])

		if patternWildcard {
			pattern[i%prefixLen] = wildcardMatch
		}

		if !match {
			return false
		}
	}

	return true
}

func processLines(l int, line string) int {
	runes := []rune(line)

	for i := 1; i <= len(runes); i++ {
		// a
		// ab
		// abc

		if match := matchSub(runes, i); match {
			if aoc.Debugging() {
				dbg.Log.Debug("match", "l", l, "prefixlen", i, "prefix", string(runes[:i]))
			}

			return i
		}
	}

	return 0
}

func part1(lines []string) (int, error) {
	var acc int

	for l, line := range lines {
		acc += processLines(l, line)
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
		return part1([]string{
			strings.Join(lines, ""),
		})
	}
	return 0, fmt.Errorf("no part %d", part)
}

func main() {
	if len(os.Args) != 3 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: d04 PART INPUT")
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
