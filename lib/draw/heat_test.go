package draw

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// sameInts reports whether a decoded heat frame holds exactly grid.
func sameInts[T byte | int](got [][]int64, grid [][]T) bool {
	if len(got) != len(grid) {
		return false
	}
	for y, row := range grid {
		if len(got[y]) != len(row) {
			return false
		}
		for x, v := range row {
			if got[y][x] != int64(v) {
				return false
			}
		}
	}
	return true
}

func copyGrid[T any](g [][]T) [][]T {
	out := make([][]T, len(g))
	for i, r := range g {
		out[i] = slices.Clone(r)
	}
	return out
}

// kinds lists a file's lines by kind: heat, palette, frame, delta, end.
func kinds(t *testing.T, p string) []string {
	t.Helper()
	var out []string
	for _, l := range lines(t, p) {
		for _, k := range []string{"heat", "palette", "frame", "delta", "end"} {
			if l[k] != nil {
				out = append(out, k)
			}
		}
	}
	return out
}

// Bytes are u1 while every value is below 64, then u2 for good.
func TestHeatBytesRoundTrip(t *testing.T) {
	dir := drawRun(t)
	f := Frames("bytes")
	rng := rand.New(rand.NewSource(3))
	g := make([][]byte, 30)
	for y := range g {
		g[y] = make([]byte, 50)
	}
	want := map[int][][]byte{}
	for n := 1; n <= 60; n++ {
		for range 6 {
			v := byte(rng.Intn(64))
			if n >= 30 && n < 40 {
				v = byte(rng.Intn(256))
			}
			if n >= 40 { // small again: the enc stays u2
				v = byte(rng.Intn(10))
			}
			g[rng.Intn(30)][rng.Intn(50)] = v
		}
		if n == 30 {
			g[0][0] = 255
		}
		want[n] = copyGrid(g)
		f.HeatBytes(fmt.Sprintf("step %d", n), g)
	}
	f.Close()
	p := filepath.Join(dir, "bytes.jsonl")
	got, end := decode(t, p)
	if len(got) != 60 || end["written"] != 60.0 {
		t.Fatalf("%d frames, end %v", len(got), end)
	}
	for _, fr := range got {
		if !sameInts(fr.ints, want[fr.n]) {
			t.Fatalf("frame %d differs", fr.n)
		}
		if wantEnc := map[bool]string{true: "u1", false: "u2"}[fr.n < 30]; fr.enc != wantEnc {
			t.Fatalf("frame %d: enc %s, want %s", fr.n, fr.enc, wantEnc)
		}
		if fr.label != fmt.Sprintf("step %d", fr.n) || fr.heat["scale"] != "gyr" || fr.heat["zero"] != "clear" {
			t.Fatalf("frame %d: label %q, heat %v", fr.n, fr.label, fr.heat)
		}
	}
	k := kinds(t, p)
	if k[0] != "heat" || k[1] != "frame" || slices.Index(k, "delta") < 0 {
		t.Fatalf("lines %v", k)
	}
	if k[30] != "frame" { // line 31 is frame 30, where u2 starts: a whole frame
		t.Fatalf("frame 30 is a %s", k[30])
	}
}

// Ints: values outgrow k = 1 and k = 2, a negative value turns up mid-run
// (u becomes z), rows are ragged and empty, and the grid changes shape. The
// enc never goes back, and every frame decodes exactly.
func TestHeatIntsRoundTrip(t *testing.T) {
	dir := drawRun(t)
	f := Frames("ints")
	rng := rand.New(rand.NewSource(4))
	g := [][]int{make([]int, 40), {}, make([]int, 7), make([]int, 40), nil, make([]int, 33)}
	want := map[int][][]int{}
	wantEnc := map[int]string{}
	enc := "u1"
	for n := 1; n <= 120; n++ {
		hi := 64
		switch {
		case n >= 80:
			hi = 1 << 20
		case n >= 40:
			hi = 4096
		case n >= 20:
			hi = 1000
		}
		for range 5 {
			if len(g) == 0 {
				break
			}
			y := rng.Intn(len(g))
			if len(g[y]) > 0 {
				g[y][rng.Intn(len(g[y]))] = rng.Intn(hi)
			}
		}
		switch n {
		case 20:
			g[0][0], enc = 100, "u2"
		case 40:
			g[0][1], enc = 4095, "u2" // still fits
		case 41:
			g[0][2], enc = 4096, "u3"
		case 60:
			g[3][5], enc = -1, "z3" // 4096 → 8192 zigzagged: still 3 digits
		case 61:
			g[3][5] = 7 // no negatives left: still z
		case 70:
			g = append(g, []int{1, 2, 3}) // another row
		case 71:
			g = g[:3] // fewer rows
		case 72:
			g = append(g, make([]int, 40), nil, []int{-5})
		case 80:
			g[0][0], enc = 1<<20, "z4" // 2^21 zigzagged
		case 100:
			g[2][0], enc = math.MinInt64, "z11"
		case 101:
			g[2][1] = math.MaxInt64
		case 110:
			g = nil
		case 111:
			g = [][]int{{}, {0}}
		}
		want[n], wantEnc[n] = copyGrid(g), enc
		f.HeatInts("", g)
	}
	f.Close()
	got, _ := decode(t, filepath.Join(dir, "ints.jsonl"))
	if len(got) != 120 {
		t.Fatalf("%d frames", len(got))
	}
	for _, fr := range got {
		if !sameInts(fr.ints, want[fr.n]) {
			t.Fatalf("frame %d (%s) differs:\n%v\nwant\n%v", fr.n, fr.enc, fr.ints, want[fr.n])
		}
		if fr.enc != wantEnc[fr.n] {
			t.Fatalf("frame %d: enc %s, want %s", fr.n, fr.enc, wantEnc[fr.n])
		}
	}
	if k := kinds(t, filepath.Join(dir, "ints.jsonl")); strings.Count(strings.Join(k, " "), "delta") < 60 {
		t.Fatalf("few deltas: %v", k)
	}
}

