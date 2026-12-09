package main

import (
	"fmt"

	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
)

func printP2ImplicitGrid(frames *draw.FramesFile, lbl string, implicitGrid [][]string, lights map[string]P2Light) {
	printGrid := make([][]rune, 0, len(implicitGrid))
	labels := make([][]string, 0, len(implicitGrid))
	var r rune
	var point string
	for y, row := range implicitGrid {
		printGrid = append(printGrid, make([]rune, 0, len(row)))
		labels = append(labels, make([]string, 0, len(row)))
		for _, id := range row {
			if len(id) > 0 {
				r = '#'
			} else {
				r = ' '
			}
			printGrid[y] = append(printGrid[y], r)
			point = ""
			if len(id) == 0 {
				point = ""
			} else if l, ok := lights[id]; ok {
				point = l.IP.String()
			} else {
				point = "(!)"
			}
			labels[y] = append(labels[y], fmt.Sprintf("%4s %s", id, point))
		}
	}

	frames.FrameRunes(lbl, printGrid, draw.LabelGrid("#0c0", labels))
}
