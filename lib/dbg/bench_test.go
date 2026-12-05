package dbg

import (
	"testing"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
)

// What dbg costs in a speed run, per call. Run them in a speed build (no
// tags), where aoc.Debugging() and aoc.DebugTag are false:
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

// A guarded log line whose value is made before the guard. Escape analysis
// runs before the dead branch is removed, so through Debugging() the slice
// still escapes and is allocated on the heap every step; through the
// DebugTag constant it stays on the stack.
func BenchmarkLogGuardedEscape(b *testing.B) {
	log := newLogger(aoc.Speed, nil)
	sum := 0
	for i := range b.N {
		q := make([]int, 2)
		q[0], q[1] = i, sum
		sum += q[0]
		if aoc.Debugging() {
			log.Debug("step", "queue", q)
		}
	}
	benchSink = sum
}

// The same, guarded with the constant.
func BenchmarkLogGuardedConst(b *testing.B) {
	log := newLogger(aoc.Speed, nil)
	sum := 0
	for i := range b.N {
		q := make([]int, 2)
		q[0], q[1] = i, sum
		sum += q[0]
		if aoc.DebugTag {
			log.Debug("step", "queue", q)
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
