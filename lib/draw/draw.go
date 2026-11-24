// Package draw writes drawings for the dashboard: frames files (a grid or
// any rows of text, played as an animation, in colour) and chart files
// (numbers over a run, one line per series). Both are JSON lines in the
// run's folder ($AOC_OUT), one file per handle.
//
// Drawing only happens in a draw run with a run folder; everywhere else
// the handles are nil and every method on them does nothing, so drawing code
// needs no checks of its own. It never fails a solution either: the first
// error is said once on stderr and that file stops. Guard costly drawing
// with `if aoc.DRAW { … }` so a speed build does not even compute the rows.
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
	off     bool // stopped: an error, or the budget
}

var (
	filesMu sync.Mutex
	files   = map[string]*file{}
)

// open returns the file for name, or nil when there is nothing to draw to
// (not a draw run, no run folder) or name is unusable. A name opens one
// file per run; asking again returns the same one.
func open(name, kind string) *file {
	if !aoc.DRAW && aoc.Mode() != aoc.Draw {
		return nil
	}
	dir := aoc.OutDir()
	if dir == "" {
		return nil
	}
	if !validName.MatchString(name) {
		fmt.Fprintf(os.Stderr, "draw: %q is not a file name (letters, digits, - and _); nothing drawn\n", name)
		return nil
	}
	filesMu.Lock()
	defer filesMu.Unlock()
	if f, ok := files[name]; ok {
		if f.kind != kind {
			fmt.Fprintf(os.Stderr, "draw: %s is a %s file already; nothing drawn as %s\n", f.name, f.kind, kind)
			return nil
		}
		return f
	}
	f := &file{name: name + ".jsonl", kind: kind}
	fh, err := os.OpenFile(filepath.Join(dir, f.name), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "draw: %v; nothing drawn to %s\n", err, f.name)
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
	if f.off {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		f.stop(fmt.Sprintf("draw: %s: %v; later lines are dropped", f.name, err))
		return
	}
	b = append(b, '\n')
	if f.written+int64(len(b)) > Budget {
		f.stop(fmt.Sprintf("draw: %s reached its budget (%d MiB); later lines are dropped", f.name, Budget>>20))
		return
	}
	if _, err := f.f.Write(b); err != nil {
		f.stop(fmt.Sprintf("draw: %s: %v; later lines are dropped", f.name, err))
		return
	}
	f.written += int64(len(b))
}

func (f *file) stop(why string) {
	f.off = true
	fmt.Fprintln(os.Stderr, why)
}

// FramesFile is a frames file: rows of text per frame, played in the run's
// draw tab. Nil outside a draw run; every method on nil does nothing.
type FramesFile struct{ f *file }

// Frames opens $AOC_OUT/<name>.jsonl for frames (letters, digits, - and
// _). It returns nil when nothing is drawn: not a draw run, or no run
// folder. The same name returns the same file.
func Frames(name string) *FramesFile {
	f := open(name, "frames")
	if f == nil {
		return nil
	}
	return &FramesFile{f: f}
}

// Palette colours the frames after it by character: '#' → "green". Colours
// are CSS names or hex ("#e06c75"), the ANSI colour names, or "dim" and
// "bold". A colour in a row itself (Paint) wins over the palette. An empty
// or nil palette ends the previous one.
func (fr *FramesFile) Palette(p map[rune]string) {
	if fr == nil {
		return
	}
	m := make(map[string]string, len(p))
	for r, c := range p {
		m[string(r)] = c
	}
	fr.f.line(struct {
		Palette map[string]string `json:"palette"`
	}{m})
}

// Frame adds one frame: rows top to bottom (Paint for colour inside them)
// and an optional label, shown with the frame ("step 12").
func (fr *FramesFile) Frame(label string, rows []string) {
	if fr == nil {
		return
	}
	if rows == nil {
		rows = []string{}
	}
	fr.f.line(struct {
		Frame []string `json:"frame"`
		Label string   `json:"label,omitempty"`
	}{rows, label})
}

// ChartFile is a chart file: points per named series, drawn as lines in
// the run's draw tab. Nil outside a draw run; every method on nil does
// nothing.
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
// draws the queue's length over the steps.
func (c *ChartFile) Point(series string, x, y float64) {
	if c == nil {
		return
	}
	c.f.line(struct {
		X      float64 `json:"x"`
		Y      float64 `json:"y"`
		Series string  `json:"series,omitempty"`
	}{x, y, series})
}
