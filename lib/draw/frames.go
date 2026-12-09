package draw

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
)

// Frames files on disk, one JSON object per line:
//
//	{"palette": {"#": "green", "^": "red arrow-up"}} colours (and glyphs) by character
//	{"frame": ["#....", ".#..."], "n": 1, "label": "step 1"} a whole frame (a keyframe)
//	{"delta": [[0, 2, "#"], [3, -1, [40, "."]]], "h": 4, "n": 2}
//	{"end": {"frames": 9, "written": 7, "dropped": 2}}  Close: the run's tally
//
// n numbers every Frame call from 1, written or not, so a player can show
// the gaps thinning left. A delta changes the frame before it (the previous
// line with a frame or delta): h is the new number of rows (rows past it are
// gone), and each entry is [row, col, segment...]. A segment is a string,
// written as is, or [count, "c"], one character repeated. With col >= 0 the
// decoded text overwrites the row from that column (code points, as the
// rows are counted everywhere), the rest of the row unchanged; with col -1
// it is the whole row. Rows with escape codes (Paint) are only ever sent in
// whole frames.

// Frame options: a frame or delta line may also have, after its other
// fields, in this order,
//
//	"marks": [{"cells": [[y, x], ...], "style": "red"}, {"poly": [[y, x], ...], "style": "cyan"}]
//	"labels": [{"cells": [[y, x, "text"], ...], "style": "red"}, {"cells": [[y, x, "B2"]]}]
//	"hold": 3   or  "hold_ms": 300
//	"fade": 5   or  "fade_ms": 500
//
// and they belong to that frame alone: they are not inherited by the next
// delta and are not part of the row diff. A frame whose rows did not change
// is still its own line, a delta with an empty list ("delta": []), so its
// marks and labels have a frame to sit on. Text frames may have all four;
// heat lines (below) only "labels".
//
// "labels" puts text on cells, drawn over the cell (on a heat frame, in
// place of the cell's value). Each group is one style and its cells, a
// [y, x, "text"] each; style is a colour as for marks, and is left out for
// automatic (the view's foreground on text frames, black or white against
// the cell on heat frames). Groups are drawn in the order listed, later
// ones on top. Text is never empty and is stored as given, however long:
// the viewer fits it to the cell. Cells outside the frame stay in the file
// and are clipped by the viewer. Labels do not fade: fade is for marks.
//
// A mark is drawn over the rows, which stay as they are: "cells" are cells
// to highlight (tinted, with an outline), "poly" is a closed outline
// through the vertices' cell centres. y and x count rows and code points
// as everywhere, and may be outside the frame: the viewer clips. style is a
// colour as in a palette (CSS name, hex, ANSI name; no glyphs). Marks are
// drawn in the order listed.
//
// hold is how long the frame is shown: hold ticks of the player (a tick is
// 1000/fps ms), or hold_ms milliseconds whatever the fps; at most one of the
// two, and at least 1. fade is how long its marks stay after it ends,
// fading out linearly over the later frames: fade ticks or fade_ms ms (0:
// gone with the frame). Without them the defaults line's apply, else hold
// 1 and fade 0:
//
//	{"defaults": {"hold": 3, "fade_ms": 500}}
//
// holds the same four keys (at most one of each pair) and applies to the
// frames after it, like a palette line; a later defaults line replaces it
// entirely, and {"defaults": {}} goes back to hold 1, fade 0. A reader
// ignores fields it does not know, so older viewers just play the frames.

