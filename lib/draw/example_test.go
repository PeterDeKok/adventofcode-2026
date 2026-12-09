package draw_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

// The typical animation loop: open the file once, set a palette, and redraw
// the whole grid every step. Only what changed is stored, so a full redraw
// is cheap. Outside a draw run f is nil and every call on it does nothing,
// so opening needs no guard. The call in the loop is guarded because its
// label costs a Sprintf; FrameBytes takes the grid as it is.
func ExampleFrames() {
	grid := [][]byte{
		[]byte("..........."),
		[]byte(".....S....."),
		[]byte("..........."),
	}

	f := draw.Frames("drip")
	defer f.Close() // writes the last frames and marks the run as finished
	f.Palette(map[rune]string{'S': "yellow", '|': "cyan"})

	wet := 0
	for y := 1; y < len(grid); y++ {
		for x, c := range grid[y-1] {
			if (c == 'S' || c == '|') && grid[y][x] == '.' {
				grid[y][x] = '|'
				wet++
			}
		}
		if aoc.Drawing() {
			f.FrameBytes(fmt.Sprintf("row %d", y), grid)
		}
	}

	fmt.Println("wet:", wet)
	// Output: wet: 1
}

// A palette colours characters across all frames after it. A colour may name
// a glyph too, drawn when the cells are big enough: here walls are grey
// blocks, a robot an arrow, and its trail small dots.
func ExampleFramesFile_Palette() {
	f := draw.Frames("robot")
	defer f.Close()

	f.Palette(map[rune]string{
		'#': "grey block",
		'^': "red arrow-up",
		'>': "red arrow-right",
		'X': "#61afef dot",
	})
	f.Frame("start", []string{"#....", "..^.#", "....."})
	f.Frame("", []string{"#....", "..X>#", "....."})

	// A new palette replaces the old one from here on; nil clears it.
	f.Palette(nil)
}

// FrameCells takes one string per cell, for a grid kept as [][]string, or
// one built from numbers: here the distance from the start, a digit per
// cell. FrameBytes and FrameRunes do the same for [][]byte and [][]rune.
// The draw run and its folder are set by hand, to show the line written.
func ExampleFramesFile_FrameCells() {
	dir, _ := os.MkdirTemp("", "aoc-draw-example")
	defer func() { _ = os.RemoveAll(dir) }()
	defer func(mode, out string) {
		_ = os.Setenv("AOC_MODE", mode)
		_ = os.Setenv("AOC_OUT", out)
	}(os.Getenv("AOC_MODE"), os.Getenv("AOC_OUT"))
	_ = os.Setenv("AOC_MODE", "draw")
	_ = os.Setenv("AOC_OUT", dir)

	dist := [][]int{{0, 1, 2}, {1, -1, 3}, {2, 3, 4}} // -1 is a wall
	cells := make([][]string, len(dist))
	for y, row := range dist {
		cells[y] = make([]string, len(row))
		for x, d := range row {
			cells[y][x] = "#"
			if d >= 0 {
				cells[y][x] = strconv.Itoa(d % 10)
			}
		}
	}

	f := draw.Frames("distances")
	f.FrameCells("from S", cells)
	f.Close()

	b, _ := os.ReadFile(filepath.Join(dir, "distances.jsonl"))
	fmt.Print(strings.SplitAfter(string(b), "\n")[0])
	// Output:
	// {"frame":["012","1#3","234"],"n":1,"label":"from S"}
}

// Marks drawn over a frame: Highlight tints and outlines cells, Poly draws
// a closed outline through cell centres; the rows stay as they are. They
// belong to their frame only, and FadeFor lets them glow off over the
// frames after it instead of vanishing. draw.P(y, x) is a cell; a point
// type of your own works too if it has a YX() (y, x int) method. Here the
// grid stays the same and the marks show where a search is: one cell per
// step, then the area it covered and the wall it found. Rows that did not
// change make an empty delta, which still carries its frame's marks.
func ExampleHighlight() {
	dir, _ := os.MkdirTemp("", "aoc-draw-example")
	defer func() { _ = os.RemoveAll(dir) }()
	defer func(mode, out string) {
		_ = os.Setenv("AOC_MODE", mode)
		_ = os.Setenv("AOC_OUT", out)
	}(os.Getenv("AOC_MODE"), os.Getenv("AOC_OUT"))
	_ = os.Setenv("AOC_MODE", "draw")
	_ = os.Setenv("AOC_OUT", dir)

	grid := [][]byte{
		[]byte("S......................."),
		[]byte("..#....................."),
		[]byte("........................"),
	}

	f := draw.Frames("search")
	f.Defaults(draw.FadeFor(400 * time.Millisecond)) // every frame's marks glow off
	for _, at := range []draw.Pt{draw.P(0, 1), draw.P(1, 1)} {
		f.FrameBytes("", grid, draw.Highlight("yellow", at))
	}
	f.FrameBytes("covered", grid,
		draw.Poly("cyan", draw.P(0, 0), draw.P(0, 23), draw.P(2, 23), draw.P(2, 0)),
		draw.Highlight("red", draw.P(1, 2)),
		draw.FadeFor(2*time.Second), // this one lingers longer
	)
	f.Close()

	b, _ := os.ReadFile(filepath.Join(dir, "search.jsonl"))
	fmt.Print(string(b))
	// Output:
	// {"defaults":{"fade_ms":400}}
	// {"frame":["S.......................","..#.....................","........................"],"n":1,"marks":[{"cells":[[0,1]],"style":"yellow"}]}
	// {"delta":[],"h":3,"n":2,"marks":[{"cells":[[1,1]],"style":"yellow"}]}
	// {"delta":[],"h":3,"n":3,"label":"covered","marks":[{"poly":[[0,0],[0,23],[2,23],[2,0]],"style":"cyan"},{"cells":[[1,2]],"style":"red"}],"fade_ms":2000}
	// {"end":{"frames":3,"written":3,"dropped":0}}
}

