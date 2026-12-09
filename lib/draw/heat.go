package draw

import (
	"fmt"
	"math"
	"os"
	"strconv"
)

// HeatScale is the colour scale of a heat file: GreenYellowRed or Gray.
type HeatScale uint8

const (
	GreenYellowRed HeatScale = iota // green → yellow → red: the default
	Gray                            // black → white
)

// HeatOption changes how a heat file is coloured: Range and ZeroOpaque.
type HeatOption struct {
	ranged  bool
	lo, hi  float64
	zeroSet bool
}

// Range fixes the scale to lo..hi: values outside it get the colour of
// the nearer end. Without it the viewer scales to the run's values.
func Range(lo, hi float64) HeatOption { return HeatOption{ranged: true, lo: lo, hi: hi} }

// ZeroOpaque colours a cell that is exactly 0 on the scale like any value.
// Without it such cells are clear (not drawn), which suits a grid that is
// mostly zeros: only what is there shows.
var ZeroOpaque = HeatOption{zeroSet: true}

// Heat makes f a heat file, coloured on scale: f.Heat(draw.Gray,
// draw.Range(0, 50), draw.ZeroOpaque). Call it once after opening, before
// the first heat frame; without it the first heat frame sets
// GreenYellowRed, a range the viewer picks, and zeros clear. Called again
// later, it changes the colours for the frames after it.
//
// A frames file holds text frames or heat frames, not both: Heat (or a
// heat frame) on a file with text frames or a palette is dropped, and the
// other way round; the first such call is said on stderr.
func (fr *FramesFile) Heat(scale HeatScale, opts ...HeatOption) {
	if fr == nil {
		return
	}
	fr.heat(scale, opts)
}

// HeatBytes adds a heat frame from a grid of bytes, one row per slice,
// with an optional label: every cell is coloured by its value. Like
// FrameBytes it takes the grid as it is, and is done with it when it
// returns, so the grid may change after the call. On nil it returns at
// once, and that check is inlined into the caller. Ragged and empty rows
// are fine. Only what changed since the last frame is written.
//
// Options put text on cells of this frame: Label, Labels and LabelGrid
// (draw.LabelGrid("", names) names every cell). The viewer draws a label
// in place of the cell's value. Other frame options (Highlight, Poly,
// Hold, Fade) are for text frames: on a heat frame they are dropped, and
// the first time is said on stderr.
func (fr *FramesFile) HeatBytes(label string, grid [][]byte, opts ...FrameOption) {
	if fr == nil {
		return
	}
	fr.heatBytes(label, grid, opts)
}

// HeatInts is HeatBytes for a grid of ints, negative ones too.
func (fr *FramesFile) HeatInts(label string, grid [][]int, opts ...FrameOption) {
	if fr == nil {
		return
	}
	fr.heatInts(label, grid, opts)
}

// HeatFloats is HeatBytes for a grid of float64s, stored as float32 (about
// 7 significant digits). NaN and ±Inf are not drawn.
func (fr *FramesFile) HeatFloats(label string, grid [][]float64, opts ...FrameOption) {
	if fr == nil {
		return
	}
	fr.heatFloats(label, grid, opts)
}

// heatBytes and heatInts are HeatBytes and HeatInts past the nil check.
// They gather the options before the generic heatGrid, as frameBytes and
// frameRunes do: opts passed into a generic function would be moved to the
// heap even on a nil handle.
func (fr *FramesFile) heatBytes(label string, grid [][]byte, opts []FrameOption) {
	o, dropped := collectLabels(opts)
	heatGrid(fr, label, grid, o, dropped)
}

func (fr *FramesFile) heatInts(label string, grid [][]int, opts []FrameOption) {
	o, dropped := collectLabels(opts)
	heatGrid(fr, label, grid, o, dropped)
}

// heatFrame reports whether a heat frame goes on (f.mu held), and says on
// stderr, once per file, that options other than labels were dropped.
func (fr *FramesFile) heatFrame(dropped bool) bool {
	if fr.f.afterClose() || !fr.is(heatFrames) {
		return false
	}
	if dropped && !fr.heatOpts {
		fr.heatOpts = true
		_, _ = fmt.Fprintf(os.Stderr, "draw: %s holds heat frames; frame options other than labels sent with them are dropped\n", fr.f.name)
	}
	fr.defaultHeat()
	return true
}

// heatLine is the heat line of a heat file (see Heat frames in frames.go).
type heatLine struct {
	Heat struct {
		Scale string   `json:"scale"`
		Min   *float64 `json:"min,omitempty"`
		Max   *float64 `json:"max,omitempty"`
		Zero  string   `json:"zero"`
	} `json:"heat"`
}

