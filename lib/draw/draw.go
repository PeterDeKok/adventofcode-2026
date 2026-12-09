// Package draw makes pictures of a run for the dashboard. Open a frames
// file with Frames, set a Palette, and call Frame with the grid's rows every
// step; plot numbers with Chart and Point. `defer Close()` each file right
// after opening it. lib/README.md has a whole day and how to view the result.
//
// It writes frames files (a grid or any rows of text, played as an
// animation, in colour; or a heat map of numbers per cell, with Heat and
// HeatInts, HeatBytes or HeatFloats) and chart files (numbers over a run, one line per
// series). Both are JSON lines in the run's folder ($AOC_OUT), one file per
// handle. The run's draw tab plays the frames files; a chart is drawn from
// the run's files list.
//
// Drawing only happens in a draw run with a run folder; everywhere else
// the handles are nil and every method on them does nothing, so drawing code
// needs no checks of its own. It never fails a solution either: the first
// error is said once on stderr and that file stops.
//
// When to guard with `if aoc.Drawing() { /* ... */ }`: opening a file never
// needs it, and neither does a call whose arguments are already at hand
// (the grid you keep, a constant label, a number): on nil it returns at
// once, and that check is inlined, about a third of a nanosecond. But Go
// computes the arguments before the call, so guard every call that builds
// something for it, such as a label from fmt.Sprintf or rows from your
// grid; the guard removes the call and its arguments from a speed build.
// In a hot or small function guard with `if aoc.DrawTag` instead: with
// Drawing the dead block can still move values to the heap and count
// against inlining (see aoc.Drawing).
// FrameBytes, FrameRunes and FrameCells take a [][]byte, [][]rune or
// [][]string grid as it is, so there are no rows to build, and so do
// HeatBytes, HeatInts and HeatFloats. Frame options count as arguments:
// Hold, HoldFor, Fade and FadeFor are plain values, but Highlight, Poly,
// Label, Labels and LabelGrid copy their cells, so a call with those is
// worth a guard in a hot loop.
//
// A text frame can carry options for itself alone: Highlight cells and
// draw a Poly outline over it (draw.P(y, x) is a cell; any type with a YX
// method works), put text on cells with Label, Labels or LabelGrid, Hold
// it on screen longer, and let its marks Fade out over the frames after
// it. Defaults sets the hold and fade for the frames that do not set their
// own. A heat frame takes the label options only.
//
// Frames are stored compactly (only what changed since the frame before),
// so redraw the whole grid every step. A run that still outgrows the file's
// budget is thinned: the first frames and the last ones are always kept.
// `defer f.Close()` on every file: it writes those last frames and tells
// the dashboard the run finished drawing.
//
// The examples show the usual animation loop (Frames), palettes with glyphs,
// a grid of cells (FrameCells), marks that fade (Highlight), labels on
// cells (Labels), a heat map (HeatInts) and one with labels (LabelGrid), a
// chart, and what a frames file holds line by line.
package draw

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
)

// Budget is how many bytes one file may hold; past it, later lines are
// dropped (once said on stderr), so a runaway loop cannot fill the disk.
var Budget int64 = 32 << 20

var validName = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// file is one JSON-lines file in the run folder.
type file struct {
	mu      sync.Mutex
	name    string
	kind    string // frames or chart: one name, one kind
	f       *os.File
	written int64
	off     bool // stopped: an error, the budget, or closed
	closed  bool
	warned  bool        // said on stderr that lines came after Close
	frames  *FramesFile // the handle, for a frames file
}

var (
	filesMu sync.Mutex
	files   = map[string]*file{}
)

// open returns the file for name, or nil when there is nothing to draw to
// (not a draw run, no run folder) or name is unusable. A name opens one
// file per run; asking again returns the same one.
func open(name, kind string) *file {
	if !aoc.Drawing() && aoc.Mode() != aoc.Draw {
		return nil
	}
	dir := aoc.OutDir()
	if dir == "" {
		return nil
	}
	if !validName.MatchString(name) {
		_, _ = fmt.Fprintf(os.Stderr, "draw: %q is not a file name (letters, digits, - and _); nothing drawn\n", name)
		return nil
	}
	filesMu.Lock()
	defer filesMu.Unlock()
	if f, ok := files[name]; ok {
		if f.kind != kind {
			_, _ = fmt.Fprintf(os.Stderr, "draw: %s is a %s file already; nothing drawn as %s\n", f.name, f.kind, kind)
			return nil
		}
		return f
	}
	f := &file{name: name + ".jsonl", kind: kind}
	fh, err := os.OpenFile(filepath.Join(dir, f.name), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "draw: %v; nothing drawn to %s\n", err, f.name)
		f.off = true
	}
	f.f = fh
	files[name] = f
	return f
}

