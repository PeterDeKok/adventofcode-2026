// Package aoc is the only package that knows about the aoc runner: the run
// mode and where a run may write files. Everything else asks here, so a
// change on the runner's side touches this package alone.
//
// The mode arrives twice. At build time as tags ({tags} in aoc.toml: none
// for speed, DEBUG for debug, DEBUG,DRAW for draw), which set the DEBUG and
// DRAW constants, so `if aoc.DEBUG { … }` is compiled away in a speed
// build. At run time as AOC_MODE, which Mode reads; it also covers a build
// made without the tags.
package aoc

import "os"

// RunMode is what a run is for.
type RunMode int

const (
	// Speed: the answer, as fast as possible; no debug output, no drawing.
	Speed RunMode = iota
	// Debug: logs on stderr and assertions.
	Debug
	// Draw: debug, plus drawings in frames files.
	Draw
)

func (m RunMode) String() string {
	switch m {
	case Debug:
		return "debug"
	case Draw:
		return "draw"
	}
	return "speed"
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
	switch {
	case DRAW:
		return Draw
	case DEBUG:
		return Debug
	}
	return Speed
}

// OutDir is the folder the runner keeps with the run ($AOC_OUT), or "" when
// there is none: benchmarks, and runs outside the runner.
func OutDir() string {
	return os.Getenv("AOC_OUT")
}
