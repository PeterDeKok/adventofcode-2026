// Package aoc tells a solution which mode it runs in, so it can skip debug
// and drawing work when it is not wanted. Guard such code with
// `if aoc.Debugging() { ... }` or `if aoc.Drawing() { ... }`; use Mode for
// the mode at run time and OutDir for the folder a run may write files to.
// lib/README.md shows how aoc, dbg and draw fit together in a day.
//
// It is the only package that knows about the aoc runner: the run
// mode and where a run may write files. Everything else asks here, so a
// change on the runner's side touches this package alone.
//
// The mode arrives twice. At build time as tags ({tags} in aoc.toml: none
// for speed, DEBUG for debug, DEBUG,DRAW for draw), which Debugging and
// Drawing report, so `if aoc.Debugging() { /* ... */ }` is compiled away in a speed
// build. At run time as AOC_MODE, which Mode reads; it also covers a build
// made without the tags.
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

func (m RunMode) String() string {
	switch m {
	case Speed:
		return "speed"
	case Debug:
		return "debug"
	case Draw:
		return "draw"
	default:
		panic(fmt.Errorf("invalid run mode: %d", m))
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

// Debugging reports whether this is a debug or draw build (the DEBUG tag).
// The tag is a constant behind it and the call is inlined, so
// `if aoc.Debugging() { /* ... */ }` costs nothing in a speed build. It is a
// function so editors don't flag the condition as always true or false.
func Debugging() bool { return debugTag }

// Drawing reports whether this is a draw build (the DRAW tag). Like
// Debugging, `if aoc.Drawing() { /* ... */ }` costs nothing in speed and debug
// builds.
func Drawing() bool { return drawTag }

// OutDir is the folder the runner keeps with the run ($AOC_OUT), or "" when
// there is none: benchmarks, and runs outside the runner.
func OutDir() string {
	return os.Getenv("AOC_OUT")
}
