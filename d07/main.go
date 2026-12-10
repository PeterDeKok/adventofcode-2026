// Day 7 of Advent of Code 2026.
//
//	aoc run 7     build, check the samples, run your input
//	aoc test 7    go test with the confirmed samples
//	aoc submit 7  submit the latest answer (asks first)
package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
	"github.com/PeterDeKok/adventofcode-2026/lib/geo"
)

var zeroKey = [6]byte{}
var shovelKey = [6]byte([]byte("SHOVEL"))

func part1(lines []string) (string, error) {
	var (
		// Shared and short-lived
		ok bool

		// DFS variables
		key     [6]byte
		answers map[[6]byte]geo.Point
		pending map[[6]byte][4]string
		queue   [][6]byte

		// Process line
		y, x, pointI           int
		xSign                  byte
		answer1, answer2       geo.Point
		answerKey1, answerKey2 [6]byte
		diff, half             geo.Direction
		rest                   [4]string

		// Line parsing
		lineI, lineRestI int
		line             string
		lineC            byte
		lineKey          [6]byte
		lineTmp          []byte
	)

	answers = make(map[[6]byte]geo.Point, 800)
	pending = make(map[[6]byte][4]string, 800)
	queue = make([][6]byte, 1, 1600)
	queue[0] = shovelKey

	lineTmp = make([]byte, 0, 35)

	// DFS
	for len(queue) > 0 {
		key = queue[len(queue)-1]
		queue = queue[:len(queue)-1]

		if aoc.DebugTag {
			dbg.Log.Debug("processing queue", "key", string(key[:]))
		}

		if _, ok = answers[key]; ok {
			if aoc.DebugTag {
				// Yes it can, if 2 keys depend on a single key, it might be queued twice! (which is fine)
				dbg.Assert(!ok, "testing that this never happens! If it does my thinking was wrong and this block should stay!", "key", string(key[:]))
			}
			continue
		}

		if rest, ok = pending[key]; !ok {
			if aoc.DebugTag {
				dbg.Log.Debug("key not yet pending, pull more lines", "key", string(key[:]), "len(pending)", len(pending))
			}

			// We have not yet seen the line for this key, search for it
			for len(lines) > 0 {
				line = lines[0]
				lines = lines[1:]

				lineRestI, lineI = 0, 0
				lineKey[0], lineKey[1], lineKey[2], lineKey[3], lineKey[4], lineKey[5] = 0, 0, 0, 0, 0, 0
				rest = [4]string{}

				for ; lineI < len(line); lineI++ {
					lineC = line[lineI]
					if lineC == ' ' {
						break
					}
					if aoc.DebugTag {
						dbg.Assert(lineI < len(lineKey), "lineKey is too small", "lineKey", len(lineKey), "line", line, "lineI", lineI)
					}
					lineKey[lineI] = lineC
				}

				lineTmp = lineTmp[:0]
				for lineI += 4; lineI < len(line); lineI++ {
					lineC = line[lineI]
					if lineC == ' ' {
						rest[lineRestI] = string(lineTmp)
						lineTmp = lineTmp[:0]
						lineRestI++
						continue
					}

					lineTmp = append(lineTmp, lineC)
				}
				rest[lineRestI] = string(lineTmp)

				if aoc.DebugTag {
					dbg.Log.Debug("parsed line", "line", line, "linekey", string(lineKey[:]), "rest", fmt.Sprintf("%v", rest))
				}

				pending[lineKey] = rest
				if aoc.DebugTag {
					dbg.Log.Debug("marked pending", "key", string(lineKey[:]), "len(pending)", len(pending))
				}

				if lineKey == key {
					ok = true
					if aoc.DebugTag {
						dbg.Log.Debug("found key, pausing iterator", "key", string(key[:]))
					}
					break
				}
			}
		}

		if aoc.DebugTag {
			// If this assertion fails, the input is wrong (or more likely, a bug in the code...).
			dbg.Assert(ok, "key should be found", "key", string(key[:]))
		}

		// We have already seen the line, but not handled it.
		switch {
		case len(rest[2]) == 0 && len(rest[3]) == 0:
			// A is at 10606,13707
			if aoc.DebugTag {
				dbg.Log.Debug("checking key", "key", string(key[:]), "at", rest[0], "yx", rest[1])
				dbg.Assert(rest[0] == "at", "invalid input [at]", "key", string(key[:]), "at", rest[0], "yx", rest[1])
				dbg.Assert(regexp.MustCompile("^\\d+,\\d+$").MatchString(rest[1]), "invalid input [yx]", "key", string(key[:]), "at", rest[0], "yx", rest[1])
			}

			y, x, pointI = 0, 0, 0
			for ; pointI < len(rest[1]); pointI++ {
				if rest[1][pointI] == ',' {
					break
				}
				y = y*10 + int(rest[1][pointI]-'0')
			}
			for pointI++; pointI < len(rest[1]); pointI++ {
				x = x*10 + int(rest[1][pointI]-'0')
			}

			answers[key] = geo.P(y, x)
			if aoc.DebugTag {
				dbg.Log.Debug("answer set", "key", string(key[:]), "answer", answers[key])
			}
		case len(rest[3]) == 0:
			// B is +17,-161 from A

			// Early sanity checks
			if aoc.DebugTag {
				dbg.Log.Debug("checking key", "key", string(key[:]), "from", rest[1], "yx", rest[0], "dep", rest[2])
				dbg.Assert(regexp.MustCompile("^[-+]\\d+,[-+]\\d+$").MatchString(rest[0]), "invalid input [yx]", "key", string(key[:]), "from", rest[1], "yx", rest[0], "dep", rest[2])
				dbg.Assert(rest[1] == "from", "invalid input [from]", "key", string(key[:]), "from", rest[1], "yx", rest[0], "dep", rest[2])
				dbg.Assert(len(rest[2]) > 0, "invalid input [dep]: expected dep", "key", string(key[:]), "from", rest[1], "yx", rest[0], "dep", rest[2])
			}

			copy(answerKey1[:], zeroKey[:])
			copy(answerKey1[:], rest[2])

			// Check dependency
			answer1, ok = answers[answerKey1]
			if !ok {
				queue = append(queue, key, answerKey1)

				if aoc.DebugTag {
					dbg.Log.Debug("queued dependency", "key", rest[2], "for", key, "len(queue)", len(queue))
				}
				break
			}

			// Dependency is satisfied: Check raw input
			y, x, pointI = 0, 0, 1
			for ; pointI < len(rest[0]); pointI++ {
				if rest[0][pointI] == ',' {
					break
				}
				y = y*10 + int(rest[0][pointI]-'0')
			}
			if rest[0][0] == '-' {
				y = -y
			}
			pointI++
			xSign = rest[0][pointI]
			for pointI++; pointI < len(rest[0]); pointI++ {
				x = x*10 + int(rest[0][pointI]-'0')
			}
			if xSign == '-' {
				x = -x
			}

			// Dependency and input satisfied.
			answers[key] = answer1.To(geo.D(y, x))
			if aoc.DebugTag {
				dbg.Log.Debug("answer set", "key", string(key[:]), "answer", answers[key],
					"dep1", answer1,
					"answer = dep1 + (y, x)", fmt.Sprintf("= %s + %s", answer1, geo.D(y, x).StringValues()),
				)
			}
		default:
			// D is between E and B

			// Early sanity checks
			if aoc.DebugTag {
				dbg.Log.Debug("checking key", "key", string(key[:]), "between", rest[0], "and", rest[2], "dep1", rest[1], "dep2", rest[3])
				dbg.Assert(rest[0] == "between", "invalid input [between]", "key", string(key[:]), "between", rest[0], "and", rest[2], "dep1", rest[1], "dep2", rest[3])
				dbg.Assert(rest[2] == "and", "invalid input [and]", "key", string(key[:]), "between", rest[0], "and", rest[2], "dep1", rest[1], "dep2", rest[3])
				dbg.Assert(len(rest[1]) > 0, "invalid input [dep1]: expected dep1", "key", string(key[:]), "between", rest[0], "and", rest[2], "dep1", rest[1], "dep2", rest[3])
				dbg.Assert(len(rest[3]) > 0, "invalid input [dep2]: expected dep2", "key", string(key[:]), "between", rest[0], "and", rest[2], "dep1", rest[1], "dep2", rest[3])
			}

			copy(answerKey1[:], zeroKey[:])
			copy(answerKey1[:], rest[1])

			copy(answerKey2[:], zeroKey[:])
			copy(answerKey2[:], rest[3])

			// Check dependency
			answer1, ok = answers[answerKey1]
			if !ok {
				queue = append(queue, key, answerKey1)

				if aoc.DebugTag {
					dbg.Log.Debug("queued dependency", "key", rest[1], "for", key, "len(queue)", len(queue))
				}

				if answer2, ok = answers[answerKey2]; !ok {
					queue = append(queue, answerKey2)

					if aoc.DebugTag {
						dbg.Log.Debug("queued dependency", "key", rest[3], "for", key, "len(queue)", len(queue))
					}
				}

				break
			}

			if aoc.DebugTag {
				dbg.Assert(ok, "dependency answer found", "key", rest[1], "for", key, "answer", answer1)
			}

			if answer2, ok = answers[answerKey2]; !ok {
				queue = append(queue, key, answerKey2)

				if aoc.DebugTag {
					dbg.Log.Debug("queued dependency", "key", rest[3], "for", key, "len(queue)", len(queue))
				}

				break
			}

			if aoc.DebugTag {
				dbg.Assert(ok, "dependency answer found", "key", rest[3], "for", key, "answer", answer2)
			}

			diff = answer1.Diff(answer2)
			half = geo.D(diff.Y/2, diff.X/2)
			answers[key] = answer1.To(half)
			if aoc.DebugTag {
				dbg.Log.Debug("answer set", "key", string(key[:]), "answer", answers[key],
					"dep1", answer1, "dep2", answer2,
					"answer = dep1 + (dep2 - dep1)/2", fmt.Sprintf("= %s + %s/2 = %s + %s", answer1, diff.StringValues(), answer1, half.StringValues()))
			}
		}
	}

	answer1, ok = answers[shovelKey]
	if aoc.DebugTag {
		dbg.Assert(ok, "expected answer", "key", "SHOVEL")
	}

	return answer1.String()[1 : len(answer1.String())-1], nil
}

// solve returns the answer to one part for the whole puzzle input. Most
// answers are numbers; for one that is not (a word, "x,y"), return a string
// instead: main and the test print whatever solve returns. Return an error
// when the input is not what you expect.
func solve(part int, input string) (string, error) {
	lines := strings.Split(strings.TrimRight(input, "\n"), "\n")
	_ = lines

	switch part {
	case 1:
		return part1(lines)
	case 2:
		return "", errors.New("not solved yet") // TODO: part 2
	}
	return "", fmt.Errorf("no part %d", part)
}

func main() {
	if len(os.Args) != 3 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: d07 PART INPUT")
		os.Exit(2)
	}
	part, err := strconv.Atoi(os.Args[1])
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "part:", err)
		os.Exit(2)
	}
	start := time.Now()
	input, err := os.ReadFile(os.Args[2])
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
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
