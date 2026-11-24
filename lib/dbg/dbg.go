// Package dbg is debug output: log lines on stderr and assertions, both
// silent in a speed run.
//
// Logs are JSON lines (slog), which the dashboard shows as a table with
// level filters; plain writes to stderr still work next to them, they just
// show in the output tab instead. In a hot loop, guard calls with
// `if aoc.DEBUG { … }`: the call does nothing in speed, but its arguments
// are still computed unless the guard compiles it away.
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
// and draw runs; in a speed run it does nothing.
func Assert(ok bool, msg string, args ...any) {
	if ok || !aoc.DEBUG && aoc.Mode() == aoc.Speed {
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
			fmt.Fprintf(&b, " %v=%v", args[i], args[i+1])
		} else {
			fmt.Fprintf(&b, " %v", args[i])
		}
	}
	return b.String()
}
