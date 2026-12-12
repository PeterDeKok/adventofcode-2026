// Day 6 of Advent of Code 2026.
//
//	aoc run 6     build, check the samples, run your input
//	aoc test 6    go test with the confirmed samples
//	aoc submit 6  submit the latest answer (asks first)
package main

import (
	"errors"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/calc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
	"github.com/PeterDeKok/adventofcode-2026/lib/geo"
	"github.com/PeterDeKok/adventofcode-2026/lib/mtrx"
)

var p1 = geo.P(aoc.Param("y1", 47), aoc.Param("x1", 30))
var p2 = geo.P(aoc.Param("y2", 29), aoc.Param("x2", 59))
var p3 = geo.P(aoc.Param("y3", 56), aoc.Param("x3", 35))
var tl = aoc.ParamString("target", "2026")

var (
	cornerType  = "corner"
	edgeType    = "edge"
	centerType  = "center"
	unknownType = "unknown"
)

const LightCntEst = 1682

func part1(lines []string) (string, error) {
	var frame *draw.FramesFile
	if aoc.DrawTag {
		frame = draw.Frames("net")
		defer frame.Close()
		frame.Heat(draw.Gray)
	}

	net := NewP1Net(nil)

	for _, line := range lines {
		net.ParseLine(line)
	}

	if aoc.DebugTag {
		if err := net.AssertGroups(); err != nil {
			return "", err
		}
	}

	var start *P1Light
	for _, light := range net.Grouped[2] {
		start = light
		break
	}

	if start == nil {
		return "", errors.New("no start corner found")
	}

	edgeLights := []*P1Light{start}

	for _, light := range start.Wires {
		edgeLights = append(edgeLights, light)
		break
	}

	for i := 2; i > 0; i++ {
		for _, light := range edgeLights[i-1].Wires {
			if light == edgeLights[i-2] {
				// Loopback; nope
				continue
			}

			if len(light.Wires) == 2 {
				// Corner found. done.
				edgeLights = append(edgeLights, light)
				i = -1
				break
			}

			if len(light.Wires) != 3 {
				// Nothing found, try again.
				continue
			}

			// Edge found, append.
			edgeLights = append(edgeLights, light)
		}
	}

	// X%%%%---X
	// |...%...|
	// |...C...|
	// |.......|
	// X-------X
	//
	// Walking from a corner to the center means:
	// c/4 steps + 1
	//
	// 3 + 7 + 3 + 7 = 20 = len(grouped[3])
	// 20 / 4 = 5
	// 1.5 + 3.5 = 5
	// 2x + 4y = 5+1 = 6

	centerEdge := edgeLights[len(edgeLights)/2]
	stepsToCenter := len(net.Grouped[3])/4 + 1

	if aoc.Debugging() {
		edgeIds := make([]string, 0, len(edgeLights))
		for _, light := range edgeLights {
			edgeIds = append(edgeIds, light.Id)
		}

		dbg.Log.Debug("stats",
			"l-lights", len(net.Lights),
			"l-edge", len(edgeLights),
			"edge", strings.Join(edgeIds, " | "),
			"center", centerEdge.Id,
			"steps-to-center", stepsToCenter,
		)
	}

	var grid [][]int

	if aoc.DrawTag {
		grid = append(grid, make([]int, 0, len(edgeLights)))
		for _, light := range edgeLights {
			grid[0] = append(grid[0], calc.MustInt(light.Id))
		}
		frame.HeatInts("pre", grid)
	}

	seen := map[*P1Light]bool{
		centerEdge:                      true,
		edgeLights[len(edgeLights)/2-1]: true,
		edgeLights[len(edgeLights)/2+1]: true,
	}
	cur := centerEdge
	for i := len(edgeLights) / 2; i < stepsToCenter; i++ {
		for _, light := range cur.Wires {
			if seen[light] {
				continue
			}
			seen[light] = true

			allOpen := true
			for _, secondary := range light.Wires {
				if secondary == cur {
					continue
				}

				if seen[secondary] {
					allOpen = false
				}
			}
			if !allOpen {
				continue
			}

			cur = light
			// Do not break, we want all of the non-matched in the seen map.

			if aoc.DrawTag {
				row := make([]int, len(edgeLights))
				row[len(edgeLights)/2] = calc.MustInt(light.Id)
				grid = append(grid, row)
				frame.HeatInts("pre", grid)
			}
		}
	}

	return cur.Id, nil

	// Extra sample:

	// 4--9--2--13-21
	// |  |  |  |  |
	// 1--6--5--16-18
	// |  |  |  |  |
	// 3--8--7--14-24
	// |  |  |  |  |
	// 10-12-11-15-25
	// |  |  |  |  |
	// 17-20-22-23-19

	// 7-8,14
	// 6-9,8
	// 1-4,6
	// 5-7,6,2,16
	// 9-2,4
	// 3-1
	// 8-3,12
	// 13-2,16,21
	// 16-14,18
	// 15-11,14,25
	// 10-12,3
	// 12-11,20
	// 11-7,22
	// 24-18,14
	// 25-24,19
	// 18-21
	// 17-10,20
	// 22-20,23
	// 23-15,19
}

