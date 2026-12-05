//go:build !DRAW

package aoc

// DrawTag is whether this build has the DRAW tag. Read it through
// Drawing when escape analysis and inlining don't matter: most editors flag
// a branch on the tag itself as always true or false. See Drawing for the cost.
const DrawTag = false
