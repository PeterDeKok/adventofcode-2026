package dbg

import (
	"testing"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
)

// What dbg costs in a speed run, per call. Run them in a speed build (no
// tags), where aoc.Debugging() is a constant false:
//
//	go test -run '^$' -bench . ./lib/dbg
var benchSink int

// The loop without any dbg call, to compare against.
func BenchmarkNoDebugging(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
	}
	benchSink = sum
}

// A guarded log line: compiled away in a speed build.
func BenchmarkLogGuarded(b *testing.B) {
	log := newLogger(aoc.Speed, nil)
	sum := 0
	for i := range b.N {
		sum += i
		if aoc.Debugging() {
			log.Debug("step", "n", i, "queue", sum)
		}
	}
	benchSink = sum
}

// An unguarded log line in speed: discarded, but the key/value pairs are
// still built (boxed into interfaces, which allocates for most values).
func BenchmarkLogUnguarded(b *testing.B) {
	log := newLogger(aoc.Speed, nil)
	sum := 0
	for i := range b.N {
		sum += i
		log.Debug("step", "n", i, "queue", sum)
	}
	benchSink = sum
}

// An assertion that holds, with no values.
func BenchmarkAssertBare(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		Assert(i >= 0, "non-negative")
	}
	benchSink = sum
}

// An assertion that holds, with values to report if it did not.
func BenchmarkAssertArgs(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		Assert(i >= 0, "non-negative", "i", i, "sum", sum)
	}
	benchSink = sum
}

// The same assertion, guarded.
func BenchmarkAssertGuarded(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		if aoc.Debugging() {
			Assert(i >= 0, "non-negative", "i", i, "sum", sum)
		}
	}
	benchSink = sum
}