func TestHeatFloatsRoundTrip(t *testing.T) {
	dir := drawRun(t)
	f := Frames("floats")
	g := [][]float64{
		{0, 0.5, -0.25, 1e-30, 3.4e38, math.Copysign(0, -1)},
		{math.NaN(), math.Inf(1), math.Inf(-1)},
		{},
		{math.Pi, -math.E, 1e300}, // 1e300 is +Inf as a float32
	}
	want := map[int][][]float64{}
	for n := 1; n <= 20; n++ {
		g[0][1] = float64(n) / 3
		if n == 10 {
			g[3] = append(g[3], 42)
		}
		want[n] = copyGrid(g)
		f.HeatFloats(fmt.Sprint(n), g)
	}
	f.Close()
	got, _ := decode(t, filepath.Join(dir, "floats.jsonl"))
	if len(got) != 20 {
		t.Fatalf("%d frames", len(got))
	}
	for _, fr := range got {
		w := want[fr.n]
		if fr.enc != "f6" || len(fr.floats) != len(w) {
			t.Fatalf("frame %d: %s, %d rows", fr.n, fr.enc, len(fr.floats))
		}
		for y := range w {
			if len(fr.floats[y]) != len(w[y]) {
				t.Fatalf("frame %d row %d: %v", fr.n, y, fr.floats[y])
			}
			for x, v := range w[y] {
				if math.Float32bits(fr.floats[y][x]) != math.Float32bits(float32(v)) {
					t.Fatalf("frame %d (%d,%d): %v, want %v", fr.n, y, x, fr.floats[y][x], float32(v))
				}
			}
		}
	}
}

// The heat line: Heat's options, or the default before the first frame.
func TestHeatLine(t *testing.T) {
	dir := drawRun(t)
	a := Frames("a")
	a.Heat(Gray, Range(0, 50), ZeroOpaque)
	a.HeatInts("", [][]int{{1}})
	a.Heat(GreenYellowRed) // a new heat line for the frames after it
	a.HeatInts("", [][]int{{2}})
	a.Close()
	b := Frames("b")
	b.HeatBytes("", [][]byte{{1}})
	b.Close()
	var said string
	said = stderrOf(t, func() {
		c := Frames("c")
		c.Heat(Gray, Range(5, 5))
		c.Close()
	})
	read := func(name string) string {
		s, _ := os.ReadFile(filepath.Join(dir, name+".jsonl"))
		return string(s)
	}
	if got, want := read("a"), `{"heat":{"scale":"gray","min":0,"max":50,"zero":"scale"}}
{"frame":["B"],"n":1,"enc":"u1"}
{"heat":{"scale":"gyr","zero":"clear"}}
{"frame":["C"],"n":2,"enc":"u1"}
`; !strings.HasPrefix(got, want) {
		t.Fatalf("a:\n%s", got)
	}
	if got := strings.SplitAfter(read("b"), "\n")[0]; got != `{"heat":{"scale":"gyr","zero":"clear"}}`+"\n" {
		t.Fatalf("b: %s", got)
	}
	if got := strings.SplitAfter(read("c"), "\n")[0]; got != `{"heat":{"scale":"gray","zero":"clear"}}`+"\n" {
		t.Fatalf("c: %s", got)
	}
	if said != "draw: c.jsonl: a heat Range needs finite lo < hi; the viewer picks the range\n" {
		t.Fatalf("stderr %q", said)
	}
}