// A heat map of numbers per cell: each frame is a [][]int, coloured on a
// scale instead of drawn as characters. The heat line comes first; each
// cell is base-64 digits ("A" is 0, "C" is 2), one per cell while every
// value is below 64 (enc u1). Only changes are written after the first
// frame, until a value outgrows one digit: from then on every cell takes
// two (u2), starting with a whole frame. A delta's column counts
// characters, so with two a cell, column 9 is the second digit of cell 4.
// See Heat frames in frames.go.
func ExampleFramesFile_HeatInts() {
	dir, _ := os.MkdirTemp("", "aoc-draw-example")
	defer func() { _ = os.RemoveAll(dir) }()
	defer func(mode, out string) {
		_ = os.Setenv("AOC_MODE", mode)
		_ = os.Setenv("AOC_OUT", out)
	}(os.Getenv("AOC_MODE"), os.Getenv("AOC_OUT"))
	_ = os.Setenv("AOC_MODE", "draw")
	_ = os.Setenv("AOC_OUT", dir)

	heat := make([][]int, 4)
	for y := range heat {
		heat[y] = make([]int, 24)
	}

	f := draw.Frames("plate")
	f.Heat(draw.GreenYellowRed, draw.Range(0, 100))
	f.HeatInts("start", heat)
	for x := 4; x < 9; x++ {
		heat[1][x] += 2
	}
	f.HeatInts("warm up", heat)
	heat[3][23] = 70
	f.HeatInts("70", heat)
	heat[1][4]++
	f.HeatInts("one up", heat)
	f.Close()

	b, _ := os.ReadFile(filepath.Join(dir, "plate.jsonl"))
	fmt.Print(string(b))
	// Output:
	// {"heat":{"scale":"gyr","min":0,"max":100,"zero":"clear"}}
	// {"frame":["AAAAAAAAAAAAAAAAAAAAAAAA","AAAAAAAAAAAAAAAAAAAAAAAA","AAAAAAAAAAAAAAAAAAAAAAAA","AAAAAAAAAAAAAAAAAAAAAAAA"],"n":1,"enc":"u1","label":"start"}
	// {"delta":[[1,4,[5,"C"]]],"h":4,"n":2,"label":"warm up"}
	// {"frame":["AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","AAAAAAAAACACACACACAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA","AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAABG"],"n":3,"enc":"u2","label":"70"}
	// {"delta":[[1,9,"D"]],"h":4,"n":4,"label":"one up"}
	// {"end":{"frames":4,"written":4,"dropped":0}}
}

// Labels put text longer than a character on cells, here the distance of
// each reached cell on a breadth-first search's frontier. Each Labels
// option is one group with one style ("" is automatic), listed cell by
// cell under "labels"; like marks they belong to their frame alone, so the
// second frame, whose rows did not change, is an empty delta with its own
// labels.
func ExampleLabels() {
	dir, _ := os.MkdirTemp("", "aoc-draw-example")
	defer func() { _ = os.RemoveAll(dir) }()
	defer func(mode, out string) {
		_ = os.Setenv("AOC_MODE", mode)
		_ = os.Setenv("AOC_OUT", out)
	}(os.Getenv("AOC_MODE"), os.Getenv("AOC_OUT"))
	_ = os.Setenv("AOC_MODE", "draw")
	_ = os.Setenv("AOC_OUT", dir)

	grid := []string{"S.......................", "........................", "........................"}
	f := draw.Frames("bfs")
	f.Frame("10", grid, draw.Labels("", draw.L(0, 9, "9"), draw.L(1, 8, "9"), draw.L(2, 7, "9")))
	f.Frame("11", grid,
		draw.Labels("", draw.L(1, 9, "10"), draw.L(2, 8, "10")),
		draw.Label("red", draw.P(2, 9), "11!"))
	f.Close()

	b, _ := os.ReadFile(filepath.Join(dir, "bfs.jsonl"))
	fmt.Print(string(b))
	// Output:
	// {"frame":["S.......................","........................","........................"],"n":1,"label":"10","labels":[{"cells":[[0,9,"9"],[1,8,"9"],[2,7,"9"]]}]}
	// {"delta":[],"h":3,"n":2,"label":"11","labels":[{"cells":[[1,9,"10"],[2,8,"10"]]},{"cells":[[2,9,"11!"]],"style":"red"}]}
	// {"end":{"frames":2,"written":2,"dropped":0}}
}

