package draw_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

// What drawing costs outside a draw run, per call: the handles are nil
// there. They are package variables so the compiler cannot see that they
// are nil, as with the handle draw.Frames returns in a day. Run them in a
// speed build (no tags), where aoc.Drawing() and aoc.DrawTag are false:
//
//	go test -run '^$' -bench . ./lib/draw
var (
	nilFrames *draw.FramesFile
	nilChart  *draw.ChartFile
	benchGrid = [][]byte{
		[]byte(".........."), []byte("....#....."), []byte(".........."), []byte("..S......."),
		[]byte(".........."), []byte("......#..."), []byte(".........."), []byte(".........#"),
		[]byte("...#......"), []byte(".........."),
	}
	benchRows   = []string{"..........", "....#.....", "..S......."}
	benchHeat   = [][]int{{0, 1, 2, 3}, {4, 5, 6, 7}, {8, 9, 10, 11}}
	benchLabels = draw.LabelGrid("", [][]string{{"a", "b"}, {"", "c"}})
	benchSink   int
)

// The loop without any drawing, to compare against.
func BenchmarkNoDrawing(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
	}
	benchSink = sum
}

// A guarded call: compiled away in a speed build.
func BenchmarkFrameGuarded(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		if aoc.Drawing() {
			nilFrames.Frame(fmt.Sprintf("step %d", i), toRows(benchGrid))
		}
	}
	benchSink = sum
}

// An unguarded call on a nil handle, with arguments that cost nothing.
func BenchmarkFrameNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.Frame("step", benchRows)
	}
	benchSink = sum
}

// An unguarded call on a nil handle whose arguments still have to be
// built: a label and the rows.
func BenchmarkFrameNilBuilt(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.Frame(fmt.Sprintf("step %d", i), toRows(benchGrid))
	}
	benchSink = sum
}

// The grid passed as it is: nothing to build.
func BenchmarkFrameBytesNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.FrameBytes("step", benchGrid)
	}
	benchSink = sum
}

// The grid with timing options: they are plain values, nothing to build.
// A Highlight or Poly copies its cells, so guard those like a label.
func BenchmarkFrameBytesNilHold(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.FrameBytes("step", benchGrid, draw.Hold(2), draw.Fade(3))
	}
	benchSink = sum
}

func BenchmarkDefaultsNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.Defaults(draw.Hold(2))
	}
	benchSink = sum
}

// A heat frame on a nil handle: the grid as it is, like FrameBytes.
func BenchmarkHeatIntsNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.HeatInts("step", benchHeat)
	}
	benchSink = sum
}

// Labels made once (a static set, such as a grid of names) and passed to
// every frame: nothing is built per call.
func BenchmarkHeatIntsNilLabels(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.HeatInts("step", benchHeat, benchLabels)
	}
	benchSink = sum
}

// A Label made in the loop copies its cell, nil handle or not: guard it.
func BenchmarkFrameBytesNilLabel(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.FrameBytes("step", benchGrid, draw.Label("red", draw.P(i%10, 3), "S"))
	}
	benchSink = sum
}

func BenchmarkHeatBytesNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.HeatBytes("step", benchGrid)
	}
	benchSink = sum
}

// Heat with options, once per run in a day; here every iteration.
func BenchmarkHeatSetupNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.Heat(draw.Gray, draw.Range(0, 50), draw.ZeroOpaque)
	}
	benchSink = sum
}

func BenchmarkPaletteNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.Palette(nil)
	}
	benchSink = sum
}

func BenchmarkPointNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilChart.Point("queue", float64(i), float64(i*2))
	}
	benchSink = sum
}

// From a day's package, as the benchmarks are, a nil handle allocates
// nothing for timing options either: their slice stays on the stack.
func TestNilOptionsFromAnotherPackage(t *testing.T) {
	var f *draw.FramesFile
	if n := testing.AllocsPerRun(100, func() {
		f.Frame("x", benchRows, draw.Hold(2), draw.FadeFor(time.Second))
		f.FrameBytes("x", benchGrid, draw.HoldFor(time.Second), draw.Fade(3))
		f.FrameRunes("x", nil, draw.Hold(2))
		f.FrameCells("x", nil, draw.Fade(2))
		f.Defaults(draw.Hold(2), draw.Fade(1))
		f.HeatInts("x", benchHeat, benchLabels, draw.Hold(2))
		f.HeatBytes("x", benchGrid, benchLabels)
		f.HeatFloats("x", nil, draw.Fade(1), benchLabels)
		f.FrameBytes("x", benchGrid, benchLabels)
	}); n != 0 {
		t.Fatalf("%v allocations on nil", n)
	}
}

func toRows(grid [][]byte) []string {
	rows := make([]string, len(grid))
	for i, r := range grid {
		rows[i] = string(r)
	}
	return rows
}
