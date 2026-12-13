// Package dbg is debug output for a solution: Log for log lines on stderr,
// Assert for invariants. Both work in debug and draw runs and are silent in
// a speed run, except that a DEBUG build always asserts (see Assert).
// lib/README.md shows them in a whole day.
//
// Log is a *slog.Logger: dbg.Log.Debug("step", "n", n). Assert panics
// with its message and key/value pairs: dbg.Assert(x < w, "in bounds", "x", x).
//
// Logs are JSON lines (slog), which the dashboard shows as a table with
// level filters; plain writes to stderr still work next to them, they just
// show in the output tab instead.
//
// In a speed build the calls still evaluate their arguments. Log discards
// the line and Assert returns at once, but Go computes every argument
// before the call: the condition, and each key/value pair, boxed into an
// interface (an allocation for most values). An unguarded dbg.Log.Debug
// with two values costs about 20 ns and an allocation per call, even
// discarded; no wrapper can avoid that, as the arguments exist before any
// code in it runs. So guard dbg.Log in hot loops: in a speed build the
// guard leaves the call and its arguments out. Use `if aoc.DebugTag` there:
// `if aoc.Debugging()` drops the call only after escape analysis, so a value
// made before the guard and logged in it is still put on the heap (about
// 10 ns and an allocation per step for a small slice). An Assert with only
// a cheap condition is close to free unguarded at run time (the passing
// case is inlined), but that inlined call costs about 64 of the caller's
// inline budget of 80: one unguarded Assert can stop a small helper from
// being inlined (a helper of cost 26 goes to 97), so in a small hot helper
// guard it with `if aoc.DebugTag` as well, which keeps the helper as cheap
// as without it in a speed build. One with values costs like Log and wants
// the same guard in a hot loop.
package dbg

import (
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
)

// Log writes JSON log lines to stderr in debug and draw runs, from level
// Debug up, and discards everything in a speed run.
var Log = newLogger(aoc.Mode(), os.Stderr)

func newLogger(m aoc.RunMode, w io.Writer) *slog.Logger {
	if m == aoc.Speed {
		return slog.New(slog.DiscardHandler)
	}
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

// Assert panics with msg and the key/value args when ok is false, in debug
// and draw runs, and in any run of a DEBUG build: with the DEBUG tag it
// panics even when AOC_MODE=speed. Only a speed run of a build without the
// tag ignores a failure. When ok is true it returns at once, and that check
// is inlined into the caller; but ok and args are computed before the
// call, and the inlined call takes most of the caller's inline budget, see
// the package doc.
func Assert(ok bool, msg string, args ...any) {
	if ok {
		return
	}
	failed(msg, args)
}

// failed is Assert for a condition that does not hold.
func failed(msg string, args []any) {
	if !aoc.Debugging() && aoc.Mode() == aoc.Speed {
		return
	}
	panic(assertion(msg, args))
}

func assertion(msg string, args []any) string {
	var b strings.Builder
	b.WriteString("assertion failed: ")
	b.WriteString(msg)
	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			_, _ = fmt.Fprintf(&b, " %v=%v", args[i], args[i+1])
		} else {
			_, _ = fmt.Fprintf(&b, " %v", args[i])
		}
	}

	logArgs := make([]any, 2+len(args))
	logArgs[0] = "asert-msg"
	logArgs[1] = msg
	copy(logArgs[2:], args)
	Log.Error("assertion failed", logArgs...)

	return b.String()
}
