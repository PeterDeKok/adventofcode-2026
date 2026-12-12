// Day 4 of Advent of Code 2026.
//
//	aoc run 4     build, check the samples, run your input
//	aoc test 4    go test with the confirmed samples
//	aoc submit 4  submit the latest answer (asks first)
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
)

func processLine(l int, line string) int {
	runes := []rune(line)
	patternBuf := make([]rune, 100)

	var lPrefix, i int
	var pattern []rune
	var match bool

	for lPrefix = 1; lPrefix <= len(runes); lPrefix++ {
		// a
		// ab
		// abc

		if len(patternBuf) < lPrefix {
			patternBuf = append(patternBuf, make([]rune, 100)...)
		}
		pattern = patternBuf[:lPrefix]
		copy(pattern, runes[:])

		for i = range runes {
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

			if pattern[i%lPrefix] == '?' {
				pattern[i%lPrefix] = runes[i]
				match = true
			} else {
				match = pattern[i%lPrefix] == runes[i] || runes[i] == '?'
			}

			if !match {
				if aoc.DebugTag {
					dbg.Log.Debug("no-match", "l", l, "l-prefix", lPrefix, "prefix", string(runes[:lPrefix]))
				}

				break
			}
		}

		if match {
			if aoc.DebugTag {
				dbg.Log.Debug("match", "l", l, "l-prefix", lPrefix, "prefix", string(runes[:lPrefix]))
			}

			return lPrefix
		}
	}

	return 0
}

func part1(lines []string) (int, error) {
	var acc int

	for l, line := range lines {
		acc += processLine(l, line)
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
		return processLine(0, strings.ReplaceAll(input, "\n", "")), nil
	}

	return 0, errors.New("no part " + strconv.Itoa(part))
}

// main is aoc's plumbing: keep it as the template has it. With
// timing = "harness" in aoc.toml, speed runs and benchmarks do not use this
// main at all: aoc builds the package with a main of its own that times
// only the solve call, exactly as below (the input is read and converted
// first, outside the timing). Changing what this main times changes
// nothing aoc records; aoc warns when main differs from the template.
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