// Heat frames (format v1, shared with the dashboard): a frames file holds
// text frames or heat frames, never both. A heat file starts with a heat
// line, and a later one replaces it for the frames after it:
//
//	{"heat": {"scale": "gyr", "min": 0, "max": 50, "zero": "clear"}}
//
// scale is "gyr" (green → yellow → red) or "gray" (black → white); min and
// max are both there (a fixed range, values outside it clamped) or neither
// (the viewer picks the range); zero is "clear" (a cell that is exactly 0
// is not drawn) or "scale" (0 gets its colour on the scale). Palette lines
// in a heat file are ignored.
//
// The frame, delta and end lines are the ones above, with "labels" as the
// only frame option (no marks, hold or fade, and no defaults lines); what
// changes is what a row string means. Each cell is k characters, big-endian digits in base 64
// over heatDigits (A = 0, _ = 63), so a row of c cells is c·k characters
// (ASCII: characters, code points and bytes are the same). Rows may differ
// in length, and an empty row is "". Every whole frame says how its cells
// are encoded, as a type letter and k:
//
//	{"frame": ["AAB...", ...], "n": 7, "enc": "u2", "label": "..."}
//
//	u<k>  an unsigned integer, the digits as is (u1 0..63, u2 0..4095, up to u11)
//	z<k>  a signed integer, zigzag first: (v << 1) ^ (v >> 63), so 0, -1, 1, -2 → 0, 1, 2, 3
//	f6    a float32, its IEEE 754 bits as an unsigned integer in 6 digits;
//	      NaN and ±Inf are never drawn and are left out of the range
//
// A delta uses the enc of the last whole frame, and may start or end inside
// a cell: the viewer applies the characters, then decodes the cells. enc
// only changes on a whole frame: u becomes z once a value is negative, k
// grows when a value outgrows it, and neither goes back during the run.
// Integers beyond ±2^53 lose precision in the viewer (a JS number).
const heatDigits = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

// Thinning against the budget (Budget, per file): every frame is written
// until the file is 2/3 full, and the first frames and the first stretch
// always. Past 2/3 only every 2nd frame goes out, then every 4th, 8th, and
// so on, sparser as the run goes on, and the end of the budget is kept
// free for the run's last frames: once thinning starts, the newest
// keepLast frames wait in memory and Close writes them.
const (
	keepFirst     = 3       // frames always written
	keepLast      = 8       // frames Close writes at most, the last ones
	planDoublings = 16      // thinning plans room for runs 2^16 times longer
	firstLen      = 1 << 20 // bytes always written (or Budget/8, if smaller)
	runAt         = 4       // a run of this many equal characters becomes [n, "c"]
)

// FramesFile is a frames file: rows of text per frame, or a heat map per
// frame, played in the run's draw tab. Nil outside a draw run; every method
// on nil does nothing.
type FramesFile struct {
	f *file

	n                           int      // Frame calls so far
	written                     int      // frames written
	prev                        [][]rune // the last written frame, nil after a frame with escapes
	prevRaw                     []string // the same rows as strings, to skip unchanged rows fast
	enc                         string   // the enc of the last keyframe ("" for text)
	keySize                     int64    // bytes of the last keyframe
	sinceKy                     int64    // bytes of deltas since it
	recent                      int64    // a decaying maximum of recent delta lines
	held                        []pending
	stride, inStride, doublings int  // thinning past 2/3 (keep)
	thinned                     bool // said on stderr that frames are being dropped

	holds    int     // textFrames or heatFrames, once the first call said which
	mixed    bool    // said on stderr that the other kind is dropped
	heatOpts bool    // said on stderr that options other than labels on heat frames are dropped
	headed   bool    // a heat line went out (or waits in held)
	run      heatEnc // the heat encoding so far: it only ever widens
}

// What a frames file holds, set by its first frame, palette or heat call.
const (
	textFrames = 1 + iota
	heatFrames
)

// pending is a frame (or a palette, defaults or heat line) held back while
// thinning.
type pending struct {
	n     int
	label string
	rows  []string
	enc   string
	opts  frameOpts // marks, labels, hold and fade: this frame's only
	line  any       // a palette, defaults or heat line instead of a frame
}

// Frames opens $AOC_OUT/<name>.jsonl for frames (letters, digits, - and
// _). It returns nil when nothing is drawn: not a draw run, or no run
// folder. The same name returns the same file. Close it when the run is
// done (defer f.Close()): that writes the last frames thinning held back.
func Frames(name string) *FramesFile {
	f := open(name, "frames")
	if f == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.frames == nil {
		f.frames = &FramesFile{f: f}
	}
	return f.frames
}

