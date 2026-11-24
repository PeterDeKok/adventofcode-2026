//go:build !DEBUG

package aoc

// DEBUG is true in debug and draw builds (the DEBUG tag). It is a constant,
// so `if aoc.DEBUG { … }` costs nothing in a speed build.
const DEBUG = false
