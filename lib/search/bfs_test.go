package search_test

import (
	"iter"
	"log/slog"
	"os"
	"slices"
	"testing"

	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
	"github.com/PeterDeKok/adventofcode-2026/lib/geo"
	"github.com/PeterDeKok/adventofcode-2026/lib/search"
)

// A DEBUG build logs every BFS step to stderr through dbg.Log; that would
// bury the test output (and the benchmark would measure JSON encoding), so
// the tests discard it. The logging calls still run.
func TestMain(m *testing.M) {
	dbg.Log = slog.New(slog.DiscardHandler)
	os.Exit(m.Run())
}

// maze is a small grid with walls; '#' is a wall. Start at (0,0).
var maze = []string{
	".....",
	".###.",
	"...#.",
	".#...",
	".....",
}

// mazeDepth is the shortest distance from (0,0) to every open cell; -1 is a wall.
var mazeDepth = [][]int{
	{0, 1, 2, 3, 4},
	{1, -1, -1, -1, 5},
	{2, 3, 4, -1, 6},
	{3, -1, 5, 6, 7},
	{4, 5, 6, 7, 8},
}

func open(grid []string, p geo.Point) bool {
	return p.Y >= 0 && p.Y < len(grid) && p.X >= 0 && p.X < len(grid[p.Y]) && grid[p.Y][p.X] != '#'
}

// neighbours ranges over the open orthogonal neighbours of p in grid.
func neighbours(grid []string) search.BfsIterFunc[geo.Point] {
	return func(p geo.Point) iter.Seq[geo.Point] {
		return func(yield func(geo.Point) bool) {
			for _, n := range []geo.Point{p.Up(), p.Right(), p.Down(), p.Left()} {
				if open(grid, n) && !yield(n) {
					return
				}
			}
		}
	}
}

// cell is a maze position that knows its own neighbours, for Bfs.
type cell geo.Point

func (c cell) BfsIter() iter.Seq[cell] {
	return func(yield func(cell) bool) {
		for n := range neighbours(maze)(geo.Point(c)) {
			if !yield(cell(n)) {
				return
			}
		}
	}
}

// graph is an adjacency list; iterating it is deterministic (slice order).
type graph[T comparable] map[T][]T

func (g graph[T]) next(n T) iter.Seq[T] { return slices.Values(g[n]) }

func (g graph[T]) trail(n, _, _ T) iter.Seq[T] { return slices.Values(g[n]) }

type visit[T any] struct {
	Node  T
	Depth int
}

func TestDepthsOnMaze(t *testing.T) {
	got := map[geo.Point]int{}
	ok := search.BfsIter(geo.Point{}, neighbours(maze), func(p geo.Point, depth int) search.BfsNext {
		if _, dup := got[p]; dup {
			t.Errorf("found called twice for %v", p)
		}
		got[p] = depth
		return search.BfsContinue
	})
	if ok {
		t.Error("BfsIter returned true without a Done")
	}
	nOpen := 0
	for y, row := range mazeDepth {
		for x, want := range row {
			if want < 0 {
				continue
			}
			nOpen++
			if d, seen := got[geo.P(y, x)]; !seen {
				t.Errorf("(%d,%d) never visited", y, x)
			} else if d != want {
				t.Errorf("depth of (%d,%d) = %d, want %d", y, x, d, want)
			}
		}
	}
	if len(got) != nOpen {
		t.Errorf("visited %d cells, want the %d open ones", len(got), nOpen)
	}
}

func TestZeroPointIsAnOrdinaryNode(t *testing.T) {
	// geo.Point{} is the origin; starting elsewhere, BFS must still reach it.
	start := geo.P(4, 4)
	var depth int
	ok := search.BfsIter(start, neighbours(maze), func(p geo.Point, d int) search.BfsNext {
		if p == (geo.Point{}) {
			depth = d
			return search.BfsDone
		}
		return search.BfsContinue
	})
	if !ok || depth != 8 {
		t.Errorf("reaching the origin from %v: ok=%v depth=%d, want true 8", start, ok, depth)
	}
}

