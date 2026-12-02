// Day 2 of Advent of Code 2026.
//
//	aoc run 2     build, check the samples, run your input
//	aoc test 2    go test with the confirmed samples
//	aoc submit 2  submit the latest answer (asks first)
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

const waypoints = "roygbv"

var waypointMap = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

// solve returns the answer to one part for the whole puzzle input. Most
// answers are numbers; for one that is not (a word, "x,y"), return a string
// instead: main and the test print whatever solve returns. Return an error
// when the input is not what you expect.
func solve(part int, input string) (int, error) {
	lines := strings.Split(strings.TrimRight(input, "\n"), "\n")
	_ = lines

	switch part {
	case 1:
		prev := waypointMap['r']

		var acc int
		for i, c := range lines[0] {
			cur := waypointMap[c]

			var dist int
			if cur == prev {
				dist = len(waypoints)
			} else {
				dist = (len(waypoints) - prev + cur) % len(waypoints)
			}
			acc += dist

			if aoc.Debugging() {
				pretty := fmt.Sprintf("waypoint %c > %c = %d > %d = (%d - %d + %d) = %d", waypoints[prev], c, prev, cur, len(waypoints), cur, prev, dist)
				dbg.Log.Debug(pretty,
					"i", i,
					"cur", string(c),
					"curi", cur,
					"prev", string(waypoints[prev]),
					"previ", prev,
					"dist", dist,
					"acc", acc,
				)
			}

			prev = cur
		}
		return acc, nil
	case 2:
		cnt := make(map[rune]int)
		for _, c := range lines[0] {
			cnt[c]++
		}

		var acc int

		prev := waypointMap['r']
		for _, c := range "rvbgyo" {
			if cnt[c] == 0 {
				continue
			}
			if cnt[c] > 1 {
				acc += (cnt[c] - 1) * len(waypoints)
			}
			cur := waypointMap[c]
			if cur == prev {
				acc += len(waypoints)
			} else {
				acc += (len(waypoints) - prev + cur) % len(waypoints)
			}
			prev = cur
		}

		return acc, nil
	}
	return 0, fmt.Errorf("no part %d", part)
}

func main() {
	if len(os.Args) != 3 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: d02 PART INPUT")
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