func (fr *FramesFile) heat(scale HeatScale, opts []HeatOption) {
	var h heatLine
	h.Heat.Scale, h.Heat.Zero = "gyr", "clear"
	if scale == Gray {
		h.Heat.Scale = "gray"
	}
	badRange := false
	for _, o := range opts {
		if o.zeroSet {
			h.Heat.Zero = "scale"
		}
		if o.ranged {
			if math.IsNaN(o.lo) || math.IsInf(o.lo, 0) || math.IsNaN(o.hi) || math.IsInf(o.hi, 0) || o.lo >= o.hi {
				badRange = true
				h.Heat.Min, h.Heat.Max = nil, nil
				continue
			}
			lo, hi := o.lo, o.hi
			h.Heat.Min, h.Heat.Max, badRange = &lo, &hi, false
		}
	}
	fr.f.mu.Lock()
	defer fr.f.mu.Unlock()
	if fr.f.afterClose() || !fr.is(heatFrames) {
		return
	}
	if badRange {
		_, _ = fmt.Fprintf(os.Stderr, "draw: %s: a heat Range needs finite lo < hi; the viewer picks the range\n", fr.f.name)
	}
	fr.headed = true
	fr.addLine(h)
}

// defaultHeat writes the default heat line before the first heat frame, if
// Heat did not (f.mu held).
func (fr *FramesFile) defaultHeat() {
	if !fr.headed {
		fr.headed = true
		var h heatLine
		h.Heat.Scale, h.Heat.Zero = "gyr", "clear"
		fr.addLine(h)
	}
}

// heatEnc is a heat frame's cell encoding: u, z or f, and k digits a cell.
type heatEnc struct {
	typ byte // 0 before the first heat frame
	k   int
}

func (e heatEnc) String() string { return string(e.typ) + strconv.Itoa(e.k) }

// widen is the encoding for integers lo..hi after e: z once any value was
// negative, and k never smaller than before, so the enc of a run only
// changes when a value outgrows it (and then on a whole frame).
func (e heatEnc) widen(lo, hi int) heatEnc {
	w := heatEnc{typ: 'u'}
	if e.typ == 'z' || lo < 0 {
		w.typ = 'z'
	}
	if e.typ == 'u' || e.typ == 'z' {
		w.k = e.k
	}
	top := uint64(hi)
	if w.typ == 'z' {
		top = max(zigzag(lo), zigzag(hi))
	}
	return heatEnc{w.typ, max(w.k, heatWidth(top))}
}

// heatWidth is how many base-64 digits c needs, at least 1.
func heatWidth(c uint64) int {
	k := 1
	for c >= 64 {
		c >>= 6
		k++
	}
	return k
}

func zigzag[T byte | int](v T) uint64 {
	x := int64(v)
	return uint64(x<<1 ^ x>>63)
}

func unsigned[T byte | int](v T) uint64 { return uint64(v) }

func floatBits(v float64) uint64 { return uint64(math.Float32bits(float32(v))) }

// heatGrid adds a heat frame of integers, with its label options o; dropped
// says other options were given.
func heatGrid[T byte | int](fr *FramesFile, label string, grid [][]T, o frameOpts, dropped bool) {
	fr.f.mu.Lock()
	defer fr.f.mu.Unlock()
	if !fr.heatFrame(dropped) {
		return
	}
	lo, hi, seen := 0, 0, false
	for _, row := range grid {
		for _, v := range row {
			if x := int(v); !seen {
				lo, hi, seen = x, x, true
			} else {
				lo, hi = min(lo, x), max(hi, x)
			}
		}
	}
	fr.run = fr.run.widen(lo, hi)
	code := unsigned[T]
	if fr.run.typ == 'z' {
		code = zigzag[T]
	}
	fr.add(pending{label: label, rows: heatRows(grid, fr.run.k, code), enc: fr.run.String(), opts: o})
}

func (fr *FramesFile) heatFloats(label string, grid [][]float64, opts []FrameOption) {
	o, dropped := collectLabels(opts)
	fr.f.mu.Lock()
	defer fr.f.mu.Unlock()
	if !fr.heatFrame(dropped) {
		return
	}
	fr.run = heatEnc{'f', 6}
	fr.add(pending{label: label, rows: heatRows(grid, 6, floatBits), enc: fr.run.String(), opts: o})
}

// heatRows turns a grid into heat rows: k base-64 digits a cell, the code
// of its value, most significant first.
func heatRows[T byte | int | float64](grid [][]T, k int, code func(T) uint64) []string {
	rows := make([]string, len(grid))
	var buf []byte
	for i, row := range grid {
		if n := len(row) * k; cap(buf) < n {
			buf = make([]byte, n)
		} else {
			buf = buf[:n]
		}
		for j, v := range row {
			c := code(v)
			cell := buf[j*k : j*k+k]
			for d := k - 1; d >= 0; d-- {
				cell[d] = heatDigits[c&63]
				c >>= 6
			}
		}
		rows[i] = string(buf)
	}
	return rows
}
