package draw

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
)

// drawRun makes this test a draw run with its own folder, and forgets the
// files earlier tests opened.
func drawRun(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("AOC_MODE", "draw")
	t.Setenv("AOC_OUT", dir)
	filesMu.Lock()
	for _, f := range files {
		if f.f != nil {
			_ = f.f.Close()
		}
	}
	files = map[string]*file{}
	filesMu.Unlock()
	return dir
}

func lines(t *testing.T, p string) []map[string]any {
	t.Helper()
	fh, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer func(fh *os.File) {
		_ = fh.Close()
	}(fh)
	var out []map[string]any
	sc := bufio.NewScanner(fh)
	sc.Buffer(nil, 64<<20) // whole 1000x1000 frames are one line
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("not JSON: %q", sc.Text())
		}
		out = append(out, m)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestFrames(t *testing.T) {
	dir := drawRun(t)
	g := Frames("grid")
	g.Palette(map[rune]string{'#': "green"})
	g.Frame("step 1", []string{"#.", Paint("O", "red") + "#"})
	g.Frame("", nil)
	if g == nil {
		t.Fatal("no grid")
	}
	if ff := Frames("grid"); ff == nil || ff.f != g.f {
		t.Fatal("the same name is not the same file")
	}
	got := lines(t, filepath.Join(dir, "grid.jsonl"))
	if len(got) != 3 {
		t.Fatalf("%d lines: %v", len(got), got)
	}
	if got[0]["palette"].(map[string]any)["#"] != "green" {
		t.Fatalf("palette: %v", got[0])
	}
	rows := got[1]["frame"].([]any)
	if got[1]["label"] != "step 1" || rows[1] != "\x1b[31mO\x1b[0m#" {
		t.Fatalf("frame: %v", got[1])
	}
	if f, ok := got[2]["frame"].([]any); !ok || len(f) != 0 || got[2]["label"] != nil {
		t.Fatalf("empty frame: %v", got[2])
	}
}

func TestChart(t *testing.T) {
	dir := drawRun(t)
	c := Chart("queue")
	c.Point("len", 1, 5)
	c.Point("len", 2, 7.5)
	got := lines(t, filepath.Join(dir, "queue.jsonl"))
	if len(got) != 2 || got[1]["x"] != 2.0 || got[1]["y"] != 7.5 || got[1]["series"] != "len" {
		t.Fatalf("%v", got)
	}
	if Frames("queue") != nil {
		t.Fatal("a chart's name reused for frames")
	}
}

// Outside a draw run, or without a run folder, the handles are nil and
// using them does nothing: drawing code needs no checks.
func TestNothingOutsideADrawRun(t *testing.T) {
	if aoc.Drawing() {
		t.Skip("a DRAW build always draws")
	}
	dir := drawRun(t)
	t.Setenv("AOC_MODE", "debug")
	g, c := Frames("grid"), Chart("c")
	if g != nil || c != nil {
		t.Fatal("handles in a debug run")
	}
	g.Palette(nil)
	g.Frame("x", []string{"#"})
	c.Point("s", 1, 1)

	t.Setenv("AOC_MODE", "draw")
	t.Setenv("AOC_OUT", "")
	if Frames("other") != nil {
		t.Fatal("a handle without a run folder")
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatalf("files written: %v", entries)
	}
}

func TestBudget(t *testing.T) {
	dir := drawRun(t)
	old := Budget
	Budget = 100
	defer func() { Budget = old }()
	g := Frames("big")
	for range 20 {
		g.Frame("", []string{strings.Repeat("#", 20)})
	}
	st, err := os.Stat(filepath.Join(dir, "big.jsonl"))
	if err != nil || st.Size() > 100 || st.Size() == 0 {
		t.Fatalf("size %v, %v", st, err)
	}
	for _, l := range lines(t, filepath.Join(dir, "big.jsonl")) {
		if l["frame"] == nil {
			t.Fatal("a cut line")
		}
	}
}

func TestBadName(t *testing.T) {
	drawRun(t)
	if Frames("../escape") != nil || Frames("") != nil {
		t.Fatal("a path as a name")
	}
}

func TestPaint(t *testing.T) {
	for _, c := range []struct{ style, want string }{
		{"red", "\x1b[31mx\x1b[0m"},
		{"bold bright-blue", "\x1b[1;94mx\x1b[0m"},
		{"#e06c75", "\x1b[38;2;224;108;117mx\x1b[0m"},
		{"dim", "\x1b[2mx\x1b[0m"},
		{"no-such-colour", "x"},
		{"", "x"},
	} {
		if got := Paint("x", c.style); got != c.want {
			t.Errorf("%q: %q, want %q", c.style, got, c.want)
		}
	}
}
