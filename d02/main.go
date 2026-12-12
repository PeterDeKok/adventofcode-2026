// Day 2 of Advent of Code 2026.
//
//	aoc run 2     build, check the samples, run your input
//	aoc test 2    go test with the confirmed samples
//	aoc submit 2  submit the latest answer (asks first)
package main

import (
	"fmt"
	"os"
	"slices"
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
		// Waypoints: roygbv

		// [r]vrvbvg -> [r]rvvvbg
		// 656655
		// len(6)*count(waypoints=6) - count(waypoints=6) + r(1) - count(unseenfromback=oy=2)

		seen := make(map[rune]struct{}, 6)
		for _, c := range lines[0] {
			seen[c] = struct{}{}
		}

		if aoc.DebugTag {
			chars := make([]rune, 0, len(waypoints))

			if _, ok := seen['r']; ok {
				chars = append(chars, 'r')
			}
			for _, c := range slices.Backward([]rune(waypoints)[1:]) {
				if _, ok := seen[c]; ok {
					chars = append(chars, c)
				}
			}
			waypointsInLargestStepOrder := []rune(waypoints)[1:]
			slices.Reverse(waypointsInLargestStepOrder)
			waypointsInLargestStepOrder = append([]rune(waypoints)[:1], waypointsInLargestStepOrder...)
			dbg.Log.Debug("seen", "chars", string(chars), "all-waypoints", string(waypointsInLargestStepOrder))
		}

		acc := len(lines[0])*len(waypoints) - len(waypoints)

		if aoc.DebugTag {
			dbg.Log.Debug("generic acc", "acc", acc,
				"len(line)*len(waypoints) - len(waypoints)", fmt.Sprintf("len(%d)*len(%d) - len(%d)", len(lines[0]), len(waypoints), len(waypoints)))
		}

		if _, ok := seen['r']; ok {
			acc++
			if aoc.DebugTag {
				dbg.Log.Debug("adjust for having reds", "acc", acc, "c", "r")
			}
		}

		for _, c := range []rune(waypoints)[1:] {
			// Fix the generic math that subtracts for each 'jump' to the next char.
			// A missing waypoint in the middle does not affect the distance,
			// a missing waypoint at the end does.
			if _, ok := seen[c]; !ok {
				acc++
				if aoc.DebugTag {
					dbg.Log.Debug("check ending: adjust for missing chars", "acc", acc, "c", string(c))
				}
			} else {
				if aoc.DebugTag {
					dbg.Log.Debug("check ending: done", "acc", acc, "c", string(c))
				}
				break
			}
		}

		return acc, nil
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
		_, _ = fmt.Fprintln(os.Stderr, "usage: d02 PART INPUT")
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
