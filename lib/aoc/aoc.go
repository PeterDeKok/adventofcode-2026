// Package aoc tells a solution which mode it runs in, so it can skip debug
// and drawing work when it is not wanted. Guard such code with
// `if aoc.Debugging() { ... }` or `if aoc.Drawing() { ... }`; use Mode for
// the mode at run time and OutDir for the folder a run may write files to.
// Sample and Param tell a run on a sample from one on the real input, and
// give it the sample's constants (`steps := aoc.Param("steps", 64)`).
// lib/README.md shows how aoc, dbg and draw fit together in a day.
//
// It is the only package that knows about the aoc runner: the run mode,
// where a run may write files and the sample's params. Everything else asks here, so a
// change on the runner's side touches this package alone.
//
// The mode arrives twice. At build time as tags ({tags} in aoc.toml: none
// for speed, DEBUG for debug, DEBUG,DRAW for draw), which DebugTag and
// DrawTag hold and Debugging and Drawing report, so the code behind
// `if aoc.Debugging() { /* ... */ }` is left out of a speed build. At run
// time as AOC_MODE, which Mode reads; it also covers a build made without
// the tags.
package aoc

import (
	"fmt"
	"os"
)

// RunMode is what a run is for.
type RunMode int

const (
	// Speed mode should get to the answer as fast as possible; no debug output, no drawing.
	Speed RunMode = iota
	// Debug mode can log on stderr and run assertions.
	Debug
	// Draw mode is Debug mode, plus drawings to frames files.
	Draw
)

// String is the mode's name as AOC_MODE spells it, or RunMode(n) for a
// value that is not a mode.
func (m RunMode) String() string {
	switch m {
	case Speed:
		return "speed"
	case Debug:
		return "debug"
	case Draw:
		return "draw"
	default:
		return fmt.Sprintf("RunMode(%d)", int(m))
	}
}

// Mode is the run's mode: AOC_MODE when the runner set it, else what the
// build tags say (a binary run by hand).
func Mode() RunMode {
	switch os.Getenv("AOC_MODE") {
	case "speed":
		return Speed
	case "debug":
		return Debug
	case "draw":
		return Draw
	}

	if Drawing() {
		return Draw
	}
	if Debugging() {
		return Debug
	}
	return Speed
}

// Debugging reports whether this is a debug or draw build: DebugTag, behind
// a function so editors don't flag `if aoc.Debugging()` as always true or
// false. The block it guards is left out of a speed build, but not for
// free: the compiler removes it only after escape analysis and inlining
// have run, so a value the block uses can still be moved to the heap, and
// the block still counts toward the enclosing function's inline budget.
// In a hot or small function, guard with `if aoc.DebugTag` instead.
func Debugging() bool { return DebugTag }

// Drawing reports whether this is a draw build: DrawTag, behind a function
// like Debugging and with the same cost in speed and debug builds. In a hot
// or small function, guard with `if aoc.DrawTag` instead.
func Drawing() bool { return DrawTag }

// OutDir is the folder the runner keeps with the run ($AOC_OUT), or "" when
// there is none: benchmarks, and runs outside the runner.
func OutDir() string {
	return os.Getenv("AOC_OUT")
}