// Palette colours the frames after it by character: '#' → "green". Colours
// are CSS names or hex ("#e06c75"), the ANSI colour names, or "dim" and
// "bold". A colour in a row itself (Paint) wins over the palette. An empty
// or nil palette ends the previous one.
//
// A value may also name a glyph, drawn in the cell when the pixel view
// shows cells big enough: "red arrow-up", "grey block". Glyphs: block,
// square, dot, circle, ring, cross, plus, diamond, arrow-up, arrow-down,
// arrow-left, arrow-right.
//
// Palettes are for text frames: on a heat file (see Heat) it is dropped.
func (fr *FramesFile) Palette(p map[rune]string) {
	if fr == nil {
		return
	}
	fr.palette(p)
}

func (fr *FramesFile) palette(p map[rune]string) {
	m := make(map[string]string, len(p))
	for r, c := range p {
		m[string(r)] = c
	}
	line := struct {
		Palette map[string]string `json:"palette"`
	}{m}
	fr.f.mu.Lock()
	defer fr.f.mu.Unlock()
	if fr.f.afterClose() || !fr.is(textFrames) {
		return
	}
	fr.addLine(line)
}

// addLine writes a palette, defaults or heat line (f.mu held), after the frames
// thinning holds back, if any: it must come after them.
func (fr *FramesFile) addLine(line any) {
	if len(fr.held) > 0 {
		fr.held = append(fr.held, pending{line: line})
		return
	}
	fr.f.emit(line, false)
}

// is reports whether the file holds kind (f.mu held), and makes it so on
// the first call. A call of the other kind is dropped, and the first one is
// said once on stderr: a heat file starts with its heat line, so text and
// heat cannot share a file.
func (fr *FramesFile) is(kind int) bool {
	if fr.holds == 0 {
		fr.holds = kind
	}
	if fr.holds == kind {
		return true
	}
	if !fr.mixed {
		fr.mixed = true
		have, sent := "text frames", "heat frames"
		if fr.holds == heatFrames {
			have, sent = sent, "text frames, palettes and defaults"
		}
		_, _ = fmt.Fprintf(os.Stderr, "draw: %s holds %s; %s sent to it are dropped\n", fr.f.name, have, sent)
	}
	return false
}

// Frame adds one frame: rows top to bottom (Paint for colour inside them)
// and an optional label, shown with the frame ("step 12"). Only what
// changed since the last frame is written, so redrawing the whole grid
// every step is cheap.
//
// Options mark up this frame alone: f.Frame("step 3", rows,
// draw.Highlight("red", draw.P(2, 5)), draw.Label("", draw.P(0, 0), "12"),
// draw.Hold(4)). See FrameOption.
//
// On nil it returns at once, and that check is inlined into the caller:
// an unguarded call outside a draw run takes about as long as an if. It is
// not free for the inliner, though: the inlined call costs about 67 of the
// caller's inline budget of 80, enough to stop a small helper from being
// inlined (lib/README.md, When to guard), so in a small hot helper guard it
// with `if aoc.DrawTag`. Its arguments are still computed, too; see the
// package doc. Hold and
// Fade options cost next to nothing; Highlight, Poly and the label options
// copy their cells.
func (fr *FramesFile) Frame(label string, rows []string, opts ...FrameOption) {
	if fr == nil {
		return
	}
	fr.frame(label, rows, opts)
}

// FrameBytes is Frame for a grid of bytes, one row per slice, such as
// the [][]byte most grid puzzles keep: pass the grid itself, no rows to
// build. The rows are copied, so the grid may change after the call. Like
// Frame it returns at once on nil.
func (fr *FramesFile) FrameBytes(label string, grid [][]byte, opts ...FrameOption) {
	if fr == nil {
		return
	}
	fr.frameBytes(label, grid, opts)
}

// FrameRunes is Frame for a grid of runes, one row per slice.
func (fr *FramesFile) FrameRunes(label string, grid [][]rune, opts ...FrameOption) {
	if fr == nil {
		return
	}
	fr.frameRunes(label, grid, opts)
}

