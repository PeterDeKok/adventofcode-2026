//go:build !DRAW

package aoc

// DRAW is true in draw builds (the DRAW tag). It is a constant, so
// `if aoc.DRAW { … }` costs nothing in speed and debug builds.
const DRAW = false
