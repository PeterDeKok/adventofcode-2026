//go:build !DEBUG

package aoc

// DebugTag is whether this build has the DEBUG tag. Read it through
// Debugging when escape analysis and inlining don't matter: most editors flag
// a branch on the tag itself as always true or false. See Debugging for the cost.
const DebugTag = false
