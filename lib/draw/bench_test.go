package draw_test

import (
	"fmt"
	"testing"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

// What drawing costs outside a draw run, per call: the handles are nil
// there. They are package variables so the compiler cannot see that they
// are nil, as with the handle draw.Frames returns in a day. Run them in a
// speed build (no tags), where aoc.Drawing() is a constant false:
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
	benchRows = []string{"..........", "....#.....", "..S......."}
	benchHeat = [][]int{{0, 1, 2, 3}, {4, 5, 6, 7}, {8, 9, 10, 11}}
	benchSink int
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

// A heat frame on a nil handle: the grid as it is, like FrameBytes.
func BenchmarkHeatIntsNil(b *testing.B) {
	sum := 0
	for i := range b.N {
		sum += i
		nilFrames.HeatInts("step", benchHeat)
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

func toRows(grid [][]byte) []string {
	rows := make([]string, len(grid))
	for i, r := range grid {
		rows[i] = string(r)
	}
	return rows
}