type P2Light struct {
	Id   string
	P    geo.Point
	IP   geo.Point
	C    []string
	CMap map[string]string
}

func CreateP2Light(id string, lnr int) P2Light {
	if aoc.DebugTag {
		dbg.Log.Debug("create light", "id", id, "line-nr", lnr)
	}
	return P2Light{
		Id:   id,
		C:    make([]string, 0, 4),
		CMap: make(map[string]string),
	}
}

type CardinalStack struct {
	Base      geo.Point
	Direction geo.Direction
}

type LateralStack struct {
	Previous  geo.Point
	Direction geo.Direction
	Turn      int
}

func part2(lines []string) (string, error) {
	var (
		// Temporary vars
		ok                     bool
		lnr, y, nn             int
		line, lid, b           string
		c1id, c2id, c3id, c4id string
		cids                   []string
		l, lc                  P2Light

		// Lazy constants
		sides, implicitGridSize int
		implicitCenter          geo.Point

		// Data structures
		lights       map[string]P2Light
		corners      []string
		edges        []string
		implicitGrid [][]string // TODO rewrite to flat list.

		// Stack
		stack                                   []LateralStack
		ls                                      LateralStack
		cardinal                                []CardinalStack
		cs                                      CardinalStack
		stacki                                  int
		alid, ignoreId                          string
		targetPoint, adjacentPoint, ignorePoint geo.Point
		previousLight, adjacentLight            P2Light

		// Debug structures
		frames *draw.FramesFile
	)

	if aoc.DrawTag {
		frames = draw.Frames("implicit")
		defer frames.Close()
	}

	lights = make(map[string]P2Light, LightCntEst)

	// Read the lights and their connections
	for lnr, line = range lines {
		lid, b, _ = strings.Cut(line, "-")
		cids = strings.Split(b, ",")

		// Get or create light
		l, ok = lights[lid]
		if !ok {
			l = CreateP2Light(lid, lnr)
			lights[lid] = l
		}

		for _, c1id = range cids {
			// Check if connection already exists
			if _, ok = lights[lid].CMap[c1id]; ok {
				continue
			}

			if aoc.DebugTag {
				dbg.Log.Debug("create connection", "lid", lid, "cid", c1id, "line-nr", lnr)
			}

			// Get or create connected light
			lc, ok = lights[c1id]
			if !ok {
				lc = CreateP2Light(c1id, lnr)
				lights[c1id] = lc
			}
			l.C = append(l.C, c1id)
			l.CMap[c1id] = c1id
			lights[lid] = l
			lc.C = append(lc.C, lid)
			lc.CMap[lid] = lid
			lights[c1id] = lc
		}
	}

	if aoc.DebugTag {
		dbg.Log.Debug("stats", "light-cnt", len(lights))
	}

	// Init other data structures to the correct size
	sides = int(math.Sqrt(float64(len(lights))))
	if aoc.DebugTag {
		if len(lights)%sides != 0 {
			return "", fmt.Errorf("lights are not a square")
		}

		corners = make([]string, 0, 4)
		edges = make([]string, 0, 4*(sides-2)) // i.e. 4 * (side - corners)
	}

	cardinal = make([]CardinalStack, 0, 2*sides+2) // Skip the center, allow 1 overflow in each cardinal direction

	// The implicit grid is almost 4 times the size of the real grid.
	// i.e. Starting from the center of the implicit grid,
	// the real grid will fit even if the center is any corner
	// This does NOT mean that the grid will fit with the real
	// starting points of lights 1, 2, and 3.
	implicitGridSize = 2*sides - 1
	implicitCenter = geo.P(sides-1, sides-1)
	implicitGrid = make([][]string, implicitGridSize)
	for y, _ = range implicitGrid {
		implicitGrid[y] = make([]string, implicitGridSize)
	}

	// Determine light type (corner, edge, center)
	if aoc.DebugTag {
		for _, l = range lights {
			switch len(l.C) {
			case 0:
				return "", fmt.Errorf("light %s has no connections", l.Id)
			case 1:
				return "", fmt.Errorf("light %s has only one connection", l.Id)
			case 2:
				if len(corners) >= 4 {
					return "", fmt.Errorf("already 4 (%s, %s, %s, %s) corners found, %s is too many", corners[0], corners[1], corners[2], corners[3], l.Id)
				}
				break
			case 3, 4:
				break
			default:
				return "", fmt.Errorf("light %s has too many connections (%d)", l.Id, len(l.C))
			}

			switch len(l.C) {
			case 2:
				corners = append(corners, l.Id)
			case 3:
				edges = append(edges, l.Id)
			}
		}

		dbg.Log.Debug("stats",
			"light-cnt", len(lights),
			"corners", fmt.Sprintf("%s, %s, %s, %s", corners[0], corners[1], corners[2], corners[3]),
			"edge-cnt", len(edges),
			"center-cnt", len(lights)-len(corners)-len(edges),
		)
	}

	// Prefill first 3 lights
	if aoc.DebugTag {
		if _, ok = lights["1"]; !ok {
			return "", errors.New("predefined light 1 not found")
		}
		if _, ok = lights["2"]; !ok {
			return "", errors.New("predefined light 2 not found")
		}
		if _, ok = lights["3"]; !ok {
			return "", errors.New("predefined light 3 not found")
		}
	}

	l = lights["3"]
	l.P = p3
	lights["3"] = l

	l = lights["2"]
	l.P = p2
	lights["2"] = l

	// Start computation at l #1
	l = lights["1"]
	// Screw with the order so we can test different orientations.
	// Shuffle can be used to validate multiple orientations consecutively.
	// Manually changing the slice is deterministic for easier testing of a single orientation.
	//rand2.Shuffle(len(l.C), func(i, j int) { l.C[i], l.C[j] = l.C[j], l.C[i] })
	l.C = append(l.C[2:], l.C[0:2]...)
	l.P = p1
	l.IP = implicitCenter
	implicitGrid[l.IP.Y][l.IP.X] = "1"
	lights["1"] = l

	if aoc.DrawTag {
		printP2ImplicitGrid(frames, "setup 1", implicitGrid, lights)
	}

	// Fake local valid direction
	c1id = l.C[0]
	lc = lights[c1id]
	lc.IP = l.IP.Up()
	lights[c1id] = lc
	implicitGrid[lc.IP.Y][lc.IP.X] = c1id
	cardinal = append(cardinal, CardinalStack{Base: l.IP, Direction: geo.D(-1, 0)})

	if aoc.DebugTag {
		dbg.Log.Debug("cardinal registered", "base", l.IP, "dir", geo.D(-1, 0), "verify", lights[c1id].IP)
	}

	if aoc.DrawTag {
		printP2ImplicitGrid(frames, "setup 1a", implicitGrid, lights)
	}

	// .1.
	// 4L2
	// .3.
	c2id, c4id, c3id, nn = getAdjacentNeighbors(lights, l, c1id)
	if aoc.DebugTag && nn > 2 {
		return "", errors.New("invalid state for light 1, more than 2 adjacent neighbors")
	}

	if nn == 0 {
		return "", errors.New("no adjacent neighbors for light 1 found")
	}

	if nn >= 1 {
		lc = lights[c2id]
		lc.IP = l.IP.Right()
		lights[c2id] = lc
		implicitGrid[lc.IP.Y][lc.IP.X] = c2id
		cardinal = append(cardinal, CardinalStack{Base: l.IP, Direction: geo.D(0, 1)})
		if aoc.DebugTag {
			dbg.Log.Debug("cardinal registered", "base", l.IP, "dir", geo.D(0, 1), "verify", lights[c2id].IP)
		}
	}

	if len(c3id) > 0 {
		lc = lights[c3id]
		lc.IP = l.IP.Down()
		lights[c3id] = lc
		implicitGrid[lc.IP.Y][lc.IP.X] = c3id
		cardinal = append(cardinal, CardinalStack{Base: l.IP, Direction: geo.D(1, 0)})
		if aoc.DebugTag {
			dbg.Log.Debug("cardinal registered", "base", l.IP, "dir", geo.D(1, 0), "verify", lights[c3id].IP)
		}
	}

	if nn >= 2 {
		lc = lights[c4id]
		lc.IP = l.IP.Left()
		lights[c4id] = lc
		implicitGrid[lc.IP.Y][lc.IP.X] = c4id
		cardinal = append(cardinal, CardinalStack{Base: l.IP, Direction: geo.D(0, -1)})
		if aoc.DebugTag {
			dbg.Log.Debug("cardinal registered", "base", l.IP, "dir", geo.D(0, -1), "verify", lights[c4id].IP)
		}
	}

	if aoc.DrawTag {
		printP2ImplicitGrid(frames, "setup 1b", implicitGrid, lights)
	}

	stack = make([]LateralStack, 0, len(lights))

	for len(cardinal) > 0 {
		if aoc.DebugTag && len(stack) > 0 {
			dbg.Log.Debug("processing stack", "len", len(stack))
		}

		// First handle the lateral stack.
		for ; len(stack) > 0; stacki++ {
			ls = stack[0]
			stack = stack[1:]

			targetPoint = ls.Previous.To(ls.Direction)

			adjacentPoint = targetPoint.To(ls.Direction.Turn(ls.Turn))
			alid = implicitGrid[adjacentPoint.Y][adjacentPoint.X]
			if len(alid) == 0 {
				// Nowhere to match with, probably overflow?
				continue
			}
			adjacentLight = lights[alid]
			previousLight = lights[implicitGrid[ls.Previous.Y][ls.Previous.X]]

			ignorePoint = ls.Previous.To(ls.Direction.Turn(ls.Turn))
			ignoreId = implicitGrid[ignorePoint.Y][ignorePoint.X]
			lid, ok = shareNeighbors(previousLight.C, adjacentLight.C, ignoreId)
			if !ok {
				return "", fmt.Errorf("unable to fill %s, adjacent light %s %s present, but no match (prev=%s, ignore=%s)", targetPoint, alid, adjacentPoint, previousLight.Id, ignoreId)
			}

			l = lights[lid]
			l.IP = targetPoint
			lights[lid] = l
			implicitGrid[targetPoint.Y][targetPoint.X] = lid

			stack = append(stack, LateralStack{
				Previous:  targetPoint,
				Direction: ls.Direction,
				Turn:      ls.Turn,
			})

			if aoc.DrawTag {
				printP2ImplicitGrid(frames, fmt.Sprintf("stack %d", stacki), implicitGrid, lights)
			}
		}

		var clen int
		var c2p, c3p, c4p geo.Point
		var cid string

		// Then push each item in the cardinal stack forward if possible.
		clen = len(cardinal)
		if aoc.DebugTag {
			dbg.Log.Debug("processing cardinals", "len", clen)
		}
		for range clen {
			cs = cardinal[0]
			cardinal = cardinal[1:]

			previousLight = lights[implicitGrid[cs.Base.Y][cs.Base.X]]
			c2p, c3p, c4p = cs.Base.To(cs.Direction.Turn(1)), cs.Base.To(cs.Direction.Flip()), cs.Base.To(cs.Direction.Turn(-1))
			c2id, c3id, c4id = implicitGrid[c2p.Y][c2p.X], implicitGrid[c3p.Y][c3p.X], implicitGrid[c4p.Y][c4p.X]

			if aoc.DebugTag {
				dbg.Log.Debug("cardinal search", "base", cs.Base, "dir", cs.Direction, "c", len(previousLight.C))
			}

			for _, cid = range previousLight.C {
				switch cid {
				case c2id, c3id, c4id:
					if aoc.DebugTag {
						dbg.Log.Debug("cardinal search continue", "base", cs.Base, "dir", cs.Direction, "cid", cid)
					}
					continue
				}

				cs.Base = cs.Base.To(cs.Direction)

				l = lights[cid]
				l.IP = cs.Base
				lights[cid] = l
				implicitGrid[cs.Base.Y][cs.Base.X] = cid

				cardinal = append(cardinal, cs)
				stack = append(stack,
					LateralStack{Previous: cs.Base, Direction: cs.Direction.Turn(-1), Turn: -1},
					LateralStack{Previous: cs.Base, Direction: cs.Direction.Turn(1), Turn: 1},
				)
				if aoc.DebugTag {
					dbg.Log.Debug("cardinal registered", "base", cs.Base, "dir", cs.Direction)
				}
				if aoc.DrawTag {
					printP2ImplicitGrid(frames, fmt.Sprintf("stack %d", stacki), implicitGrid, lights)
				}
				break
			}
		}
	}

	if aoc.DebugTag {
		l1ToL2IPDir := geo.DyDx(lights["1"].IP, lights["2"].IP)
		l1Tol2PDir := geo.DyDx(lights["1"].P, lights["2"].P)
		l1L2Diff := l1Tol2PDir.NormDiff(l1ToL2IPDir)

		l1ToL3IPDir := geo.DyDx(lights["1"].IP, lights["3"].IP)
		l1ToL3PDir := geo.DyDx(lights["1"].P, lights["3"].P)
		l1L3Diff := l1ToL3PDir.NormDiff(l1ToL3IPDir)

		l2ToL3IPDir := geo.DyDx(lights["2"].IP, lights["3"].IP)
		l2ToL3PDir := geo.DyDx(lights["2"].P, lights["3"].P)
		l2L3Diff := l2ToL3PDir.NormDiff(l2ToL3IPDir)

		dbg.Log.Debug("l1ToL2IPDir", "dir", l1ToL2IPDir)
		dbg.Log.Debug("l1Tol2PDir", "dir", l1Tol2PDir)
		dbg.Log.Debug("l1ToL3IPDir", "dir", l1ToL3IPDir)
		dbg.Log.Debug("l1ToL3PDir", "dir", l1ToL3PDir)
		dbg.Log.Debug("l2ToL3IPDir", "dir", l2ToL3IPDir)
		dbg.Log.Debug("l2ToL3PDir", "dir", l2ToL3PDir)

		dbg.Log.Debug("l1L2Diff", "dir", l1L2Diff)
		dbg.Log.Debug("l1L3Diff", "dir", l1L3Diff)
		dbg.Log.Debug("l2L3Diff", "dir", l2L3Diff)
	}

	transformChecks := slices.Clone(mtrx.AllTransforms)
	l1Diff := lights["1"].IP.Diff(lights["1"].P)

	for _, lid = range []string{"1", "2", "3"} {
		for i, transformCheck := range slices.Backward(transformChecks) {
			targetPoint = mtrx.Around(transformCheck, lights["1"].P).Apply(lights[lid].IP.To(l1Diff))
			if !targetPoint.Equals(lights[lid].P) {
				transformChecks = append(transformChecks[:i], transformChecks[i+1:]...)
			}

			if aoc.DebugTag {
				dbg.Log.Debug("transform-check",
					"check", transformCheck,
					"lid", lid,
					"ok", targetPoint.Equals(lights[lid].P),
					"ip-to-real", lights[lid].IP.To(l1Diff),
					"target", targetPoint,
					"real", lights[lid].P,
				)
			}
		}
	}

	if aoc.DebugTag {
		dbg.Assert(len(transformChecks) == 1, "need exactly one transform check")

		for _, lid = range []string{"1", "2", "3"} {
			l = lights[lid]
			targetPoint = mtrx.Around(transformChecks[0], lights["1"].P).Apply(l.IP.To(l1Diff))
			dbg.Assert(l.P.Equals(targetPoint), "existing P should match transform", "lid", lid, "P", l.P, "target", targetPoint)
		}
	}

	for lid, l = range lights {
		targetPoint = mtrx.Around(transformChecks[0], lights["1"].P).Apply(l.IP.To(l1Diff))
		l.P = targetPoint
		lights[lid] = l

		if aoc.DebugTag {
			dbg.Assert(implicitGrid[l.IP.Y][l.IP.X] == l.Id, "every light should be in the implicit grid")
		}

		//if aoc.DrawTag {
		//	printP2Grid(frames, fmt.Sprintf("transform %s", lid), grid, lights)
		//}
	}

	if l, ok = lights[tl]; ok {
		return strings.Trim(l.P.String(), "()"), nil
	}

	return "", fmt.Errorf("target light %s not found", tl)
}

func getAdjacentNeighbors(lights map[string]P2Light, l P2Light, c1id string) (c2id string, c3id string, other string, nn int) {
	var ok bool

	n := make([]string, 0, 2)
	c1 := lights[c1id]

	for _, cid := range l.C {
		if cid == c1id {
			continue
		}

		c2 := lights[cid]
		if _, ok = shareNeighbors(c1.C, c2.C, l.Id); ok {
			n = append(n, cid)
		} else {
			other = cid
		}

		if len(n) >= 2 {
			return n[0], n[1], other, 2
		}
	}

	if len(n) == 1 {
		return n[0], "", other, 1
	}

	return "", "", other, 0
}

func shareNeighbors(a []string, b []string, ignore string) (string, bool) {
	for _, c1 := range a {
		for _, c2 := range b {
			if c1 == c2 && c1 != ignore {
				return c1, true
			}
		}
	}

	return "", false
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
		return part2(lines)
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
		_, _ = fmt.Fprintln(os.Stderr, "usage: d06 PART INPUT")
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