// line writes v as one JSON line, in a single write so a program that exits
// at any moment leaves only whole lines behind.
func (f *file) line(v any) {
	if f == nil {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.afterClose() {
		return
	}
	f.emit(v, false)
}

// emit writes v as one line (f.mu held). It reports whether the line went
// out; over the budget it stops the file, unless force (the small end line,
// which may pass the budget by its own few bytes).
func (f *file) emit(v any, force bool) bool {
	if f.off {
		return false
	}
	b, err := json.Marshal(v)
	if err != nil {
		f.stop(fmt.Sprintf("draw: %s: %v; later lines are dropped", f.name, err))
		return false
	}
	return f.write(append(b, '\n'), force)
}

// write writes one encoded line (f.mu held); see emit.
func (f *file) write(b []byte, force bool) bool {
	if f.off {
		return false
	}
	if !force && f.written+int64(len(b)) > Budget {
		f.stop(fmt.Sprintf("draw: %s reached its budget (%d MiB); later lines are dropped", f.name, Budget>>20))
		return false
	}
	if _, err := f.f.Write(b); err != nil {
		f.stop(fmt.Sprintf("draw: %s: %v; later lines are dropped", f.name, err))
		return false
	}
	f.written += int64(len(b))
	return true
}

// close closes the file (f.mu held); later lines are dropped, see
// afterClose.
func (f *file) close() {
	if f.f != nil && !f.closed {
		_ = f.f.Close()
	}
	f.closed, f.off = true, true
}

// afterClose reports whether f is closed (f.mu held), for a line sent to
// it: such lines are dropped, and the first one is said once on stderr.
func (f *file) afterClose() bool {
	if !f.closed {
		return false
	}
	if !f.warned {
		f.warned = true
		what := "points"
		if f.kind == "frames" {
			what = "frames"
		}
		_, _ = fmt.Fprintf(os.Stderr, "draw: %s is closed; %s sent to it after Close are dropped\n", f.name, what)
	}
	return true
}

func (f *file) stop(why string) {
	f.off = true
	_, _ = fmt.Fprintln(os.Stderr, why)
}

// ChartFile is a chart file: points per named series, drawn as lines when
// the file is opened from the run's files list in the dashboard (`[draw]`;
// the draw tab plays only frames files). Nil outside a draw run; every
// method on nil does nothing.
type ChartFile struct{ f *file }

// Chart opens $AOC_OUT/<name>.jsonl for points (letters, digits, - and _).
// It returns nil when nothing is drawn. The same name returns the same
// file.
func Chart(name string) *ChartFile {
	f := open(name, "chart")
	if f == nil {
		return nil
	}
	return &ChartFile{f: f}
}

// Point adds a point (x, y) to series: Point("queue", step, len(queue))
// draws the queue's length over the steps. On nil it returns at once, and
// the check is inlined into the caller: quick, but about 78 of the caller's
// inline budget of 80, so in a small hot helper guard it with
// `if aoc.DrawTag` (see Frame).
func (c *ChartFile) Point(series string, x, y float64) {
	if c == nil {
		return
	}
	c.point(series, x, y)
}

func (c *ChartFile) point(series string, x, y float64) {
	c.f.line(struct {
		X      float64 `json:"x"`
		Y      float64 `json:"y"`
		Series string  `json:"series,omitempty"`
	}{x, y, series})
}

// Close ends the chart file: an end line, then the file is closed. Later
// points are dropped, and the first of them is said on stderr. Safe to call
// more than once, and on nil.
func (c *ChartFile) Close() {
	if c == nil {
		return
	}
	c.f.mu.Lock()
	defer c.f.mu.Unlock()
	if !c.f.closed {
		c.f.emit(struct {
			End struct{} `json:"end"`
		}{}, true)
		c.f.close()
	}
}