// Heat frames take labels too (and no other frame option): the viewer
// draws a label in place of the cell's value. LabelGrid labels from a
// [][]string, leaving out the "" cells; the file still lists the cells it
// keeps one by one.
func ExampleLabelGrid() {
	dir, _ := os.MkdirTemp("", "aoc-draw-example")
	defer func() { _ = os.RemoveAll(dir) }()
	defer func(mode, out string) {
		_ = os.Setenv("AOC_MODE", mode)
		_ = os.Setenv("AOC_OUT", out)
	}(os.Getenv("AOC_MODE"), os.Getenv("AOC_OUT"))
	_ = os.Setenv("AOC_MODE", "draw")
	_ = os.Setenv("AOC_OUT", dir)

	load := [][]int{{3, 0, 12}, {0, 7, 0}}
	names := [][]string{{"A1", "", "C1"}, {"", "B2", ""}}
	f := draw.Frames("racks")
	f.HeatInts("load", load, draw.LabelGrid("", names))
	f.Close()

	b, _ := os.ReadFile(filepath.Join(dir, "racks.jsonl"))
	fmt.Print(string(b))
	// Output:
	// {"heat":{"scale":"gyr","zero":"clear"}}
	// {"frame":["DAM","AHA"],"n":1,"enc":"u1","label":"load","labels":[{"cells":[[0,0,"A1"],[0,2,"C1"],[1,1,"B2"]]}]}
	// {"end":{"frames":1,"written":1,"dropped":0}}
}

// Paint colours text with ANSI codes, for a one-off colour inside a frame's
// row without a palette entry (or for stderr).
func ExamplePaint() {
	row := "..." + draw.Paint("@", "bold red") + "..."
	fmt.Printf("%q\n", row)
	fmt.Printf("%q\n", draw.Paint("~", "#56b6c2"))
	fmt.Printf("%q\n", draw.Paint("?", "no-such-colour")) // left as is
	// Output:
	// "...\x1b[1;31m@\x1b[0m..."
	// "\x1b[38;2;86;182;194m~\x1b[0m"
	// "?"
}

// A chart of a number over the run: here the length of a breadth-first
// search's queue at every step, one series per line in the draw tab.
func ExampleChart() {
	edges := map[string][]string{
		"start": {"a", "b"},
		"a":     {"c", "d"},
		"b":     {"d", "end"},
		"c":     {"end"},
	}

	c := draw.Chart("queue")
	defer c.Close()

	queue, seen := []string{"start"}, map[string]bool{"start": true}
	for step := 0; len(queue) > 0; step++ {
		c.Point("queue", float64(step), float64(len(queue)))
		next := queue[0]
		queue = queue[1:]
		for _, n := range edges[next] {
			if !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}

	fmt.Println("reached:", len(seen))
	// Output: reached: 6
}

// What a frames file holds, for a draw run (AOC_MODE=draw) with a run folder
// (AOC_OUT), both set here by hand. The palette's keys come out sorted, and
// the frames after the first are deltas: [row, col, text] overwrites part of
// a row, [n, "c"] is a run of one character. See the top of frames.go for
// the whole format.
func ExampleFrames_fileFormat() {
	dir, _ := os.MkdirTemp("", "aoc-draw-example")
	defer func() { _ = os.RemoveAll(dir) }()
	defer func(mode, out string) {
		_ = os.Setenv("AOC_MODE", mode)
		_ = os.Setenv("AOC_OUT", out)
	}(os.Getenv("AOC_MODE"), os.Getenv("AOC_OUT"))
	_ = os.Setenv("AOC_MODE", "draw")
	_ = os.Setenv("AOC_OUT", dir)

	f := draw.Frames("garden")
	f.Palette(map[rune]string{'@': "green circle", '#': "dim"})
	row := strings.Repeat(".", 24)
	f.Frame("day 1", []string{row, row, "...........@............", row, row})
	f.Frame("day 2", []string{row, row, "..........@@@...........", row, row})
	f.Frame("day 3", []string{row, row, "########@@@@@@@#########", row, row})
	f.Close()

	b, _ := os.ReadFile(filepath.Join(dir, "garden.jsonl"))
	fmt.Print(string(b))
	// Output:
	// {"palette":{"#":"dim","@":"green circle"}}
	// {"frame":["........................","........................","...........@............","........................","........................"],"n":1,"label":"day 1"}
	// {"delta":[[2,10,"@@@"]],"h":5,"n":2,"label":"day 2"}
	// {"delta":[[2,0,[8,"#"],[7,"@"],[9,"#"]]],"h":5,"n":3,"label":"day 3"}
	// {"end":{"frames":3,"written":3,"dropped":0}}
}