// FrameCells is Frame for a grid of strings, one per cell, joined per row:
// {{"1", "10", "."}} is the row "110.". Give every cell the same width
// (one character, usually) or the columns shift.
func (fr *FramesFile) FrameCells(label string, grid [][]string, opts ...FrameOption) {
	if fr == nil {
		return
	}
	fr.frameCells(label, grid, opts)
}

// frameBytes and frameRunes are FrameBytes and FrameRunes past the nil
// check. They are not one generic function: escape analysis does not see
// through a generic call from another package, and the opts a day passes
// would be moved to the heap even on a nil handle.
func (fr *FramesFile) frameBytes(label string, grid [][]byte, opts []FrameOption) {
	fr.frame(label, gridRows(grid), opts)
}

func (fr *FramesFile) frameRunes(label string, grid [][]rune, opts []FrameOption) {
	fr.frame(label, gridRows(grid), opts)
}

// gridRows makes each row of a grid a string.
func gridRows[R []byte | []rune](grid []R) []string {
	rows := make([]string, len(grid))
	for i, r := range grid {
		rows[i] = string(r)
	}
	return rows
}

func (fr *FramesFile) frameCells(label string, grid [][]string, opts []FrameOption) {
	rows := make([]string, len(grid))
	for i, r := range grid {
		rows[i] = strings.Join(r, "")
	}
	fr.frame(label, rows, opts)
}

func (fr *FramesFile) frame(label string, rows []string, opts []FrameOption) {
	o := collect(opts)
	fr.f.mu.Lock()
	defer fr.f.mu.Unlock()
	if fr.f.afterClose() || !fr.is(textFrames) {
		return
	}
	fr.add(pending{label: label, rows: rows, opts: o})
}

// add numbers a frame and writes it or holds it back (f.mu held), text or
// heat alike: p.enc is "" for text, else the heat encoding of the rows.
// The rows are copied when the frame is held back.
func (fr *FramesFile) add(p pending) {
	fr.n++
	p.n = fr.n
	if !fr.thinned && fr.keep(fr.n) {
		fr.put(p)
		return
	}
	if !fr.thinned {
		fr.thinned = true
		_, _ = fmt.Fprintf(os.Stderr, "draw: %s is thinning frames to stay under its budget (%d MiB); Close writes the last ones\n", fr.f.name, Budget>>20)
	}
	p.rows = append([]string(nil), p.rows...)
	fr.hold(p)
}

// Close ends the frames file: the last frames thinning held back, an end
// line with the tally, then the file is closed. Later frames are dropped,
// and the first of them is said on stderr. Safe to call more than once, and on nil.
func (fr *FramesFile) Close() {
	if fr == nil {
		return
	}
	fr.f.mu.Lock()
	defer fr.f.mu.Unlock()
	if fr.f.closed {
		return
	}
	fr.writeHeld()
	fr.f.emit(struct {
		End endTally `json:"end"`
	}{endTally{fr.n, fr.written, fr.n - fr.written}}, true)
	fr.f.close()
}

// endTally is the end line's count of the run's frames.
type endTally struct {
	Frames  int `json:"frames"`
	Written int `json:"written"`
	Dropped int `json:"dropped"`
}

// keep decides whether frame n is written (see Thinning).
func (fr *FramesFile) keep(n int) bool {
	w := fr.f.written
	first := min(int64(firstLen), Budget/8)
	if n <= keepFirst || w < first {
		return true
	}
	soft := Budget * 2 / 3
	if w < soft {
		return true
	}
	hard := Budget - fr.reserve()
	if w >= hard || hard <= soft {
		return false
	}
	// Every 2nd frame at first, then every 4th, 8th, ...: the stride doubles
	// after each quota of kept frames. The quota shares the room left over
	// the doublings still to come (planDoublings), priced as keyframes, so
	// a run that goes on for very long still gets frames up to its end.
	if fr.stride == 0 {
		fr.stride = 2
	}
	if n%fr.stride != 0 {
		return false
	}
	fr.inStride++
	left := max(1, planDoublings-fr.doublings)
	if quota := (hard - w) / (max(fr.keySize, 1) * int64(left)); int64(fr.inStride) >= max(quota, 1) {
		fr.stride *= 2
		fr.inStride = 0
		fr.doublings++
	}
	return true
}

