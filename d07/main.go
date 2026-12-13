// Day 7 of Advent of Code 2026.
//
//	aoc run 7     build, check the samples, run your input
//	aoc test 7    go test with the confirmed samples
//	aoc submit 7  submit the latest answer (asks first)
package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/calc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
	"github.com/PeterDeKok/adventofcode-2026/lib/geo"
)

// part1 is highly optimised for the sample and real input.
// It aims to minimise allocations, heap escapes, and conversions.
func part1(lines []string) (string, error) {
	// Constants
	var (
		zeroKey   = [6]byte{}
		shovelKey = [6]byte([]byte("SHOVEL"))
	)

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
					dbg.Log.Debug("parsed line", "line", line, "line-key", string(lineKey[:]), "rest", fmt.Sprintf("%v", rest))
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

			if answer2, ok = answers[answerKey2]; !ok {
				queue = append(queue, key, answerKey2)

				if aoc.DebugTag {
					dbg.Log.Debug("queued dependency", "key", rest[3], "for", key, "len(queue)", len(queue))
				}

				break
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

func splitNumbers(val string) (int, int, error) {
	y, x, ok := strings.Cut(val, ",")
	if !ok || len(y) == 0 || len(x) == 0 {
		return 0, 0, fmt.Errorf("invalid input part val=%s", val)
	}

	yNeg, xNeg := false, false

	if y[0] == '-' {
		yNeg = true
		y = y[1:]
	} else if y[0] == '+' {
		y = y[1:]
	}
	if x[0] == '-' {
		xNeg = true
		x = x[1:]
	} else if x[0] == '+' {
		x = x[1:]
	}

	if len(y) == 0 || len(x) == 0 {
		return 0, 0, fmt.Errorf("invalid input part val=%s", val)
	}

	yi, err := strconv.Atoi(y)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid input part val[0]=%s", y)
	}
	xi, err := strconv.Atoi(x)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid input part val[1]=%s", x)
	}

	if yNeg {
		yi = -yi
	}
	if xNeg {
		xi = -xi
	}

	return yi, xi, nil
}

func parsePoint(val string) (geo.Point, error) {
	y, x, err := splitNumbers(val)
	if err != nil {
		return geo.P(0, 0), err
	}

	return geo.P(y, x), nil
}

func mustParsePoint(val string) geo.Point {
	p, err := parsePoint(val)
	if err != nil {
		panic(err)
	}

	return p
}

type Equation struct {
	Coef  map[string]int
	Value geo.Point
	Pivot int
}

var _ slog.LogValuer = (*Equation)(nil)

func (e *Equation) String() string {
	if e == nil {
		return "<nil>"
	}

	cs := make([]string, 0, len(e.Coef))

	for key, val := range e.Coef {
		cs = append(cs, fmt.Sprintf("%d*%6s", val, key))
	}

	return fmt.Sprintf("[ %s | %s ]", strings.Join(cs, " | "), e.Value)
}

func (e *Equation) LogValue() slog.Value {
	return slog.StringValue(e.String())
}

func (e *Equation) Normalize() {
	g := 0
	for _, v := range e.Coef {
		g = calc.Gcd(g, calc.AbsInt(v))
	}
	g = calc.Gcd(g, calc.AbsInt(e.Value.Y))
	g = calc.Gcd(g, calc.AbsInt(e.Value.X))
	if g <= 1 {
		return
	}
	for k := range e.Coef {
		e.Coef[k] /= g
	}
	e.Value.Y /= g
	e.Value.X /= g
}

type CoefMap map[string][]*Equation

func (cm *CoefMap) Get(key string) []*Equation {
	if cm == nil {
		panic("nil coef map")
	}

	return (*cm)[key]
}

func (cm *CoefMap) GetWithoutHigherPivot(key string, i int) []*Equation {
	if cm == nil {
		panic("nil coef map")
	}

	c := cm.Get(key)

	filtered := make([]*Equation, 0, len(c))

	for _, eq := range c {
		if eq.Pivot > i {
			continue
		}

		filtered = append(filtered, eq)
	}

	return filtered
}