// A file is text or heat: the other kind is dropped, said once per file.
func TestHeatAndTextDoNotMix(t *testing.T) {
	dir := drawRun(t)
	said := stderrOf(t, func() {
		tx := Frames("text")
		tx.Frame("", []string{"#."})
		tx.HeatInts("", [][]int{{1}})
		tx.Heat(Gray)
		tx.HeatBytes("", [][]byte{{1}})
		tx.Frame("", []string{".#"})
		tx.Close()

		pal := Frames("pal") // a palette makes a text file too
		pal.Palette(map[rune]string{'#': "red"})
		pal.HeatFloats("", [][]float64{{1}})
		pal.Close()

		ht := Frames("heat")
		ht.HeatInts("", [][]int{{1}})
		ht.Frame("", []string{"#."})
		ht.Palette(nil)
		ht.FrameBytes("", [][]byte{{'#'}})
		ht.HeatInts("", [][]int{{2}})
		ht.Close()
	})
	want := "draw: text.jsonl holds text frames; heat frames sent to it are dropped\n" +
		"draw: pal.jsonl holds text frames; heat frames sent to it are dropped\n" +
		"draw: heat.jsonl holds heat frames; text frames, palettes and defaults sent to it are dropped\n"
	if said != want {
		t.Fatalf("stderr %q, want %q", said, want)
	}
	for name, want := range map[string]string{
		"text": "frame frame end", // tiny frames: whole ones are cheaper
		"pal":  "palette end",
		"heat": "heat frame frame end",
	} {
		if got := strings.Join(kinds(t, filepath.Join(dir, name+".jsonl")), " "); got != want {
			t.Errorf("%s: %s, want %s", name, got, want)
		}
	}
}