// reserve is the room kept for Close's last frames: a keyframe and a run of
// deltas, sized from what recent ones cost (half again, to be safe), at
// most a quarter of the budget.
func (fr *FramesFile) reserve() int64 {
	d := fr.recent
	if d == 0 {
		d = fr.keySize
	}
	return min((fr.keySize+(keepLast-1)*d)*3/2, Budget/4)
}

// hold is the delay line while thinning: the newest keepLast frames wait
// in held (with palette, defaults and heat lines among them, in order), so
// Close can always write the run's last frames. A frame that falls out of
// it is decided then: written if keep says so, else dropped, its options
// with it; the other lines go out as they fall out, so the colours and
// timing stay right either way.
func (fr *FramesFile) hold(p pending) {
	fr.held = append(fr.held, p)
	frames := 0
	for _, h := range fr.held {
		if h.line == nil {
			frames++
		}
	}
	for frames > keepLast {
		h := fr.held[0]
		fr.held = fr.held[1:]
		if h.line != nil {
			fr.f.emit(h.line, false)
			continue
		}
		frames--
		if fr.keep(h.n) {
			fr.put(h)
		}
	}
}

// writeHeld writes the held-back frames: the longest run of the last ones
// that fits what is left of the budget, and the palette, defaults and heat
// lines in force for it. The lines count against the budget like the
// frames: those among the run's frames as they are, and of those before it
// only the last of each kind, as a later one replaces an earlier one (the
// frames they coloured are not written). The last frame is tried even when
// it does not fit; the budget then drops it.
func (fr *FramesFile) writeHeld() {
	held := fr.held
	fr.held = nil
	lastFrame := -1
	for i, h := range held {
		if h.line == nil {
			lastFrame = i
		}
	}
	if lastFrame < 0 { // only lines (hold always keeps a frame): send them on
		for _, h := range lastLines(held) {
			fr.f.emit(h.line, false)
		}
		return
	}
	left := Budget - fr.f.written
	for s, h := range held {
		if h.line != nil {
			continue // a run starts at a frame; the lines before it are in lastLines
		}
		run := append(lastLines(held[:s]), held[s:]...)
		lines, ok := fr.encodeRun(run, left)
		if !ok && s < lastFrame {
			continue
		}
		for _, l := range lines {
			if l.b == nil {
				fr.f.emit(l.line, false) // did not marshal: emit says so and stops
				continue
			}
			if fr.f.write(l.b, false) && l.line == nil {
				fr.written++
			}
		}
		return
	}
}

// lastLines is the palette, defaults and heat lines among held that are
// still in force after it: the last of each kind, in order.
func lastLines(held []pending) []pending {
	seen := map[reflect.Type]bool{}
	var out []pending
	for i := len(held) - 1; i >= 0; i-- {
		if l := held[i].line; l != nil && !seen[reflect.TypeOf(l)] {
			seen[reflect.TypeOf(l)] = true
			out = append(out, held[i])
		}
	}
	slices.Reverse(out)
	return out
}

// encoded is one line ready to write: a frame, or a palette, defaults or
// heat line (line set; b is nil only when it did not marshal).
type encoded struct {
	b    []byte
	line any
}

// encodeRun encodes held frames and lines in order, starting from the
// current frame state, and reports whether all of them fit in left bytes.
// When they do, the state ends after the last frame (the caller writes
// them all); when not, it is as before (the caller tries a shorter run, or
// writes these anyway).
func (fr *FramesFile) encodeRun(run []pending, left int64) ([]encoded, bool) {
	save := *fr
	var out []encoded
	var size int64
	for _, h := range run {
		var b []byte
		if h.line != nil {
			var err error
			if b, err = marshalLine(h.line); err != nil {
				b = nil
			}
		} else {
			b = fr.encode(h)
		}
		out = append(out, encoded{b: b, line: h.line})
		size += int64(len(b))
	}
	if size > left {
		*fr = save
		return out, false
	}
	return out, true
}

