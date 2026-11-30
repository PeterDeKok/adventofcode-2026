package dbg

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
)

func TestLogIsJSONInDebugAndSilentInSpeed(t *testing.T) {
	var b bytes.Buffer
	newLogger(aoc.Debug, &b).Debug("visited", "x", 3, "y", 4)
	var line map[string]any
	if err := json.Unmarshal(b.Bytes(), &line); err != nil {
		t.Fatalf("not one JSON line: %q", b.String())
	}
	if line["msg"] != "visited" || line["level"] != "DEBUG" || line["x"] != 3.0 {
		t.Fatalf("%v", line)
	}

	b.Reset()
	newLogger(aoc.Speed, &b).Error("never")
	if b.Len() != 0 {
		t.Fatalf("speed wrote %q", b.String())
	}
}

func TestAssert(t *testing.T) {
	t.Setenv("AOC_MODE", "debug")
	Assert(true, "fine")
	defer func() {
		r := recover()
		if s, _ := r.(string); !strings.Contains(s, "assertion failed: in bounds x=5 max=4") {
			t.Fatalf("panic %v", r)
		}
	}()
	Assert(false, "in bounds", "x", 5, "max", 4)
	t.Fatal("no panic")
}

func TestAssertIsSilentInSpeed(t *testing.T) {
	if aoc.Debugging() {
		t.Skip("a DEBUG build always asserts")
	}
	t.Setenv("AOC_MODE", "speed")
	Assert(false, "ignored")
}