func (cm *CoefMap) Add(eq *Equation) {
	if cm == nil {
		panic("nil coef map")
	}

	for key := range eq.Coef {
		if _, ok := (*cm)[key]; !ok {
			(*cm)[key] = make([]*Equation, 0, 2)
		}

		(*cm)[key] = append((*cm)[key], eq)
	}
}

func (cm *CoefMap) AddEquationTo(key string, eq *Equation) {
	if cm == nil {
		panic("nil coef map")
	}

	if _, ok := (*cm)[key]; !ok {
		(*cm)[key] = make([]*Equation, 0, 2)
	}

	(*cm)[key] = append((*cm)[key], eq)
}

func (cm *CoefMap) RemoveEquationFrom(key string, eq *Equation) {
	if cm == nil {
		panic("nil coef map")
	}

	c := (*cm)[key]
	for j, eq2 := range slices.Backward(c) {
		if eq == eq2 {
			(*cm)[key] = slices.Delete(c, j, j+1)
			return
		}
	}
}

func (cm *CoefMap) Keys() []string {
	keys := make([]string, 0, len(*cm)+1) // +1 for X
	for key := range *cm {
		keys = append(keys, key)
	}

	return keys
}

func (cm *CoefMap) KeysSorted() []string {
	keys := cm.Keys()
	sort.Strings(keys)

	return keys
}