// put encodes and writes one frame now.
func (fr *FramesFile) put(p pending) {
	if fr.f.write(fr.encode(p), false) {
		fr.written++
	}
}

// encode turns a frame into its line, a delta when that is cheaper, and
// moves the state (prev, keyframe sizes, enc) on as if it was written. A
// heat frame with another enc than the last keyframe is a keyframe: deltas
// use the enc of the keyframe before them. The frame's options go on the
// line it gets; that choice and the sizes kept for it are of the rows
// alone, as options are not carried on to the next frame.
func (fr *FramesFile) encode(p pending) []byte {
	n, label, rows, enc := p.n, p.label, p.rows, p.enc
	escapes := false
	for _, r := range rows {
		if strings.Contains(r, "\x1b") {
			escapes = true
			break
		}
	}
	var cur [][]rune
	if !escapes {
		cur = make([][]rune, len(rows))
		for i, r := range rows {
			if fr.prev != nil && i < len(fr.prevRaw) && fr.prevRaw[i] == r {
				cur[i] = fr.prev[i] // unchanged: never modified, safe to share
			} else {
				cur[i] = []rune(r)
			}
		}
	}
	var line []byte
	if fr.prev != nil && cur != nil && enc == fr.enc {
		d := delta(fr.prev, cur)
		b, _ := marshalLine(struct {
			Delta [][]any `json:"delta"`
			H     int     `json:"h"`
			N     int     `json:"n"`
			Label string  `json:"label,omitempty"`
		}{d, len(cur), n, label})
		if int64(len(b))*2 < fr.keySize && fr.sinceKy+int64(len(b)) < 4*fr.keySize {
			line = withOpts(b, &p.opts)
			fr.sinceKy += int64(len(b))
			fr.recent = max(int64(len(line)), fr.recent*15/16)
		}
	}
	if line == nil {
		if rows == nil {
			rows = []string{}
		}
		line, _ = marshalLine(struct {
			Frame []string `json:"frame"`
			N     int      `json:"n"`
			Enc   string   `json:"enc,omitempty"`
			Label string   `json:"label,omitempty"`
		}{rows, n, enc, label})
		fr.keySize, fr.sinceKy, fr.enc = int64(len(line)), 0, enc
		line = withOpts(line, &p.opts)
	}
	fr.prev, fr.prevRaw = cur, nil
	if cur != nil {
		fr.prevRaw = append([]string(nil), rows...)
	}
	return line
}

// delta lists the row changes from prev to cur (see the format above).
func delta(prev, cur [][]rune) [][]any {
	d := make([][]any, 0)
	for i, row := range cur {
		if i >= len(prev) || len(prev[i]) != len(row) {
			d = append(d, append([]any{i, -1}, segments(row)...))
			continue
		}
		old := prev[i]
		if len(row) == 0 || &row[0] == &old[0] {
			continue // the same row (encode shares unchanged rows)
		}
		lo := 0
		for lo < len(row) && row[lo] == old[lo] {
			lo++
		}
		if lo == len(row) {
			continue
		}
		hi := len(row) - 1
		for row[hi] == old[hi] {
			hi--
		}
		d = append(d, append([]any{i, lo}, segments(row[lo:hi+1])...))
	}
	return d
}

// segments encodes text as strings and [count, "c"] runs.
func segments(text []rune) []any {
	var out []any
	var lit []rune
	for i := 0; i < len(text); {
		j := i
		for j < len(text) && text[j] == text[i] {
			j++
		}
		if j-i >= runAt {
			if len(lit) > 0 {
				out = append(out, string(lit))
				lit = lit[:0]
			}
			out = append(out, []any{j - i, string(text[i])})
		} else {
			lit = append(lit, text[i:j]...)
		}
		i = j
	}
	if len(lit) > 0 {
		out = append(out, string(lit))
	}
	return out
}

// marshalLine is v as one JSON line.
func marshalLine(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	return append(b, '\n'), err
}
