package search

import (
	"iter"

	"github.com/PeterDeKok/adventofcode-2026/lib/aoc"
	"github.com/PeterDeKok/adventofcode-2026/lib/dbg"
)

type BfsNode[T any] interface {
	comparable
	BfsIter() iter.Seq[T]
}

type BfsTrailerNode[T comparable] interface {
	comparable
	BfsIterWithTrail(parent T, previous T) iter.Seq[T]
}

type bfsNext int
type BfsNext interface {
	Next() bfsNext
}

const (
	_ bfsNext = iota
	BfsDone
	BfsContinue
	BfsRetry
)

func (n bfsNext) Next() bfsNext {
	return n
}

type bfsElem[T comparable] struct {
	Node   T
	Depth  int
	Parent T
}

type (
	BfsIterFunc[T comparable]           func(node T) iter.Seq[T]
	BfsIterWitTrailFunc[T comparable]   func(node T, parent T, previous T) iter.Seq[T]
	BfsFoundFunc[T comparable]          func(node T, depth int) BfsNext
	BfsFoundWithTrailFunc[T comparable] func(node T, depth int, parent T, previous T) BfsNext
)

func Bfs[T BfsNode[T]](node T, found BfsFoundFunc[T]) bool {
	return bfs(node, func(node T, _ T, _ T) iter.Seq[T] {
		return node.BfsIter()
	}, func(node T, depth int, _ T, _ T) BfsNext {
		return found(node, depth)
	})
}

func BfsIter[T comparable](node T, ranger BfsIterFunc[T], found BfsFoundFunc[T]) bool {
	return bfs(node, func(node T, _ T, _ T) iter.Seq[T] {
		return ranger(node)
	}, func(node T, depth int, _ T, _ T) BfsNext {
		return found(node, depth)
	})
}

func BfsWithTrail[T BfsTrailerNode[T]](node T, found BfsFoundWithTrailFunc[T]) bool {
	return bfs(node, T.BfsIterWithTrail, found)
}

func BfsIterWithTrail[T comparable](node T, ranger BfsIterWitTrailFunc[T], found BfsFoundWithTrailFunc[T]) bool {
	return bfs(node, ranger, found)
}

func bfs[T comparable](node T, ranger BfsIterWitTrailFunc[T], found BfsFoundWithTrailFunc[T]) bool {
	seen := make(map[T]bool)
	retried := make(map[T]int)
	stack := []bfsElem[T]{{Node: node, Depth: 0}}
	var prev T

	for len(stack) > 0 {
		cur := stack[0]
		stack = stack[1:]

		if seen[cur.Node] {
			if aoc.DebugTag {
				dbg.Log.Debug("bfs", "act", "seen", "node", cur.Node, "depth", cur.Depth, "parent", cur.Parent, "prev", prev)
			}
			continue
		}

		if retried[cur.Node] > 10 {
			if aoc.DebugTag {
				dbg.Log.Debug("bfs", "act", "rlim", "node", cur.Node, "depth", cur.Depth, "parent", cur.Parent, "prev", prev)
			}
			continue
		}

		switch found(cur.Node, cur.Depth, cur.Parent, prev) {
		case BfsDone:
			if aoc.DebugTag {
				dbg.Log.Debug("bfs", "act", "done", "node", cur.Node, "depth", cur.Depth, "parent", cur.Parent, "prev", prev)
			}
			return true
		case BfsRetry:
			stack = append(stack, cur)
			retried[cur.Node]++
			if aoc.DebugTag {
				dbg.Log.Debug("bfs", "act", "rtry", "node", cur.Node, "depth", cur.Depth, "parent", cur.Parent, "prev", prev)
			}
			continue
		case BfsContinue:
		}

		if aoc.DebugTag {
			dbg.Log.Debug("bfs", "act", "cntn", "node", cur.Node, "depth", cur.Depth, "parent", cur.Parent, "prev", prev)
		}

		seen[cur.Node] = true

		for next := range ranger(cur.Node, cur.Parent, prev) {
			stack = append(stack, bfsElem[T]{Node: next, Depth: cur.Depth + 1, Parent: cur.Node})

			if aoc.DebugTag {
				dbg.Log.Debug("bfs", "act", "stck", "node", cur.Node, "next", next, "depth", cur.Depth+1)
			}
		}

		prev = cur.Node
	}

	return false
}