func part2Gaussian(lines []string) (string, error) {
	coefMap := make(CoefMap, 1000)

	var i int
	var eq *Equation

	for _, line := range lines {
		parts := strings.Fields(line)
		key := parts[0]
		if aoc.DebugTag {
			dbg.Assert(len(parts) >= 4, "line should have at least 4 fields", "line", line, "key", key)
			dbg.Assert(parts[1] == "is", "line field 2 should be 'is'", "line", line, "key", key)
		}
		parts = parts[2:]

		// A is at 10606,13707
		// B is +17,-161 from A
		// D is between E and B
		switch {
		case parts[0] == "at":
			// A is at 10606,13707
			// A = {10606, 13707}

			if aoc.DebugTag {
				dbg.Assert(len(parts) == 2, "[at] line should have 4 fields", "line", line, "key", key)
				dbg.Assert(regexp.MustCompile("^\\d+,\\d+$").MatchString(parts[1]), "[at] line field 4 should be \\d,\\d", "line", line, "key", key)
			}

			eq = new(Equation{Coef: map[string]int{
				key: 1, // e.g.: A
			}, Value: mustParsePoint(parts[1])})
		case parts[0] == "between":
			// D is between E and B
			// D = E + (B-E)/2 = E + B/2 - E/2 = E/2 + B/2
			// D - E/2 - B/2 = {0, 0}
			// 2D - E - B = {0, 0}

			if aoc.DebugTag {
				dbg.Assert(len(parts) == 4, "[between] line should have 6 fields", "line", line, "key", key)
				dbg.Assert(len(parts[1]) > 0, "[between] line field 4 should be present", "line", line, "key", key)
				dbg.Assert(parts[2] == "and", "[between] line field 5 should be 'and'", "line", line, "key", key)
				dbg.Assert(len(parts[3]) > 0, "[between] line field 6 should be present", "line", line, "key", key)
			}

			eq = new(Equation{Coef: map[string]int{
				key:      2,  // e.g.: D
				parts[1]: -1, // e.g.: E
				parts[3]: -1, // e.g.: B
			}, Value: geo.P(0, 0)})
		case parts[1] == "from":
			// B is +17,-161 from A
			// B = A + {+17,-161}
			// B - A = {+17,-161}

			if aoc.DebugTag {
				dbg.Assert(len(parts) == 3, "[from] line should have 5 fields", "line", line, "key", key)
				dbg.Assert(regexp.MustCompile("^[+-]\\d+,[+-]\\d+$").MatchString(parts[0]), "[from] line field 4 should be [+-]\\d+,[+-]\\d+", "line", line, "key", key)
				dbg.Assert(len(parts[2]) > 0, "[from] line field 5 should be present", "line", line, "key", key)
			}

			eq = new(Equation{Coef: map[string]int{
				key:      1,  // B
				parts[2]: -1, // A
			}, Value: mustParsePoint(parts[0])})
		default:
			if aoc.DebugTag {
				dbg.Log.Error("[unknown] unknown line type", "line", line, "key", key)
			}
			return "", fmt.Errorf("unknown line type line=%s key=%s", line, key)
		}

		coefMap.Add(eq)

		if aoc.DebugTag {
			dbg.Log.Debug("equation added to linear system", "key", key, "eq", eq)
		}
	}

	keys := coefMap.KeysSorted()
	for i, key := range keys {
		if key == "X" {
			keys = slices.Delete(keys, i, i+1)
			break
		}
	}
	keys = append(keys, "X")

	for i := 0; i < len(keys); {
		key := keys[i]
		i++
		pivot := len(keys) - i + 1

		c := coefMap.GetWithoutHigherPivot(key, pivot)
		if aoc.DebugTag {
			dbg.Log.Debug("coef map", "key", key, "i", i, "len(c)", len(c))
		}

		if len(c) <= 0 {
			continue
		}

		c0 := c[0]
		c0.Pivot = pivot
		b := c0.Coef[key]

		if aoc.DebugTag {
			dbg.Log.Debug("coef eliminate base", "key", key, "j", 0, "c0", c0)
		}

		for j, cn := range c[1:] {
			t := cn.Coef[key]

			if aoc.DebugTag {
				dbg.Log.Debug("coef eliminate target start", "key", key, "j", j, "cn", cn, "t", t, "b", b)
			}
			// a					b
			// ---					---
			// 2					1
			// 6					9
			// 6  - (6/2) * 2		9 - (6/2)*1
			// ---					---
			// vn - (b/a) * v0

			// cn = b*cn - t*c0
			for ck, cv := range cn.Coef {
				cn.Coef[ck] = b * cv
			}

			cn.Value.Y *= b
			cn.Value.X *= b

			for ck, bv := range c0.Coef {
				_, had := cn.Coef[ck]
				cn.Coef[ck] -= t * bv
				switch {
				case cn.Coef[ck] == 0:
					delete(cn.Coef, ck)
					coefMap.RemoveEquationFrom(ck, cn)
				case !had:
					coefMap.AddEquationTo(ck, cn)
				}
			}
			cn.Value.Y -= t * c0.Value.Y
			cn.Value.X -= t * c0.Value.X

			cn.Normalize()

			if aoc.DebugTag {
				dbg.Log.Debug("coef eliminate target done", "key", key, "j", j, "cn", cn, "t", t, "b", b)
			}
		}
	}

	xCoef := coefMap.Get("X")

	// exactly one row has X's pivot, and that row contains only X. The answer is that row's Value / Coef["X"].
	if aoc.DebugTag {
		dbg.Assert(len(xCoef) > 0, "should have (at least) one equation with an X coefficient", "len(xCoef)", len(xCoef))
	}

	for i, eq = range xCoef {
		if aoc.DebugTag {
			dbg.Log.Debug("coef X", "key", "X", "i", i, "eq", eq)
		}

		if len(eq.Coef) == 1 {
			return strings.Trim(geo.P(eq.Value.Y/eq.Coef["X"], eq.Value.X/eq.Coef["X"]).String(), "()"), nil
		}
	}

	return "", errors.New("no singular X result")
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
		return part2Gaussian(lines)
	}
	return "", fmt.Errorf("no part %d", part)
}

// main is aoc's plumbing: keep it as the template has it. With
// timing = "harness" in aoc.toml, speed runs and benchmarks do not use this
// main at all: aoc builds the package with a main of its own that times
// only the solve call, exactly as below (the input is read and converted
// first, outside the timing). Changing what this main times changes
// nothing aoc records; aoc warns when main differs from the template.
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
