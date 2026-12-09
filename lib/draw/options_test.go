package draw

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// cell is a point type of a day's own, as geo.Point would be: anything
// with YX goes into Highlight and Poly.
type cell struct{ r, c int }

func (p cell) YX() (int, int) { return p.r, p.c }

// Options go on the line of their own frame, keyframe or delta, after its
// fields: marks in the order given, then hold and fade. They are not
// carried to the next frame, and a frame whose rows did not change is
// still its own line (an empty delta), with its marks.
func TestFrameOptionsOnLines(t *testing.T) {
	dir := drawRun(t)
	g := Frames("opts")
	row := strings.Repeat(".", 40)
	g.Frame("one", []string{row, row},
		Highlight("red", P(0, 1), P(1, 2)), Poly("cyan", cell{0, 0}, cell{0, 4}, cell{3, 4}), Hold(3))
	g.Frame("", []string{row, row}, Highlight("#e06c75", P(-1, 99)), FadeFor(500*time.Millisecond))
	g.Frame("", []string{"#" + row[1:], row})
	g.Frame("", []string{"#" + row[1:], row},
		Hold(2), HoldFor(250*time.Millisecond), Fade(4), Fade(0), Highlight[Pt]("red"))
	g.Frame("", []string{"#" + row[1:], row}, HoldFor(time.Second), Hold(0), FadeFor(-time.Second))
	g.FrameBytes("", [][]byte{[]byte("ab")}, Poly("gold", P(0, 0), P(0, 1)))
	g.FrameRunes("", [][]rune{[]rune("ab")}, Fade(2))
	g.FrameCells("", [][]string{{"a", "b"}}, HoldFor(1500*time.Microsecond))
	g.Close()
	want := []string{
		`{"frame":["` + row + `","` + row + `"],"n":1,"label":"one","marks":[{"cells":[[0,1],[1,2]],"style":"red"},{"poly":[[0,0],[0,4],[3,4]],"style":"cyan"}],"hold":3}`,
		`{"delta":[],"h":2,"n":2,"marks":[{"cells":[[-1,99]],"style":"#e06c75"}],"fade_ms":500}`,
		`{"delta":[[0,0,"#"]],"h":2,"n":3}`,
		`{"delta":[],"h":2,"n":4,"hold_ms":250,"fade":0}`,
		`{"delta":[],"h":2,"n":5,"hold":1,"fade_ms":0}`,
		`{"delta":[[0,-1,"ab"]],"h":1,"n":6,"marks":[{"poly":[[0,0],[0,1]],"style":"gold"}]}`,
		`{"delta":[],"h":1,"n":7,"fade":2}`,
		`{"delta":[],"h":1,"n":8,"hold_ms":2}`,
		`{"end":{"frames":8,"written":8,"dropped":0}}`,
	}
	b, err := os.ReadFile(filepath.Join(dir, "opts.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("lines:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	frames, _ := decode(t, filepath.Join(dir, "opts.jsonl")) // the rows still play back
	if len(frames) != 8 || frames[4].rows[0] != "#"+row[1:] || frames[7].rows[0] != "ab" {
		t.Fatalf("%v", frames)
	}
}

// Defaults writes a defaults line, with only the timing; a later one
// replaces it and an empty one resets ({}).
func TestDefaultsLines(t *testing.T) {
	dir := drawRun(t)
	g := Frames("defs")
	g.Defaults(Hold(2), FadeFor(time.Second), Highlight("red", P(0, 0)), Fade(3))
	g.Frame("", []string{"#"})
	g.Defaults()
	g.Defaults(HoldFor(40 * time.Millisecond))
	g.Close()
	b, _ := os.ReadFile(filepath.Join(dir, "defs.jsonl"))
	want := `{"defaults":{"hold":2,"fade":3}}
{"frame":["#"],"n":1}
{"defaults":{}}
{"defaults":{"hold_ms":40}}
{"end":{"frames":1,"written":1,"dropped":0}}
`
	if string(b) != want {
		t.Fatalf("%s\nwant\n%s", b, want)
	}
}

// While thinning, a defaults line keeps its place among the held frames
// (as a palette does), and every written frame keeps its own marks and
// timing, the held ones that Close writes too.
func TestOptionsWhileThinning(t *testing.T) {
	dir := drawRun(t)
	old := Budget
	Budget = 64 << 10
	defer func() { Budget = old }()
	g := Frames("thin")
	g.Defaults(Hold(1))
	const steps, switchAt = 3000, 3000 - 5
	gr := newGrid(80, 40)
	rng := rand.New(rand.NewSource(3))
	for n := 1; n <= steps; n++ {
		for range 20 {
			if n != steps-1 {
				gr.cells[rng.Intn(40)][rng.Intn(80)] = '#'
			}
		}
		opts := []FrameOption{Highlight("red", P(n%40, n%80)), Label("", P(1, 2), fmt.Sprint(n)), Hold(n)}
		if n%3 == 0 {
			opts = opts[:2] // some frames without timing
		}
		if n == steps-1 {
			opts = nil // and one with nothing, rows unchanged
		}
		if n != steps {
			g.FrameRunes(fmt.Sprintf("%d", n), gr.cells, opts...)
		} else {
			g.FrameRunes("", gr.cells, Poly("cyan", P(0, 0), P(5, 5)))
		}
		if n == switchAt {
			g.Defaults(FadeFor(time.Second))
		}
	}
	g.Close()
	got, end := decode(t, filepath.Join(dir, "thin.jsonl"))
	if len(got) > steps/2 || end["dropped"] == 0.0 {
		t.Fatalf("%d of %d frames kept: no thinning", len(got), steps)
	}
	if got[len(got)-keepLast].n != steps-keepLast+1 {
		t.Fatalf("last frames: %d", got[len(got)-keepLast].n)
	}
	for _, f := range got {
		wantDefs := `map[hold:1]`
		if f.n > switchAt {
			wantDefs = `map[fade_ms:1000]`
		}
		if fmt.Sprint(f.defaults) != wantDefs {
			t.Fatalf("frame %d: defaults %v, want %s", f.n, f.defaults, wantDefs)
		}
		marks := fmt.Sprint(f.line["marks"])
		hold, hasHold := f.line["hold"]
		switch {
		case f.n == steps:
			if marks != "[map[poly:[[0 0] [5 5]] style:cyan]]" || hasHold || f.line["labels"] != nil {
				t.Fatalf("last frame: %v", f.line)
			}
		case f.n == steps-1:
			if f.line["marks"] != nil || f.line["labels"] != nil || hasHold || f.line["delta"] == nil {
				t.Fatalf("frame %d: %v", f.n, f.line)
			}
		default:
			if want := fmt.Sprintf("[map[cells:[[%d %d]] style:red]]", f.n%40, f.n%80); marks != want {
				t.Fatalf("frame %d: marks %s, want %s", f.n, marks, want)
			}
			if want := fmt.Sprintf("[map[cells:[[1 2 %d]]]]", f.n); fmt.Sprint(f.line["labels"]) != want {
				t.Fatalf("frame %d: labels %v, want %s", f.n, f.line["labels"], want)
			}
			if hasHold != (f.n%3 != 0) || (hasHold && hold != float64(f.n)) {
				t.Fatalf("frame %d: hold %v", f.n, f.line)
			}
		}
	}
}

// Labels are a field of their own after the marks: one group per option,
// in the order given, style left out when automatic. Empty text is left
// out, and an option with nothing left adds nothing. A frame whose rows
// did not change but whose labels did is still its own delta, and labels
// are not carried to the next frame.
func TestLabelsOnLines(t *testing.T) {
	dir := drawRun(t)
	g := Frames("labels")
	row := strings.Repeat(".", 40)
	names := [][]string{{"", "ab"}, nil, {"", "", "xy"}}
	g.Frame("one", []string{row, row},
		Highlight("red", P(0, 1)), Label("", cell{0, 1}, "12"), Hold(2),
		Labels("#e06c75", L(1, 2, "B2"), L(9, 9, ""), L(-1, 50, "off\tgrid")))
	g.Frame("", []string{row, row}, LabelGrid("cyan", names))
	names[0][1] = "changed" // LabelGrid copied what it kept
	g.Frame("", []string{row, row})
	g.Frame("", []string{row, row}, Label("red", P(0, 0), ""), Labels("red"), Labels("red", L(0, 0, "")),
		LabelGrid("red", [][]string{{"", ""}}), LabelGrid("red", nil))
	g.FrameBytes("", [][]byte{[]byte("ab")}, Label("gold", P(0, 0), "é"))
	g.Close()
	want := []string{
		`{"frame":["` + row + `","` + row + `"],"n":1,"label":"one","marks":[{"cells":[[0,1]],"style":"red"}],"labels":[{"cells":[[0,1,"12"]]},{"cells":[[1,2,"B2"],[-1,50,"off\tgrid"]],"style":"#e06c75"}],"hold":2}`,
		`{"delta":[],"h":2,"n":2,"labels":[{"cells":[[0,1,"ab"],[2,2,"xy"]],"style":"cyan"}]}`,
		`{"delta":[],"h":2,"n":3}`,
		`{"delta":[],"h":2,"n":4}`,
		`{"delta":[[0,-1,"ab"]],"h":1,"n":5,"labels":[{"cells":[[0,0,"é"]],"style":"gold"}]}`,
		`{"end":{"frames":5,"written":5,"dropped":0}}`,
	}
	b, err := os.ReadFile(filepath.Join(dir, "labels.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("lines:\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	frames, _ := decode(t, filepath.Join(dir, "labels.jsonl")) // and the rows still play back
	if len(frames) != 5 || frames[4].rows[0] != "ab" {
		t.Fatalf("%v", frames)
	}
}

// The label cells are written by hand; they come out as encoding/json
// writes them.
func TestLabelCellsJSON(t *testing.T) {
	for _, s := range []string{"plain", `q"b\s`, "<&>", "tab\there", "é ü 漢", "\x00\x1f\x7f", " ", "bad\xffutf8"} {
		got, err := json.Marshal(labelGroup{Cells: labelCells{{-1, 2, s}}})
		want, _ := json.Marshal(map[string]any{"cells": [][]any{{-1, 2, s}}})
		if err != nil || string(got) != string(want) {
			t.Errorf("%q: %s, want %s (%v)", s, got, want, err)
		}
	}
}
