package draw

import (
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// decoded is a frame read back from a frames file.
type decoded struct {
	n       int
	label   string
	rows    []string
	palette map[string]any

	// The defaults line in force, and the frame's own line: its marks,
	// hold and fade are on it and belong to it alone.
	defaults map[string]any
	line     map[string]any

	// A heat file's frame: its heat line and enc, and its cells decoded
	// from the rows, as integers (u, z) or float32 (f6).
	heat   map[string]any
	enc    string
	ints   [][]int64
	floats [][]float32
}

// decode plays a frames file the way the dashboard must: whole frames,
// deltas on top of the frame before, palettes and defaults for the frames
// after them.
// A file whose first line is a heat line is a heat file: its rows are
// characters like any other (deltas apply to them as text), and each
// frame's cells are decoded from them with the enc of the last whole
// frame.
func decode(t *testing.T, p string) (frames []decoded, end map[string]any) {
	t.Helper()
	var cur [][]rune
	var pal, heat, defs map[string]any
	isHeat, enc := false, ""
	for i, l := range lines(t, p) {
		if isHeat && l["frame"] != nil && l["enc"] == nil {
			t.Fatalf("line %d: a heat frame without enc", i)
		}
		if (!isHeat || l["delta"] != nil) && l["enc"] != nil {
			t.Fatalf("line %d: enc on %v", i, l)
		}
		switch {
		case l["heat"] != nil:
			if i > 0 && !isHeat {
				t.Fatalf("line %d: a heat line in a text file", i)
			}
			isHeat, heat = true, l["heat"].(map[string]any)
		case l["palette"] != nil:
			if !isHeat { // ignored in a heat file
				pal = l["palette"].(map[string]any)
			}
		case l["defaults"] != nil:
			defs = l["defaults"].(map[string]any)
		case l["frame"] != nil:
			if isHeat {
				enc = l["enc"].(string)
			}
			cur = nil
			for _, r := range l["frame"].([]any) {
				cur = append(cur, []rune(r.(string)))
			}
		case l["delta"] != nil:
			if cur == nil && i > 0 && frames == nil {
				t.Fatalf("line %d: a delta before any frame", i)
			}
			h := int(l["h"].(float64))
			next := make([][]rune, h)
			for j := range next {
				if j < len(cur) {
					next[j] = append([]rune(nil), cur[j]...)
				}
			}
			for _, e := range l["delta"].([]any) {
				e := e.([]any)
				row, col := int(e[0].(float64)), int(e[1].(float64))
				var text []rune
				for _, s := range e[2:] {
					switch s := s.(type) {
					case string:
						text = append(text, []rune(s)...)
					case []any:
						text = append(text, []rune(strings.Repeat(s[1].(string), int(s[0].(float64))))...)
					}
				}
				if col < 0 {
					next[row] = text
				} else {
					copy(next[row][col:], text)
				}
			}
			cur = next
		case l["end"] != nil:
			end = l["end"].(map[string]any)
			continue
		default:
			t.Fatalf("line %d: unknown %v", i, l)
		}
		if l["frame"] == nil && l["delta"] == nil {
			continue
		}
		f := decoded{n: int(l["n"].(float64)), palette: pal, defaults: defs, line: l}
		f.label, _ = l["label"].(string)
		for _, r := range cur {
			f.rows = append(f.rows, string(r))
		}
		if isHeat {
			f.palette, f.heat, f.enc = nil, heat, enc
			f.ints, f.floats = decodeHeat(t, f.rows, enc)
		}
		frames = append(frames, f)
	}
	return frames, end
}

// decodeHeat decodes heat rows per the format: k base-64 digits a cell,
// big-endian, as an unsigned integer (u), zigzag (z) or float32 bits (f6).
func decodeHeat(t *testing.T, rows []string, enc string) (ints [][]int64, floats [][]float32) {
	t.Helper()
	const digits = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	k, err := strconv.Atoi(enc[1:])
	if err != nil || k < 1 || k > 11 || !strings.Contains("uzf", enc[:1]) || (enc[0] == 'f' && k != 6) {
		t.Fatalf("enc %q", enc)
	}
	for _, r := range rows {
		if len(r)%k != 0 {
			t.Fatalf("a %s row of %d characters: %q", enc, len(r), r)
		}
		iRow, fRow := []int64{}, []float32{}
		for c := 0; c < len(r); c += k {
			var v uint64
			for _, d := range []byte(r[c : c+k]) {
				x := strings.IndexByte(digits, d)
				if x < 0 {
					t.Fatalf("%q is not a digit in %q", d, r)
				}
				v = v<<6 | uint64(x)
			}
			switch enc[0] {
			case 'u':
				iRow = append(iRow, int64(v))
			case 'z':
				iRow = append(iRow, int64(v>>1)^-int64(v&1))
			case 'f':
				if v>>32 != 0 {
					t.Fatalf("f6 cell over 32 bits: %q", r[c:c+k])
				}
				fRow = append(fRow, math.Float32frombits(uint32(v)))
			}
		}
		if enc[0] == 'f' {
			floats = append(floats, fRow)
		} else {
			ints = append(ints, iRow)
		}
	}
	return ints, floats
}

// grid is a w×h grid of '.' with a few changes per step, like most puzzles.
type grid struct{ cells [][]rune }

func newGrid(w, h int) *grid {
	g := &grid{}
	for range h {
		g.cells = append(g.cells, []rune(strings.Repeat(".", w)))
	}
	return g
}

func (g *grid) rows() []string {
	out := make([]string, len(g.cells))
	for i, r := range g.cells {
		out[i] = string(r)
	}
	return out
}

// asBytes is the grid as [][]byte (UTF-8, so a wide character is several).
func (g *grid) asBytes() [][]byte {
	out := make([][]byte, len(g.cells))
	for i, r := range g.cells {
		out[i] = []byte(string(r))
	}
	return out
}

// asCells is the grid as one string per cell.
func (g *grid) asCells() [][]string {
	out := make([][]string, len(g.cells))
	for i, r := range g.cells {
		for _, c := range r {
			out[i] = append(out[i], string(c))
		}
	}
	return out
}

func TestDeltasPlayBackExactly(t *testing.T) {
	dir := drawRun(t)
	g := Frames("grid")
	rng := rand.New(rand.NewSource(1))
	want := map[int][]string{}
	gr := newGrid(60, 30)
	for n := 1; n <= 200; n++ {
		switch n % 50 {
		case 10: // a rectangle, as d06 does
			for y := 5; y < 20; y++ {
				for x := 3; x < 50; x++ {
					gr.cells[y][x] = '#'
				}
			}
		case 20: // the shape changes: fewer, longer rows, and a wide character
			gr.cells = gr.cells[:25]
			gr.cells[2] = []rune(strings.Repeat("é", 70))
		case 30: // everything empty
			gr.cells = nil
		case 31:
			gr = newGrid(60, 30)
		default:
			for range 5 {
				if len(gr.cells) > 0 {
					y := rng.Intn(len(gr.cells))
					if len(gr.cells[y]) > 0 {
						gr.cells[y][rng.Intn(len(gr.cells[y]))] = rune("#O^7"[rng.Intn(4)])
					}
				}
			}
		}
		want[n] = gr.rows()
		label := fmt.Sprintf("step %d", n)
		switch n % 4 { // every grid shape, mixed: they share one encoder
		case 0:
			g.Frame(label, want[n])
		case 1:
			g.FrameRunes(label, gr.cells)
		case 2:
			g.FrameBytes(label, gr.asBytes())
		case 3:
			g.FrameCells(label, gr.asCells())
		}
	}
	g.Close()
	got, end := decode(t, filepath.Join(dir, "grid.jsonl"))
	if len(got) != 200 {
		t.Fatalf("%d frames", len(got))
	}
	for _, f := range got {
		if strings.Join(f.rows, "\n") != strings.Join(want[f.n], "\n") {
			t.Fatalf("frame %d differs:\n%q\nwant\n%q", f.n, f.rows, want[f.n])
		}
		if f.label != fmt.Sprintf("step %d", f.n) {
			t.Fatalf("frame %d label %q", f.n, f.label)
		}
	}
	if end["frames"] != 200.0 || end["written"] != 200.0 || end["dropped"] != 0.0 {
		t.Fatalf("end %v", end)
	}
	st, _ := os.Stat(filepath.Join(dir, "grid.jsonl"))
	full := 0
	for _, w := range want {
		full += len(strings.Join(w, "")) + 4*len(w)
	}
	if st.Size()*5 > int64(full) {
		t.Fatalf("%d bytes for %d bytes of frames: not compact", st.Size(), full)
	}
}

// A frame with escape codes (Paint) is always a whole frame, and the next
// one too: deltas count code points, which escapes would shift.
func TestPaintedFramesStayWhole(t *testing.T) {
	dir := drawRun(t)
	g := Frames("p")
	dots := strings.Repeat(".", 40)
	g.Frame("", []string{dots, dots})
	g.Frame("", []string{Paint("#", "red") + dots[1:], dots})
	g.Frame("", []string{"#" + dots[1:], dots})
	g.Frame("", []string{"#" + dots[1:], dots[1:] + "#"})
	g.Close()
	var kinds []string
	for _, l := range lines(t, filepath.Join(dir, "p.jsonl")) {
		for _, k := range []string{"frame", "delta", "end"} {
			if l[k] != nil {
				kinds = append(kinds, k)
			}
		}
	}
	if strings.Join(kinds, " ") != "frame frame frame delta end" {
		t.Fatalf("%v", kinds)
	}
}

func TestThinningKeepsTheStartAndTheEnd(t *testing.T) {
	dir := drawRun(t)
	old := Budget
	Budget = 64 << 10
	defer func() { Budget = old }()
	g := Frames("big")
	g.Palette(map[rune]string{'#': "gold"})
	const steps = 3000
	want := map[int][]string{}
	gr := newGrid(80, 40)
	rng := rand.New(rand.NewSource(2))
	for n := 1; n <= steps; n++ {
		for range 20 {
			y, x := rng.Intn(40), rng.Intn(80)
			gr.cells[y][x] = '#'
		}
		if n == steps-3 { // the run ends with an empty frame and a repeat
			gr = newGrid(80, 40)
		}
		want[n] = gr.rows()
		g.Frame("", want[n])
		if n == steps-5 {
			g.Palette(map[rune]string{'#': "red"}) // among the held-back frames
		}
	}
	g.Close()
	p := filepath.Join(dir, "big.jsonl")
	st, _ := os.Stat(p)
	if st.Size() > Budget+200 {
		t.Fatalf("%d bytes over a %d budget", st.Size(), Budget)
	}
	got, end := decode(t, p)
	for i, f := range got {
		if strings.Join(f.rows, "\n") != strings.Join(want[f.n], "\n") {
			t.Fatalf("frame %d differs", f.n)
		}
		if i > 0 && f.n <= got[i-1].n {
			t.Fatalf("frames out of order: %d after %d", f.n, got[i-1].n)
		}
	}
	for i := range keepFirst {
		if got[i].n != i+1 {
			t.Fatalf("first frames: %d at %d", got[i].n, i)
		}
	}
	last := got[len(got)-keepLast:]
	for i, f := range last {
		if f.n != steps-keepLast+1+i {
			t.Fatalf("last frames: %d at %d (%v)", f.n, i, last)
		}
	}
	if last[len(last)-1].palette["#"] != "red" || got[len(got)-keepLast].palette["#"] != "gold" {
		t.Fatalf("palette around the held frames: %v / %v", got[len(got)-keepLast].palette, last[len(last)-1].palette)
	}
	if end["frames"] != float64(steps) || end["written"] != float64(len(got)) || end["dropped"] != float64(steps-len(got)) {
		t.Fatalf("end %v, %d frames read", end, len(got))
	}
	if len(got) > steps/2 {
		t.Fatalf("%d of %d frames kept: no thinning", len(got), steps)
	}
}

// Close counts the palette lines among the held frames against what is
// left of the budget, not just the frames: a run whose frames fit but whose
// lines do not would hit the budget part-way and lose the last frames.
func TestCloseFitsHeldLinesInTheBudget(t *testing.T) {
	dir := drawRun(t)
	old := Budget
	Budget = 64 << 10
	defer func() { Budget = old }()
	g := Frames("lines")
	g.Frame("", []string{"#..."})
	big := func(c string) map[string]string { // about 4 KiB as a line
		p := map[string]string{}
		for r := 'A'; r < 'A'+150; r++ {
			p[string(r)] = c + "-" + strings.Repeat("x", 20)
		}
		return p
	}
	palA, palB := big("red"), big("blue")
	type paletteLine = struct {
		Palette map[string]string `json:"palette"`
	}
	g.f.mu.Lock()
	g.n = 4
	g.thinned = true
	g.held = []pending{
		{n: 2, rows: []string{".#.."}},
		{line: paletteLine{palA}},
		{n: 3, rows: []string{"..#."}},
		{line: paletteLine{palB}},
		{n: 4, rows: []string{"...#"}},
	}
	// Room for one palette and the frames, not for both palettes: the
	// frames alone (a few hundred bytes) fit many times over.
	g.f.written = Budget - 6<<10
	g.f.mu.Unlock()
	g.Close()

	got, end := decode(t, filepath.Join(dir, "lines.jsonl"))
	last := got[len(got)-1]
	if last.n != 4 || last.rows[0] != "...#" {
		t.Fatalf("last frame %d %v, want 4 [...#]", last.n, last.rows)
	}
	if last.palette["A"] != palB["A"] {
		t.Fatalf("last frame's palette %v, want %v", last.palette["A"], palB["A"])
	}
	if end["written"] != float64(len(got)) {
		t.Fatalf("end %v, %d frames read", end, len(got))
	}
}

// Frames after Close, and a second Close, do nothing; the first frame or
// point after Close is said once on stderr, per file.
func TestCloseEnds(t *testing.T) {
	dir := drawRun(t)
	g := Frames("c")
	g.Frame("", []string{"#"})
	g.Close()
	c := Chart("q")
	c.Point("s", 1, 1)
	c.Close()
	said := stderrOf(t, func() {
		g.Close()
		g.Frame("", []string{"."})
		g.Palette(nil)
		Frames("c").FrameBytes("", [][]byte{[]byte(".")}) // the same, closed file
		c.Point("s", 2, 2)
		c.Close()
		Chart("q").Point("s", 3, 3)
	})
	want := "draw: c.jsonl is closed; frames sent to it after Close are dropped\n" +
		"draw: q.jsonl is closed; points sent to it after Close are dropped\n"
	if said != want {
		t.Fatalf("stderr %q, want %q", said, want)
	}
	if n := len(lines(t, filepath.Join(dir, "c.jsonl"))); n != 2 {
		t.Fatalf("frames: %d lines", n)
	}
	if n := len(lines(t, filepath.Join(dir, "q.jsonl"))); n != 2 {
		t.Fatalf("chart: %d lines", n)
	}
	var nilF *FramesFile
	var nilC *ChartFile
	nilF.Close()
	nilC.Close()
}

// stderrOf runs fn and returns what it wrote on stderr.
func stderrOf(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = old }()
	fn()
	_ = w.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// FrameBytes, FrameRunes and FrameCells make the same frame as Frame with
// the rows; an empty or nil grid is an empty frame.
func TestFrameGrids(t *testing.T) {
	dir := drawRun(t)
	g := Frames("shapes")
	g.FrameBytes("bytes", [][]byte{[]byte("#."), []byte(".#")})
	g.FrameRunes("runes", [][]rune{[]rune("é."), []rune(".é")})
	g.FrameCells("cells", [][]string{{"1", "10", "."}, {}, {"", "#"}})
	g.FrameBytes("", nil)
	g.FrameCells("", [][]string{})
	g.Close()
	got, _ := decode(t, filepath.Join(dir, "shapes.jsonl"))
	want := [][]string{{"#.", ".#"}, {"é.", ".é"}, {"110.", "", "#"}, nil, nil}
	if len(got) != len(want) {
		t.Fatalf("%d frames", len(got))
	}
	for i, f := range got {
		if strings.Join(f.rows, "|") != strings.Join(want[i], "|") || len(f.rows) != len(want[i]) {
			t.Errorf("frame %d: %q, want %q", f.n, f.rows, want[i])
		}
	}
}

// Every method on a nil handle returns before it builds anything: no
// allocations, whatever the grid.
func TestNilHandlesDoNotAllocate(t *testing.T) {
	var f *FramesFile
	var c *ChartFile
	b := [][]byte{[]byte("#..#"), []byte(".##.")}
	r := [][]rune{[]rune("#..#")}
	s := [][]string{{"#", "."}}
	rows := []string{"#..#"}
	ints := [][]int{{1, -2}, {3}}
	floats := [][]float64{{0.5, 2}}
	if n := testing.AllocsPerRun(100, func() {
		f.Frame("x", rows)
		f.FrameBytes("x", b)
		f.FrameRunes("x", r)
		f.FrameCells("x", s)
		f.FrameBytes("x", b, Hold(2), FadeFor(time.Second)) // timing options build nothing
		f.Defaults(Hold(2))
		f.Palette(nil)
		f.Heat(Gray, Range(0, 50), ZeroOpaque)
		f.HeatBytes("x", b)
		f.HeatInts("x", ints)
		f.HeatFloats("x", floats)
		f.HeatInts("x", ints, Hold(2), Fade(1)) // the opts slice stays on the stack
		f.HeatBytes("x", b, Hold(2))
		f.HeatFloats("x", floats, Fade(1))
		c.Point("s", 1, 2)
	}); n != 0 {
		t.Fatalf("%v allocations on nil", n)
	}
}