// Heat frames take labels, on keyframes and deltas alike (an empty delta
// when only the labels changed), from all three calls. Every other frame
// option is dropped, said once per file on stderr; the frame itself and
// its labels still go out.
func TestHeatLabels(t *testing.T) {
	dir := drawRun(t)
	var f *FramesFile
	said := stderrOf(t, func() {
		f = Frames("hl")
		g := [][]int{make([]int, 30), make([]int, 30)}
		f.HeatInts("one", g, Labels("", L(0, 1, "17"), L(1, 2, "")), LabelGrid("red", [][]string{{"a"}, {"", "b"}}))
		f.HeatInts("", g, Label("white", P(1, 1), "x"), Highlight("red", P(0, 0)), Hold(3), FadeFor(time.Second))
		g[0][3] = 5
		f.HeatInts("", g, Poly("cyan", P(0, 0), P(1, 1)), Label("", P(0, 3), "five"))
		f.HeatInts("", g, Label("", P(0, 0), "")) // nothing left: nothing added, nothing dropped
		f.Close()

		b := Frames("hb")
		b.HeatBytes("", [][]byte{{1, 2}}, Hold(2), Label("", P(0, 1), "2"))
		b.Close()
		fl := Frames("hf")
		fl.HeatFloats("", [][]float64{{0.5}}, Label("", P(0, 0), "½"))
		fl.Close()
	})
	want := "draw: hl.jsonl holds heat frames; frame options other than labels sent with them are dropped\n" +
		"draw: hb.jsonl holds heat frames; frame options other than labels sent with them are dropped\n"
	if said != want {
		t.Fatalf("stderr %q, want %q", said, want)
	}
	read := func(name string) []string {
		b, _ := os.ReadFile(filepath.Join(dir, name+".jsonl"))
		return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	}
	zeros := strings.Repeat("A", 30)
	for name, want := range map[string][]string{
		"hl": {
			`{"heat":{"scale":"gyr","zero":"clear"}}`,
			`{"frame":["` + zeros + `","` + zeros + `"],"n":1,"enc":"u1","label":"one","labels":[{"cells":[[0,1,"17"]]},{"cells":[[0,0,"a"],[1,1,"b"]],"style":"red"}]}`,
			`{"delta":[],"h":2,"n":2,"labels":[{"cells":[[1,1,"x"]],"style":"white"}]}`,
			`{"delta":[[0,3,"F"]],"h":2,"n":3,"labels":[{"cells":[[0,3,"five"]]}]}`,
			`{"delta":[],"h":2,"n":4}`,
			`{"end":{"frames":4,"written":4,"dropped":0}}`,
		},
		"hb": {
			`{"heat":{"scale":"gyr","zero":"clear"}}`,
			`{"frame":["BC"],"n":1,"enc":"u1","labels":[{"cells":[[0,1,"2"]]}]}`,
			`{"end":{"frames":1,"written":1,"dropped":0}}`,
		},
		"hf": {
			`{"heat":{"scale":"gyr","zero":"clear"}}`,
			`{"frame":["A_AAAA"],"n":1,"enc":"f6","labels":[{"cells":[[0,0,"½"]]}]}`,
			`{"end":{"frames":1,"written":1,"dropped":0}}`,
		},
	} {
		if got := read(name); strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s:\n%s\nwant\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	frames, _ := decode(t, filepath.Join(dir, "hl.jsonl"))
	if len(frames) != 4 || frames[3].ints[0][3] != 5 {
		t.Fatalf("%v", frames)
	}
}

// Heat frames are thinned like text frames: the heat line first, the first
// frames and the last keepLast always, and an enc change among the frames
// Close writes still starts with a whole frame.
func TestHeatThinningKeepsTheStartAndTheEnd(t *testing.T) {
	dir := drawRun(t)
	old := Budget
	Budget = 64 << 10
	defer func() { Budget = old }()
	f := Frames("big")
	f.Heat(GreenYellowRed, Range(0, 9))
	const steps = 3000
	g := make([][]int, 40)
	for y := range g {
		g[y] = make([]int, 80)
	}
	want := map[int][][]int{}
	rng := rand.New(rand.NewSource(5))
	for n := 1; n <= steps; n++ {
		for range 20 {
			g[rng.Intn(40)][rng.Intn(80)] = rng.Intn(10)
		}
		if n == steps-4 { // among the held-back frames: u1 → z1
			g[0][0] = -3
		}
		want[n] = copyGrid(g)
		f.HeatInts("", g, Label("", P(n%40, n%80), fmt.Sprint(n))) // labels go with their frame
	}
	f.Close()
	p := filepath.Join(dir, "big.jsonl")
	st, _ := os.Stat(p)
	if st.Size() > Budget+200 {
		t.Fatalf("%d bytes over a %d budget", st.Size(), Budget)
	}
	if k := kinds(t, p); k[0] != "heat" || slices.Index(k[1:], "heat") >= 0 {
		t.Fatalf("heat lines: %v", k[:3])
	}
	got, end := decode(t, p)
	for i, fr := range got {
		if !sameInts(fr.ints, want[fr.n]) {
			t.Fatalf("frame %d differs", fr.n)
		}
		if l, want := fmt.Sprint(fr.line["labels"]), fmt.Sprintf("[map[cells:[[%d %d %d]]]]", fr.n%40, fr.n%80, fr.n); l != want {
			t.Fatalf("frame %d: labels %s, want %s", fr.n, l, want)
		}
		if i > 0 && fr.n <= got[i-1].n {
			t.Fatalf("frames out of order: %d after %d", fr.n, got[i-1].n)
		}
		if fr.heat["max"] != 9.0 {
			t.Fatalf("frame %d: heat %v", fr.n, fr.heat)
		}
	}
	for i := range keepFirst {
		if got[i].n != i+1 {
			t.Fatalf("first frames: %d at %d", got[i].n, i)
		}
	}
	last := got[len(got)-keepLast:]
	for i, fr := range last {
		if fr.n != steps-keepLast+1+i {
			t.Fatalf("last frames: %d at %d", fr.n, i)
		}
	}
	if last[0].enc != "u1" || last[len(last)-1].enc != "z1" {
		t.Fatalf("encs around the held frames: %s / %s", last[0].enc, last[len(last)-1].enc)
	}
	if end["frames"] != float64(steps) || end["written"] != float64(len(got)) {
		t.Fatalf("end %v, %d frames read", end, len(got))
	}
	if len(got) > steps/2 {
		t.Fatalf("%d of %d frames kept: no thinning", len(got), steps)
	}
}

// A 1000×1000 grid over 100 steps with a few changes per step stays small:
// the deltas cost about what changed.
func TestHeatBigGridIsCompact(t *testing.T) {
	if testing.Short() {
		t.Skip("a million cells a frame")
	}
	dir := drawRun(t)
	f := Frames("huge")
	g := make([][]int, 1000)
	for y := range g {
		g[y] = make([]int, 1000)
	}
	rng := rand.New(rand.NewSource(6))
	for n := 1; n <= 100; n++ {
		for range 50 {
			g[rng.Intn(1000)][rng.Intn(1000)] += rng.Intn(100)
		}
		f.HeatInts("", g)
	}
	f.Close()
	st, _ := os.Stat(filepath.Join(dir, "huge.jsonl"))
	if st.Size() > 3<<20 {
		t.Fatalf("%d bytes", st.Size())
	}
	t.Logf("1000×1000, 100 frames, 50 changes a frame: %d bytes", st.Size())
}
