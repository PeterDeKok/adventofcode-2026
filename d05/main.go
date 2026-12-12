// Day 5 of Advent of Code 2026.
//
//	aoc run 5     build, check the samples, run your input
//	aoc test 5    go test with the confirmed samples
//	aoc submit 5  submit the latest answer (asks first)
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

func mathing(base int, btn string) int {
	// [9] [*9] [/2] [1->9] [oct] [bksp]
	switch {
	case btn[0] == 'o':
		// TODO Figure out a hack here...
		v, err := strconv.ParseInt(strconv.FormatInt(int64(base), 8), 10, 64)
		if err != nil {
			panic(fmt.Errorf("parsing failed %d -> %s. %w", base, btn, err))
		}
		return int(v)
	case btn[0] == 'b':
		return base / 10
	case btn[0] == '*':
		return base * int(btn[1]-'0')
	case btn[0] == '/':
		return base / int(btn[1]-'0')
	case len(btn) == 4:
		// TODO Figure out a hack here?
		v, err := strconv.ParseInt(strings.ReplaceAll(strconv.FormatInt(int64(base), 10), btn[0:1], btn[3:4]), 10, 64)
		if err != nil {
			panic(fmt.Errorf("parsing failed %d -> %s. %w", base, btn, err))
		}
		return int(v)
	default:
		return base*10 + int(btn[0]-'0')
	}
}

func processLine(l int, line string) int {
	btns := strings.Fields(line)
	for i, btn := range btns {
		btns[i] = btn[1 : len(btn)-1] // Strip [, ]
	}

	var acc, resultA, resultB, resultC int
	var btnA, btnB, btnC string
	seen := make(map[int]struct{})

	for _, btnA = range btns {
		resultA = mathing(0, btnA)
		if _, ok := seen[resultA]; !ok {
			acc += resultA
			seen[resultA] = struct{}{}
		}

		if aoc.DebugTag {
			dbg.Log.Debug("sequence", "line", l, "cnt", 1, "result", fmt.Sprintf("%6d", resultA), "buttons", btnA)
		}

		for _, btnB = range btns {
			resultB = mathing(resultA, btnB)
			if _, ok := seen[resultB]; !ok {
				acc += resultB
				seen[resultB] = struct{}{}
			}

			if aoc.DebugTag {
				dbg.Log.Debug("sequence", "line", l, "cnt", 2, "result", fmt.Sprintf("%6d", resultB), "buttons", btnA+" "+btnB)
			}
			for _, btnC = range btns {
				resultC = mathing(resultB, btnC)
				if _, ok := seen[resultC]; !ok {
					acc += resultC
					seen[resultC] = struct{}{}
					if aoc.DebugTag {
						dbg.Log.Debug("sequence found  ", "line", l, "cnt", 3, "result", fmt.Sprintf("%6d", resultC), "buttons", btnA+" "+btnB+" "+btnC)
					}
				} else if aoc.DebugTag {
					dbg.Log.Debug("sequence ignored", "line", l, "cnt", 3, "result", fmt.Sprintf("%6d", resultC), "buttons", btnA+" "+btnB+" "+btnC)
				}
			}
		}
	}

	return acc
}

func TraverseImplicitGraph(l int, buttons []Button, max int) int {
	var acc int
	seen := map[int]bool{0: true}
	stack := []int{0}

	for len(stack) > 0 {
		cookTime := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		for _, button := range buttons {
			newCookTime, ok := button.Op(cookTime)
			if !ok || newCookTime > max || seen[newCookTime] {
				if aoc.DebugTag {
					dbg.Log.Debug("traverse", "line", l, "action", "ignore", "button", button.Def, "cookTime", cookTime)
				}
				continue
			}

			if aoc.DebugTag {
				dbg.Log.Debug("traverse", "line", l, "action", "marked", "button", button.Def, "cookTime", cookTime)
			}
			acc += newCookTime
			seen[newCookTime] = true
			stack = append(stack, newCookTime)
		}
	}

	return acc
}

type Button struct {
	op  func(cookTime int) (int, bool)
	Def string
}

func (b Button) Op(cookTime int) (int, bool) {
	return b.op(cookTime)
}

func (b Button) String() string {
	return b.Def
}

func buttonToOp(btn string) Button {
	var op func(cookTime int) (int, bool)

	switch {
	case btn[0] == 'o':
		op = func(cookTime int) (int, bool) {
			// TODO Figure out a hack here...
			v, err := strconv.ParseInt(strconv.FormatInt(int64(cookTime), 8), 10, 64)
			if err != nil {
				return 0, false
			}
			return int(v), true
		}
	case btn[0] == 'b':
		op = func(cookTime int) (int, bool) {
			return cookTime / 10, true
		}
	case btn[0] == '*':
		op = func(cookTime int) (int, bool) {
			return cookTime * int(btn[1]-'0'), true
		}
	case btn[0] == '/':
		op = func(cookTime int) (int, bool) {
			return cookTime / int(btn[1]-'0'), true
		}
	case len(btn) == 4:
		op = func(cookTime int) (int, bool) {
			// TODO Figure out a hack here?
			v, err := strconv.ParseInt(strings.ReplaceAll(strconv.FormatInt(int64(cookTime), 10), btn[0:1], btn[3:4]), 10, 64)
			if err != nil {
				return 0, false
			}
			return int(v), true
		}
	default:
		op = func(cookTime int) (int, bool) {
			return cookTime*10 + int(btn[0]-'0'), true
		}
	}

	return Button{
		op:  op,
		Def: btn,
	}
}

func part1(lines []string) (int, error) {
	var acc int

	for l, line := range lines {
		acc += processLine(l, line)
	}

	return acc, nil
}

func part2(lines []string) (int, error) {
	var acc int

	for l, line := range lines {
		btns := strings.Fields(line)
		for i, btn := range btns {
			btns[i] = btn[1 : len(btn)-1] // Strip [, ]
		}

		btnOps := make([]Button, len(btns))
		for i, btn := range btns {
			btnOps[i] = buttonToOp(btn)
		}

		acc += TraverseImplicitGraph(l, btnOps, 9999)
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

// main is aoc's plumbing: keep it as the template has it. With
// timing = "harness" in aoc.toml, speed runs and benchmarks do not use this
// main at all: aoc builds the package with a main of its own that times
// only the solve call, exactly as below (the input is read and converted
// first, outside the timing). Changing what this main times changes
// nothing aoc records; aoc warns when main differs from the template.
func main() {
	if len(os.Args) != 3 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: d05 PART INPUT")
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