func TestFindsTarget(t *testing.T) {
	target := geo.P(3, 4)
	var depth int
	ok := search.BfsIter(geo.Point{}, neighbours(maze), func(p geo.Point, d int) search.BfsNext {
		if p == target {
			depth = d
			return search.BfsDone
		}
		return search.BfsContinue
	})
	if !ok {
		t.Fatal("target not found")
	}
	if depth != 7 {
		t.Errorf("target depth = %d, want 7", depth)
	}
}

func TestRootCanBeTheTarget(t *testing.T) {
	calls := 0
	ok := search.BfsIter(geo.P(2, 2), neighbours(maze), func(p geo.Point, d int) search.BfsNext {
		calls++
		if p != geo.P(2, 2) || d != 0 {
			t.Errorf("first found = %v depth %d, want the root at depth 0", p, d)
		}
		return search.BfsDone
	})
	if !ok || calls != 1 {
		t.Errorf("ok=%v calls=%d, want true 1", ok, calls)
	}
}

func TestUnreachable(t *testing.T) {
	// Two islands: {a,b,c} and {x,y}.
	g := graph[string]{
		"a": {"b"},
		"b": {"a", "c"},
		"c": {"b"},
		"x": {"y"},
		"y": {"x"},
	}
	var seen []string
	ok := search.BfsIter("a", g.next, func(n string, _ int) search.BfsNext {
		seen = append(seen, n)
		if n == "y" {
			return search.BfsDone
		}
		return search.BfsContinue
	})
	if ok {
		t.Error("found y, which is unreachable from a")
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(seen, want) {
		t.Errorf("visited %v, want %v", seen, want)
	}

	// A walled-off cell in the maze.
	walled := []string{
		"..#..",
		"..#..",
		"###..",
	}
	ok = search.BfsIter(geo.Point{}, neighbours(walled), func(p geo.Point, _ int) search.BfsNext {
		if p == geo.P(0, 4) {
			return search.BfsDone
		}
		return search.BfsContinue
	})
	if ok {
		t.Error("crossed a wall")
	}
}

func TestDepthNonDecreasing(t *testing.T) {
	// A graph with cross edges and back edges, so later-depth nodes are
	// enqueued before earlier ones are finished.
	g := graph[int]{
		0: {1, 2, 3},
		1: {4, 0, 5},
		2: {5, 1},
		3: {6, 7, 2},
		4: {8, 1},
		5: {8, 9},
		6: {9, 3},
		7: {7},
		8: {10},
		9: {10, 0},
	}
	want := map[int]int{0: 0, 1: 1, 2: 1, 3: 1, 4: 2, 5: 2, 6: 2, 7: 2, 8: 3, 9: 3, 10: 4}
	last := 0
	got := map[int]int{}
	search.BfsIter(0, g.next, func(n, d int) search.BfsNext {
		if d < last {
			t.Errorf("node %d at depth %d after depth %d", n, d, last)
		}
		last = d
		got[n] = d
		return search.BfsContinue
	})
	if len(got) != len(want) {
		t.Errorf("visited %v, want %v", got, want)
	}
	for n, d := range want {
		if got[n] != d {
			t.Errorf("depth of %d = %d, want %d", n, got[n], d)
		}
	}
}

func TestEachNodeOnce(t *testing.T) {
	// A diamond chain: 0 -> {1,2} -> 3 -> {4,5} -> 6, plus duplicate edges.
	g := graph[int]{
		0: {1, 2, 1},
		1: {3, 3},
		2: {3},
		3: {4, 5, 0},
		4: {6},
		5: {6, 4},
	}
	count := map[int]int{}
	expanded := map[int]int{}
	search.BfsIter(0, func(n int) iter.Seq[int] {
		expanded[n]++
		return g.next(n)
	}, func(n, _ int) search.BfsNext {
		count[n]++
		return search.BfsContinue
	})
	for n := 0; n <= 6; n++ {
		if count[n] != 1 {
			t.Errorf("found called %d times for %d, want 1", count[n], n)
		}
		if expanded[n] != 1 {
			t.Errorf("ranger called %d times for %d, want 1", expanded[n], n)
		}
	}
}

func TestParentIsWhereNodeWasReachedFrom(t *testing.T) {
	depth := map[geo.Point]int{}
	ranger := func(p, parent, _ geo.Point) iter.Seq[geo.Point] {
		if d := depth[p]; d >= 1 {
			if depth[parent] != d-1 || geo.Manhattan(parent, p) != 1 {
				t.Errorf("ranger: %v (depth %d) has parent %v (depth %d)", p, d, parent, depth[parent])
			}
		}
		return neighbours(maze)(p)
	}
	search.BfsIterWithTrail(geo.Point{}, ranger, func(p geo.Point, d int, parent, _ geo.Point) search.BfsNext {
		depth[p] = d
		if d >= 1 {
			pd, seen := depth[parent]
			if !seen || pd != d-1 || geo.Manhattan(parent, p) != 1 {
				t.Errorf("found: %v (depth %d) has parent %v (seen %v, depth %d)", p, d, parent, seen, pd)
			}
		}
		return search.BfsContinue
	})
	if len(depth) != 20 {
		t.Errorf("visited %d cells, want 20", len(depth))
	}
}

func TestParentOnGraph(t *testing.T) {
	// Tree-like with one cross edge (2 -> 4); 4 is first reached from 1.
	g := graph[string]{
		"r": {"1", "2"},
		"1": {"4"},
		"2": {"4", "5"},
	}
	want := map[string]string{"1": "r", "2": "r", "4": "1", "5": "2"}
	got := map[string]string{}
	search.BfsIterWithTrail("r", g.trail, func(n string, d int, parent, _ string) search.BfsNext {
		if d >= 1 {
			got[n] = parent
		}
		return search.BfsContinue
	})
	if len(got) != len(want) {
		t.Errorf("parents %v, want %v", got, want)
	}
	for n, p := range want {
		if got[n] != p {
			t.Errorf("parent of %s = %q, want %q", n, got[n], p)
		}
	}
}

func TestDoneStopsImmediately(t *testing.T) {
	g := graph[int]{0: {1, 2, 3}, 1: {4}, 2: {5}, 3: {6}}
	var found, expanded []int
	ok := search.BfsIter(0, func(n int) iter.Seq[int] {
		expanded = append(expanded, n)
		return g.next(n)
	}, func(n, _ int) search.BfsNext {
		found = append(found, n)
		if n == 2 {
			return search.BfsDone
		}
		return search.BfsContinue
	})
	if !ok {
		t.Error("Done did not return true")
	}
	if want := []int{0, 1, 2}; !slices.Equal(found, want) {
		t.Errorf("found %v, want %v", found, want)
	}
	if want := []int{0, 1}; !slices.Equal(expanded, want) {
		t.Errorf("expanded %v, want %v (the Done node is not expanded)", expanded, want)
	}
}

func TestStringNodes(t *testing.T) {
	// Word ladder, one letter at a time.
	words := []string{"cold", "cord", "card", "ward", "warm", "word", "worm", "wore", "core"}
	diff1 := func(a, b string) bool {
		n := 0
		for i := range a {
			if a[i] != b[i] {
				n++
			}
		}
		return n == 1
	}
	next := func(w string) iter.Seq[string] {
		return func(yield func(string) bool) {
			for _, o := range words {
				if diff1(w, o) && !yield(o) {
					return
				}
			}
		}
	}
	var depth int
	ok := search.BfsIter("cold", next, func(w string, d int) search.BfsNext {
		if w == "warm" {
			depth = d
			return search.BfsDone
		}
		return search.BfsContinue
	})
	// cold -> cord -> word -> worm -> warm (or cord -> card -> ward -> warm).
	if !ok || depth != 4 {
		t.Errorf("cold->warm: ok=%v depth=%d, want true 4", ok, depth)
	}
}

func collect[T comparable](run func(found search.BfsFoundFunc[T]) bool) ([]visit[T], bool) {
	var vs []visit[T]
	ok := run(func(n T, d int) search.BfsNext {
		vs = append(vs, visit[T]{n, d})
		return search.BfsContinue
	})
	return vs, ok
}

func TestBfsAndBfsIterAgree(t *testing.T) {
	viaMethod, ok1 := collect(func(f search.BfsFoundFunc[cell]) bool {
		return search.Bfs(cell{}, f)
	})
	viaFunc, ok2 := collect(func(f search.BfsFoundFunc[geo.Point]) bool {
		return search.BfsIter(geo.Point{}, neighbours(maze), f)
	})
	if ok1 != ok2 {
		t.Errorf("Bfs returned %v, BfsIter %v", ok1, ok2)
	}
	if len(viaMethod) != len(viaFunc) {
		t.Fatalf("Bfs visited %d, BfsIter %d", len(viaMethod), len(viaFunc))
	}
	for i := range viaMethod {
		m, f := viaMethod[i], viaFunc[i]
		if geo.Point(m.Node) != f.Node || m.Depth != f.Depth {
			t.Errorf("step %d: Bfs %v@%d, BfsIter %v@%d", i, geo.Point(m.Node), m.Depth, f.Node, f.Depth)
		}
	}
}

// tnode is a graph node for BfsWithTrail.
type tnode int

var tgraph = graph[tnode]{0: {1, 2}, 1: {3}, 2: {3, 4}, 3: {5}, 4: {5}}

func (n tnode) BfsIterWithTrail(_, _ tnode) iter.Seq[tnode] { return tgraph.next(n) }

func TestTrailEntryPointsAgree(t *testing.T) {
	type step struct {
		Node, Parent tnode
		Depth        int
	}
	var a, b, c []step
	search.BfsWithTrail(tnode(0), func(n tnode, d int, parent, _ tnode) search.BfsNext {
		a = append(a, step{n, parent, d})
		return search.BfsContinue
	})
	search.BfsIterWithTrail(tnode(0), tgraph.trail, func(n tnode, d int, parent, _ tnode) search.BfsNext {
		b = append(b, step{n, parent, d})
		return search.BfsContinue
	})
	search.BfsIter(tnode(0), tgraph.next, func(n tnode, d int) search.BfsNext {
		c = append(c, step{Node: n, Depth: d})
		return search.BfsContinue
	})
	if !slices.Equal(a, b) {
		t.Errorf("BfsWithTrail %v\nBfsIterWithTrail %v", a, b)
	}
	if len(a) != len(c) {
		t.Fatalf("trail visited %d, BfsIter %d", len(a), len(c))
	}
	for i := range a {
		if a[i].Node != c[i].Node || a[i].Depth != c[i].Depth {
			t.Errorf("step %d: trail %v@%d, BfsIter %v@%d", i, a[i].Node, a[i].Depth, c[i].Node, c[i].Depth)
		}
	}
	if len(a) != 6 {
		t.Errorf("visited %d nodes, want 6", len(a))
	}
}

func BenchmarkFloodFill300(b *testing.B) {
	const n = 300
	bounds := func(p geo.Point) bool { return p.Y >= 0 && p.Y < n && p.X >= 0 && p.X < n }
	next := func(p geo.Point) iter.Seq[geo.Point] {
		return func(yield func(geo.Point) bool) {
			for _, q := range []geo.Point{p.Up(), p.Right(), p.Down(), p.Left()} {
				if bounds(q) && !yield(q) {
					return
				}
			}
		}
	}
	for b.Loop() {
		count := 0
		search.BfsIter(geo.Point{}, next, func(geo.Point, int) search.BfsNext {
			count++
			return search.BfsContinue
		})
		if count != n*n {
			b.Fatalf("filled %d, want %d", count, n*n)
		}
	}
}
