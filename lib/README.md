# lib: debug output and drawings for solutions

`lib` lets one solution run in three modes without changing the code. The
runner picks the mode per run (`aoc run NN -mode speed|debug|draw`):

| Mode | What the run may do | What it costs |
| --- | --- | --- |
| `speed` | print the answer, nothing else | next to nothing: debug and draw code is not in the binary ([When to guard](#when-to-guard)) |
| `debug` | also log to stderr and check assertions | some time per log line and check |
| `draw` | also write frames and chart files for the dashboard | as much as you draw |

The mode reaches your code twice: as build tags (none, `DEBUG`, `DEBUG,DRAW`)
and as `AOC_MODE` at run time. `aoc.DebugTag` and `aoc.DrawTag` are the build
tags as constants, and `aoc.Debugging()` and `aoc.Drawing()` return them, so a
block behind `if aoc.Debugging() { ... }` or `if aoc.Drawing() { ... }` is
removed from a speed build by the compiler. Removed late, though: in a hot or
small function guard with the constant instead ([When to guard](#when-to-guard)).
By default samples run in `debug` and your input in `speed`.

Three packages for the modes:

- `aoc`: which mode is this, where may the run write files, and the sample's params.
- `dbg`: log lines and assertions on stderr.
- `draw`: frames (an animated grid, as text or as a heat map) and charts, shown in the dashboard.

Day code imports `dbg` and `draw` for the work and `aoc` for the guards.

Next to them are the owner's solving helpers, documented in their own code
rather than here:

- `geo`: grid points, directions, Manhattan distance and bounds. A `Point` is a plain `(Y, X)`; its zero value is the origin, so absence is expressed by the caller (comma-ok, map lookup).
- `calc`: small integer helpers (`MustInt`, `AbsInt`).
- `mtrx`: the 8 symmetries of the square grid, and transforms built on them.
- `search`: breadth-first search, with or without the trail.

## I want to… → use…

| I want to… | Use |
| --- | --- |
| log a value | `dbg.Log.Debug("step", "n", n, "queue", len(q))` inside `if aoc.Debugging() { }` |
| assert an invariant | `dbg.Assert(x < w, "in bounds", "x", x, "w", w)` |
| skip work unless debugging | `if aoc.Debugging() { ... }` |
| skip work unless drawing | `if aoc.Drawing() { ... }` |
| … in a hot or small function | `if aoc.DebugTag { ... }`, `if aoc.DrawTag { ... }` ([When to guard](#when-to-guard)) |
| know the mode at run time | `aoc.Mode()` (`aoc.Speed`, `aoc.Debug`, `aoc.Draw`) |
| write my own file for a run | `if dir := aoc.OutDir(); dir != "" { os.WriteFile(filepath.Join(dir, "x.txt"), ...) }` |
| use the example's constant on a sample, the real one on my input | `steps := aoc.Param("steps", 64)`; `aoc.ParamString`, `aoc.Sample()`. See [Sample params](#sample-params) |
| draw a grid per step | `f := draw.Frames("grid")`, then `f.Frame("step 3", rows)` every step (`rows` is a `[]string`) |
| draw a grid I keep as `[][]byte` | `f.FrameBytes("step 3", grid)`: no rows to build |
| … as `[][]rune` | `f.FrameRunes("step 3", grid)` |
| … as `[][]string`, one per cell | `f.FrameCells("step 3", grid)`: each row's cells joined |
| colour cells by character | `f.Palette(map[rune]string{'#': "grey block", 'O': "red"})` |
| highlight cells on one frame | `f.FrameBytes("step 3", grid, draw.Highlight("red", draw.P(y, x)))`. See [Marks and timing](#marks-and-timing) |
| outline an area on one frame | `draw.Poly("cyan", draw.P(0, 0), draw.P(0, 9), draw.P(4, 9))` as a frame option |
| put text (a number, a name) on a cell | `draw.Label("", draw.P(y, x), "12")` as a frame option; many: `draw.Labels("red", draw.L(y, x, "12"), ...)`. See [Labels](#labels) |
| … on every cell of a grid | `draw.LabelGrid("", names)` with `names` a `[][]string` (`""` leaves a cell out) |
| … on a heat map's cells | the same options on `HeatInts`, `HeatBytes`, `HeatFloats`: the label replaces the cell's value |
| show a frame longer | `draw.Hold(5)` (ticks of the player) or `draw.HoldFor(time.Second)` as a frame option |
| let marks glow off instead of vanish | `draw.Fade(10)` or `draw.FadeFor(500*time.Millisecond)` as a frame option |
| … for every frame | `f.Defaults(draw.Hold(2), draw.FadeFor(time.Second))` once, after opening |
| draw a number per cell as a colour (a heat map) | `f.HeatInts("step 3", grid)` for a `[][]int`; `HeatBytes`, `HeatFloats` for `[][]byte`, `[][]float64`. See [Heat maps](#heat-maps) |
| … with a fixed range or another scale | `f.Heat(draw.Gray, draw.Range(0, 50), draw.ZeroOpaque)` once, after opening |
| heat-map a `[1000][1000]int` array | make a `[][]int` view once: `grid[y] = arr[y][:]` ([Heat maps](#heat-maps)) |
| colour one cell once | `draw.Paint("@", "bold red")` inside a row |
| plot a number over time | `c := draw.Chart("queue")`, then `c.Point("queue", step, len(q))` |
| finish a file | `defer f.Close()` / `defer c.Close()` right after opening |
| know whether a call needs `if aoc.Drawing()` | [When to guard](#when-to-guard) |
| look at the result | the run's details in the dashboard: **draw** tab (frames), **logs** tab (dbg.Log), files list `[draw]` (charts) |

## A worked day

A grid day, `dNN` (an invented puzzle): water spreads from `S` one cell per
step through `.`, never through `#`. How many steps until it stops? The day
draws the grid every step, charts the size of the front, logs each step and
asserts the grid is rectangular. `main` is the one `aoc new` writes; only
`solve` and the imports changed.

```go
// dNN: how many steps until water from S fills every open cell?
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
	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

func solve(part int, input string) (int, error) {
	grid := strings.Fields(input) // rows of '.', '#' and one 'S'
	cells := make([][]byte, len(grid))
	var front [][2]int
	for y, row := range grid {
		dbg.Assert(len(row) == len(grid[0]), "ragged grid", "row", y, "len", len(row))
		cells[y] = []byte(row)
		if x := strings.IndexByte(row, 'S'); x >= 0 {
			front = append(front, [2]int{y, x})
		}
	}
	if len(front) != 1 {
		return 0, errors.New("want exactly one S")
	}

	// Drawing handles: nil unless this is a draw run, and every method on
	// nil does nothing, so opening needs no guard. Open them inside solve,
	// not main: main's os.Exit skips deferred calls, and Close must run.
	frames := draw.Frames("water")
	defer frames.Close()
	frames.Palette(map[rune]string{'#': "grey block", '~': "#61afef", 'S': "yellow circle"})
	chart := draw.Chart("front")
	defer chart.Close()

	steps := 0
	for ; len(front) > 0; steps++ {
		if aoc.Debugging() {
			dbg.Log.Debug("step", "n", steps, "front", len(front))
		}
		if aoc.Drawing() { // the label is built for the call: guard it
			frames.FrameBytes(fmt.Sprintf("step %d", steps), cells)
		}
		chart.Point("cells", float64(steps), float64(len(front))) // nothing built: no guard

		var next [][2]int
		for _, p := range front {
			for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				y, x := p[0]+d[0], p[1]+d[1]
				if y >= 0 && y < len(cells) && x >= 0 && x < len(cells[y]) && cells[y][x] == '.' {
					cells[y][x] = '~'
					next = append(next, [2]int{y, x})
				}
			}
		}
		front = next
	}

	switch part {
	case 1:
		return steps - 1, nil
	case 2:
		return 0, errors.New("not solved yet")
	}
	return 0, fmt.Errorf("no part %d", part)
}

// main is the template's, unchanged.
func main() {
	if len(os.Args) != 3 {
		_, _ = fmt.Fprintln(os.Stderr, "usage: dNN PART INPUT")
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
	_, _ = fmt.Fprintf(os.Stderr, "{\"aoc_timing_ns\": %d}\n", time.Since(start).Nanoseconds())
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "part %d: %v\n", part, err)
		os.Exit(3)
	}
	if _, err := fmt.Println(answer); err != nil {
		os.Exit(1)
	}
}
```

The pattern, in short:

1. Open each drawing once at the top of `solve`, with `defer Close()` on
   the next line. No guard: outside a draw run the handle is nil.
2. Set a palette once, after opening.
3. In the loop, hand the grid to `FrameBytes` (or `Frame`, `FrameRunes`,
   `FrameCells`, whichever fits how you keep it). Redraw the whole grid
   every step; only the changes are stored. Guard the call when an argument
   is built for it, like the label here.
4. Log behind `if aoc.Debugging()` (or `if aoc.DebugTag` in a hot or small
   function). Assertions with only a condition can stand on their own in a
   loop like this one; inside a small helper you want inlined, put them
   behind `if aoc.DebugTag` too ([When to guard](#when-to-guard)).

### Run it

```sh
aoc run NN                # samples in debug (log lines), your input in speed (just the answer)
aoc run NN -mode debug    # everything in debug
aoc run NN -mode draw     # everything in draw: logs, plus water.jsonl and front.jsonl
aoc run NN -mode draw -samples   # draw the samples only (small, quick to look at)
```

`aoc run` shows stderr live, so the log lines scroll by. In draw mode it ends
with `files: 2 from $AOC_OUT, in …`.

### Look at it

Open the day in the dashboard and click the run (draw and debug runs are
tagged in the run list):

- **draw** tab: opens first when the run wrote frames. One player per frames
  file (`water.jsonl`), with the step labels. Small grids show as text; grids
  wider than 200 or taller than 100 cells show as pixels (you can switch).
  Glyphs from the palette (`block`, `circle`, …) show in the pixel view when
  the cells are big enough. Heat files always show as pixels, with a legend.
- **logs** tab: the `dbg.Log` lines as a table, with level filters.
- files list under the output: every file the run wrote. `[draw]` next to
  `front.jsonl` shows the chart, one line per series. Charts are not on the
  draw tab.

## Heat maps

Text frames draw what is *in* a cell: a wall, a path, a robot, one
character each, coloured by a palette. A heat map draws *how much* is in a
cell: a temperature, a distance, a count, an energy level, a colour on a
scale per number. Use text frames when a cell is one of a few kinds of
thing, and a heat map when it is a number, especially one that does not fit
in one digit. A heat file always opens in the pixel view, with a legend,
and hovering a cell shows its row, column and exact value.

```go
f := draw.Frames("plate")
defer f.Close()
f.Heat(draw.GreenYellowRed, draw.Range(0, 50)) // optional; see below
// ...
f.HeatInts("step 3", grid) // grid is a [][]int; HeatBytes and HeatFloats alike
```

- **Scales**: `draw.GreenYellowRed` (the default: low is green, high is red)
  and `draw.Gray` (black to white). The colours stay the same in the light
  and dark themes.
- **`draw.Range(lo, hi)`** fixes the scale: lo gets the first colour, hi the
  last, and values outside are clamped. Without it the viewer scales to the
  whole run's values (with a switch to scale each frame on its own, and one
  for a log scale), which is usually what you want; fix the range when the
  values have a known span and a colour should mean the same in every run.
- **`draw.ZeroOpaque`** colours 0 on the scale. Without it a cell that is
  exactly 0 is clear (the background shows), which suits a mostly empty
  grid. NaN and ±Inf (in `HeatFloats`) are never drawn.
- `Heat` is optional: without it the first heat frame uses
  `GreenYellowRed`, the viewer's range and clear zeros. Called again later,
  it changes the colours for the frames after it.
- **Labels**: heat frames take `draw.Label`, `draw.Labels` and
  `draw.LabelGrid` after the grid, and the viewer draws a label in place of
  the cell's value ([Labels](#labels)). No other frame option works on a
  heat frame yet: Highlight, Poly, Hold and Fade are dropped there, and
  stderr says so once.

`HeatInts` takes any ints, negative ones too, and stores each cell in as
few characters as the frame needs: one while every value is 0..63, two up
to 4095, and so on; `HeatBytes` uses one or two. `HeatFloats` stores
float32 (about 7 significant digits). Like text frames, only what changed
is written, and the same budget and thinning apply. Growing past a size
(the first value over 63, the first negative one) writes one whole frame,
and the run keeps the larger size from then on.

An invented day: heaters stand on a 1000×1000 metal plate, and each input
line switches one more on; after each, heat spreads one cell further from
every heater. The solving is left out; this only shows the drawing. A
fixed-size array is the natural way to keep the grid, and `HeatInts` wants
a `[][]int`: make a slice view of the array once, before the loop. It
shares the array's memory, so every change to the array shows in the view,
and nothing is copied per step.

```go
func solve(part int, input string) (int, error) {
	var heat [1000][1000]int // heat per cell of the plate

	grid := make([][]int, len(heat)) // a view on heat, made once
	for y := range heat {
		grid[y] = heat[y][:]
	}

	f := draw.Frames("plate")
	defer f.Close()

	for i, line := range strings.Split(strings.TrimSpace(input), "\n") {
		// ... switch on the heater at line's x,y; spread heat one cell ...

		if aoc.Drawing() { // the label is built for the call: guard it
			f.HeatInts(fmt.Sprintf("%d: %s", i+1, line), grid)
		}
	}
	// ... add up heat ...
	return 0, errors.New("not solved yet")
}
```

A 1000×1000 heat file costs one whole frame of 1 or 2 MB (one or two
characters a cell), then about what changed per step: 100 steps that change
50 cells each make a 2 MB file. Steps that change much of the grid make
large deltas, and thinning keeps the file under the budget.

A frames file is text or heat, not both: the first call decides. A heat
call on a file with text frames or a palette is dropped (and the other way
round), and stderr says so once (`draw: plate.jsonl holds heat frames;
text frames, palettes and defaults sent to it are dropped`). Use a second file for
the other kind.

## Marks and timing

Every text frame call (`Frame`, `FrameBytes`, `FrameRunes`, `FrameCells`)
takes options after the grid. They change that frame only.

```go
f.FrameBytes("step 3", grid,
	draw.Highlight("yellow", draw.P(y, x)),                      // tint and outline cells
	draw.Poly("cyan", draw.P(0, 0), draw.P(0, 9), draw.P(4, 9)), // a closed outline
	draw.Hold(4),                       // show this frame for 4 ticks
	draw.FadeFor(500*time.Millisecond), // its marks glow off over 0.5 s
)
```

- **Marks** are drawn by the viewer over the grid; the characters stay as
  they are. `draw.Highlight(style, cells...)` tints each cell and outlines
  it; `draw.Poly(style, vertices...)` draws a closed outline through the
  centres of the vertices' cells. `style` is a colour as in a palette: a
  CSS name, hex or an ANSI name (no glyphs). Give as many as you like; they
  are drawn in the order given. Cells off the grid are fine (clipped).
- **Cells** are `draw.P(y, x)` (row, column), a `draw.Pt`. Any type with a
  `YX() (y, x int)` method works as it is, so a point type of your own
  needs only that method: `draw.Highlight("red", path...)` for a
  `[]Point`. All cells of one option are one type; mix types with two
  options.
- **Hold**: a frame lasts one tick of the player (1/fps) unless
  `draw.Hold(n)` (n ticks) or `draw.HoldFor(d)` (d, whatever the fps). Use
  it to linger on the frames that matter: the answer, a collision.
- **Fade**: marks go with their frame unless `draw.Fade(n)` or
  `draw.FadeFor(d)`; then they stay over the next frames and fade out
  linearly, under the newer marks. A trail of highlights that glows off
  shows where something has been without redrawing it.
- Of the hold options the last one given wins, and the same for fade.
- **`f.Defaults(...)`** sets the hold and fade for the frames after it that
  do not set their own (marks and labels given to it are ignored; heat
  files do not take it yet). A later call
  replaces it; `f.Defaults()` goes back to 1 tick and no fade.
- Marks are stored with their frame only, not carried to the next one.
  A frame whose grid did not change costs a few bytes plus its marks, so a
  step that only moves a highlight is cheap. Frames that thinning drops
  lose their marks with them.
- Hold and fade options cost nothing to pass on a nil handle; `Highlight`,
  `Poly` and the label options copy their cells, so guard calls with them
  in a hot loop (or build a fixed label set once, outside the loop).
- Heat frames take only the label options ([Labels](#labels)); the others
  are dropped there, said once on stderr.

The draw tab plays the timing when playing; paused, it shows the moment a
frame starts, with earlier fading marks at their strength then.

### Labels

A text cell is one character, and a heat cell shows only its number. A
label puts text of any length on a cell of one frame: a distance, a name,
a count. Labels are frame options, on text and heat frames alike:

```go
f.FrameBytes("step 3", grid,
	draw.Label("", draw.P(y, x), strconv.Itoa(dist)),          // one cell, automatic colour
	draw.Labels("red", draw.L(2, 5, "12"), draw.L(3, 1, "B")), // many cells, one style
)
f.HeatInts("load", load, draw.LabelGrid("", names)) // names[y][x] on each cell; "" leaves it out
```

- **Drawn over the cell**, centred and shrunk to fit; too small to read,
  it waits for zoom, and hovering shows it whole. On a text frame the
  character underneath is covered; on a heat frame the cell keeps its
  colour and the label replaces its value.
- **`style`** is a colour as for `Highlight`, or `""` for automatic: the
  view's foreground on text frames, black or white against the cell on
  heat frames.
- **One option is one group**: groups are drawn in the order given, later
  ones on top. Empty text is left out, and an option with nothing left adds
  nothing. Cells are `draw.P(y, x)` or any `YXer` for `Label`, and
  `draw.L(y, x, text)` (a `draw.CellLabel`) for `Labels`.
- **Per frame**, like marks: not carried to the next frame, and they do
  not fade. A frame where only the labels changed is a few bytes plus its
  labels. Thinning keeps or drops them with their frame.
- **`LabelGrid`** copies the cells it keeps, so reuse the grid freely, but
  the file still lists every labelled cell (about 10 bytes plus the text,
  each, every frame): a label on every cell of a big grid on every frame
  adds up against the [budget](#things-that-trip-people-up).
- Text is stored as given: lib/draw does not cut it short. The public view
  of the dashboard does not draw labels on text frames (they could show
  the input next to the masked characters).

## Things that trip people up

- **Always Close.** `defer f.Close()` right after opening. Close writes the
  last frames that thinning held back and an end line that tells the
  dashboard the drawing is complete. Without it a long run loses its last
  frames. Open drawings in `solve` (or deeper), not in `main`: the template's
  `main` ends with `os.Exit` on an error, and `os.Exit` skips deferred calls.
- **One name, one file per run.** `draw.Frames("water")` twice in a run
  returns the same file, also after it was closed. Frames and points sent
  to a closed file are dropped, and stderr says so once per file
  (`draw: water.jsonl is closed; frames sent to it after Close are
  dropped`). Use a new name for a second drawing. Names are letters, digits, `-` and `_`.
- **Frames budget and thinning.** Each file holds at most `draw.Budget` bytes
  (32 MiB). Until it is 2/3 full every frame is written. After that only
  every 2nd frame, then every 4th, 8th, and so on. The first frames and the
  last 8 are always kept, and frame numbers show the gaps. Stderr says once
  when thinning starts. A long loop is easier to watch if you draw every Nth
  step yourself and put that in the label (`step 3000`).
- **Paint makes whole frames.** A row with `draw.Paint` in it has escape
  codes, and such frames are never stored as changes: every one is a full
  copy. That fills the budget fast on a big grid. Prefer a palette, and use
  Paint for a few frames or a small grid.
- **Outside draw mode, drawing is a no-op.** `draw.Frames` and `draw.Chart`
  return nil when the run is not a draw run or has no run folder (benchmarks,
  `go test`, a binary run by hand without `$AOC_OUT`). Every method on nil
  does nothing, so drawing code needs no nil checks. It also never fails the
  solution: a write error is said once on stderr and that file stops.
  What still costs time is building the arguments; see
  [When to guard](#when-to-guard).
- **dbg still evaluates its arguments in a speed build.** `dbg.Log`
  discards and `dbg.Assert` returns at once, but Go computes the arguments
  before the call: the condition, and the key/value pairs, boxed into
  interfaces (which allocates). No wrapper can avoid that. Guard `dbg.Log`
  with `if aoc.DebugTag` in hot loops, and the speed build drops all of
  it ([When to guard](#when-to-guard) says why not `aoc.Debugging()` there).
- **Build tags vs `AOC_MODE`.** `aoc.Debugging()` and `aoc.Drawing()` (and
  `aoc.DebugTag`, `aoc.DrawTag`) follow the build tags only. `aoc.Mode()`, `dbg` and `draw` also read `AOC_MODE`,
  for a binary built without tags. So in a binary built without tags but run
  with `AOC_MODE=draw`, unguarded `Frame` calls draw but code behind
  `if aoc.Drawing()` is gone. The runner always sets both, so this only
  matters for builds you make by hand. Tags are uppercase:
  `go build -tags DEBUG,DRAW ./dNN`.
- **A debug build always asserts.** With the `DEBUG` tag, `dbg.Assert` panics
  on a failure even when `AOC_MODE=speed`.
- **Logs go to stderr.** Never print debug output on stdout: the runner takes
  the last line of stdout as the answer.

## When to guard

`if aoc.Drawing() { ... }` and `if aoc.Debugging() { ... }` remove the call
*and its arguments* from a speed build. Without the guard the call stays,
but on a nil handle it returns at once, and that check is inlined into your
code. Measured per call in a speed build (no tags), on a nil handle, with
`go test -run '^$' -bench . ./lib/draw ./lib/dbg` (Go 1.27, i7-12700H):

| Call | ns per call | allocations |
| --- | ---: | ---: |
| the loop alone, no call | 0.24 | 0 |
| `if aoc.Drawing() { f.Frame(fmt.Sprintf(…), rows) }` | 0.25 | 0 |
| `f.Frame("step", rows)`, unguarded | 0.32 | 0 |
| `f.FrameBytes("step", grid)`, unguarded | 0.30 | 0 |
| `f.FrameBytes("step", grid, draw.Hold(2), draw.Fade(3))`, unguarded | 1.5 | 0 |
| `f.HeatInts("step", grid)` (or `HeatBytes`, `HeatFloats`), unguarded | as `FrameBytes` | 0 |
| `f.HeatInts("step", grid, labels)`, `labels` a `LabelGrid` made once, unguarded | 0.7 | 0 |
| `f.FrameBytes("step", grid, draw.Label("red", draw.P(y, x), "S"))`, unguarded | 44 | 2 |
| `c.Point("queue", x, y)`, unguarded | 0.33 | 0 |
| `f.Frame(fmt.Sprintf("step %d", i), rows)`, rows built from a 10×10 grid | 340 | 13 |
| `if aoc.Debugging() { dbg.Log.Debug("step", "n", i, "queue", q) }` | 0.25 | 0 |
| the same, `q` a 2-int slice made in the loop | 10 | 1 |
| the same with `if aoc.DebugTag` | as the loop alone | 0 |
| `dbg.Log.Debug("step", "n", i, "queue", q)`, unguarded | 22 | 1 |
| `dbg.Assert(i >= 0, "non-negative")` | 0.22 | 0 |
| `dbg.Assert(i >= 0, "non-negative", "i", i, "sum", s)` | 19 | 1 |

(Before the nil check was made inlinable, an unguarded `Frame` or
`Palette` cost 1.1–1.4 ns and `Assert` 1.2 ns.) In a loop that runs 10⁸
times, the unguarded call on nil adds under 10 ms; building its label and
rows adds half a minute; an unguarded `dbg.Log` two seconds.

`aoc.Debugging()` and `aoc.Drawing()` are inlined calls, not constants, and
the compiler drops the dead block only after escape analysis and inlining.
So a value made before the guard and used in it is still moved to the heap
(the 2-int slice row; plain numbers like `i` and `q` above are copied, so
nothing escapes), and the dead block still counts toward the enclosing
function's inline budget (80): one log line is about 70, enough to stop a
small helper from inlining. `aoc.DebugTag` and `aoc.DrawTag` are constants
and drop the block before both. Their only drawback is that editors flag
`if aoc.DebugTag` as always true or false.

An unguarded call counts toward that budget too, even one that is free at
run time. The inlined nil check (or passing check) and the call behind it
cost 64 for `dbg.Assert(ok, "msg")`, 67 for `f.Frame`, 78 for `c.Point`:
measured with `go build -gcflags=-m=2`, a helper of cost 26 went to 97, 98
and 111 with one of them, over the 80, so it was no longer inlined and
every call of it paid for a function call. With the call behind
`if aoc.DebugTag` (or `if aoc.DrawTag`) it stayed 26 in a speed build. To
check a helper of your own: `go build -gcflags=-m=2 ./dNN 2>&1 | grep name`.

The rule:

- **Opening and once-per-run calls need no guard.** `f := draw.Frames("x")`
  and `defer f.Close()` at the top of `solve`, and the palette after it.
- **A call whose arguments are already at hand needs no guard**, even in a
  loop: the grid you keep, a constant label, a number. Pass the grid as it
  is: `FrameBytes`, `FrameRunes` and `FrameCells` take `[][]byte`,
  `[][]rune` and `[][]string`.
- **Guard every call whose arguments are built for it**: a label from
  `fmt.Sprintf`, rows made from your grid, a map literal in a loop. Go
  builds them before the call, nil handle or not.
- **Always guard `dbg.Log` in a loop**: its key/value pairs allocate even
  when the line is discarded.
- **Use `aoc.DebugTag` / `aoc.DrawTag` in hot or small functions**, and
  `aoc.Debugging()` / `aoc.Drawing()` where a quiet editor matters more
  than speed. An `Assert` with only a cheap condition costs nothing at
  run time and can stand alone in a loop body, but **not in a small helper
  you want inlined**: there it, like an unguarded `Frame` or `Point`, takes
  most of the inline budget, so guard it with the constant. With values an
  `Assert` costs like `Log`, so guard it in a hot loop.

## Sample params

Some puzzles use other constants in the example than in the real puzzle
("after 6 steps…", "the example grid is 11×7"). Give the sample's part the
example's value as a param (`aoc samples params <sample> steps=6`, or the
sample form in the dashboard) and write the real value as the default:

```go
steps := aoc.Param("steps", 64)              // 6 on that sample, 64 on your input
w, h, _ := strings.Cut(aoc.ParamString("size", "101,103"), ",")
if aoc.Sample() { /* a sample run */ }
```

- **Params are per part of a sample**; a real input never has any, so the
  default is always what your input runs with.
- **The runner passes them as environment**: `AOC_INPUT_KIND=sample|input`,
  and `AOC_PARAM_STEPS=6` per param. Names are case-insensitive. Without
  `AOC_INPUT_KIND` (a binary run by hand) it is not a sample and has no params.
- **`Param` panics when the value is not an int**, naming the param and its
  value: fix the sample's params, or read it with `ParamString`.
- **Cheap, not free**: the environment is read once, then a call is a map
  lookup (about 11 ns, no allocation). Read a param once before a hot loop.

## Entrypoints per package

Read the full docs with `go doc -all ./lib/aoc` (or `dbg`, `draw`).

**aoc** ([aoc/aoc.go](aoc/aoc.go), [aoc/params.go](aoc/params.go))

- [`aoc.Debugging`](aoc/aoc.go): true in debug and draw builds; guard debug code.
- [`aoc.Drawing`](aoc/aoc.go): true in draw builds; guard drawing code.
- [`aoc.DebugTag`](aoc/debug_on.go), [`aoc.DrawTag`](aoc/draw_on.go): the same as constants; guard hot or small functions.
- [`aoc.Mode`](aoc/aoc.go): the run's mode (`Speed`, `Debug`, `Draw`) from `AOC_MODE`, else the tags.
- [`aoc.OutDir`](aoc/aoc.go): the run's folder (`$AOC_OUT`), or `""`.
- [`aoc.Param`](aoc/params.go), [`aoc.ParamString`](aoc/params.go): the sample's value for a param, else the default (the real puzzle's).
- [`aoc.Sample`](aoc/params.go): true on a run on a sample.

**dbg** ([dbg/dbg.go](dbg/dbg.go))

- [`dbg.Log`](dbg/dbg.go): a `*slog.Logger`; JSON lines on stderr in debug and draw, silent in speed.
- [`dbg.Assert`](dbg/dbg.go): panic with a message and values when a condition is false; nothing in a speed run of a build without `DEBUG`.

**draw** ([draw/draw.go](draw/draw.go), [draw/frames.go](draw/frames.go), [draw/options.go](draw/options.go), [draw/heat.go](draw/heat.go), [draw/paint.go](draw/paint.go))

- [`draw.Frames`](draw/frames.go): open a frames file (an animation of rows of text).
- [`FramesFile.Palette`](draw/frames.go): colours, and glyphs, by character for the frames after it.
- [`FramesFile.Frame`](draw/frames.go): add one frame, with a label.
- [`FramesFile.FrameBytes`](draw/frames.go), [`FrameRunes`](draw/frames.go), [`FrameCells`](draw/frames.go): the same for a `[][]byte`, `[][]rune` or `[][]string` grid.
- [`draw.Highlight`](draw/options.go), [`Poly`](draw/options.go), [`Hold`](draw/options.go), [`HoldFor`](draw/options.go), [`Fade`](draw/options.go), [`FadeFor`](draw/options.go): frame options (`FrameOption`): marks over one frame and its timing. Cells are [`draw.P(y, x)`](draw/options.go) or any `YXer`.
- [`draw.Label`](draw/options.go), [`Labels`](draw/options.go), [`LabelGrid`](draw/options.go): frame options that put text on cells of one frame, text or heat. Cells for `Labels` are [`draw.L(y, x, text)`](draw/options.go) (a `CellLabel`).
- [`FramesFile.Defaults`](draw/options.go): the hold and fade of the frames after it.
- [`FramesFile.HeatInts`](draw/heat.go), [`HeatBytes`](draw/heat.go), [`HeatFloats`](draw/heat.go): add a heat-map frame from a `[][]int`, `[][]byte` or `[][]float64`, with label options.
- [`FramesFile.Heat`](draw/heat.go): a heat file's colours: a scale (`draw.GreenYellowRed`, `draw.Gray`) and options (`draw.Range`, `draw.ZeroOpaque`).
- [`FramesFile.Close`](draw/frames.go): write the held-back last frames and the end line.
- [`draw.Chart`](draw/draw.go): open a chart file.
- [`ChartFile.Point`](draw/draw.go): add a point (x, y) to a series.
- [`ChartFile.Close`](draw/draw.go): write the end line.
- [`draw.Paint`](draw/paint.go): colour some text with ANSI codes, for a row or stderr.
- [`draw.Budget`](draw/draw.go): the byte limit per file (32 MiB).

The `example_test.go` file in each package has runnable examples:
`go test -run Example ./lib/...`.
