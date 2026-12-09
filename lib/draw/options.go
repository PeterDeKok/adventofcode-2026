package draw

import (
	"encoding/json"
	"strconv"
	"time"
)

// YXer is a cell position: row y, column x (code points, as rows are
// counted everywhere). Pt is one; give your own point type a YX method to
// pass it to Highlight, Poly and Label as it is.
type YXer interface{ YX() (y, x int) }

// Pt is a cell position, row Y and column X: draw.P(3, 5).
type Pt struct{ Y, X int }

// YX returns the row and the column.
func (p Pt) YX() (int, int) { return p.Y, p.X }

// P is the cell at row y, column x.
func P(y, x int) Pt { return Pt{y, x} }

// FrameOption changes one frame: Highlight and Poly mark cells, Label,
// Labels and LabelGrid put text on cells, Hold and HoldFor set how long it
// is shown, Fade and FadeFor how long its marks stay after it. Pass any
// number to Frame, FrameBytes, FrameRunes or FrameCells; for timing the
// last one given wins. Heat frames (HeatInts, HeatBytes, HeatFloats) take
// only the label options.
type FrameOption struct {
	kind optKind
	n    int   // ticks or milliseconds, for timing
	mark *mark // for a mark or a label group (a pointer: options are passed by value, keep them small)
}

type optKind uint8

const (
	optMark optKind = 1 + iota
	optHold
	optHoldMs
	optFade
	optFadeMs
	optLabel
)

// mark is one entry of a frame's "marks": cells to highlight, or the
// vertices of a closed outline. A label option uses it too, for its style
// and labels, so that FrameOption keeps one pointer; labels never go into
// "marks".
type mark struct {
	Cells  [][2]int    `json:"cells,omitempty"`
	Poly   [][2]int    `json:"poly,omitempty"`
	Style  string      `json:"style"`
	labels []CellLabel // for optLabel: never empty
}

// Highlight marks cells on this frame: the viewer tints them in style and
// outlines them; the characters stay as they are. style is a palette
// colour (CSS name, hex, or an ANSI name; no glyphs). Cells outside the
// grid are kept and clipped by the viewer. Several marks on one frame are
// drawn in the order given.
func Highlight[T YXer](style string, cells ...T) FrameOption {
	return FrameOption{kind: optMark, mark: &mark{Cells: yxs(cells), Style: style}}
}

// Poly draws a closed outline on this frame through the centres of the
// vertices' cells, in style (as Highlight): Poly("cyan", P(0, 0), P(0, 4),
// P(3, 4)) is a triangle.
func Poly[T YXer](style string, vertices ...T) FrameOption {
	return FrameOption{kind: optMark, mark: &mark{Poly: yxs(vertices), Style: style}}
}

func yxs[T YXer](ps []T) [][2]int {
	if len(ps) == 0 {
		return nil
	}
	out := make([][2]int, len(ps))
	for i, p := range ps {
		y, x := p.YX()
		out[i] = [2]int{y, x}
	}
	return out
}

// CellLabel is text for the cell at row Y, column X: draw.L(2, 5, "12").
type CellLabel struct {
	Y, X int
	Text string
}

// L is the label text for the cell at row y, column x.
func L(y, x int, text string) CellLabel { return CellLabel{y, x, text} }

// Label puts text on one cell of this frame, drawn over the cell by the
// viewer: draw.Label("red", draw.P(2, 5), "12"). Text may be longer than a
// character; it is stored as given and the viewer fits it to the cell
// (and shows it whole on hover). style is a colour as for Highlight, or ""
// for automatic: the view's foreground on text frames, black or white
// against the cell's colour on heat frames. Labels do not fade. Empty text
// adds nothing. Labels work on text and heat frames alike.
func Label[T YXer](style string, at T, text string) FrameOption {
	if text == "" {
		return FrameOption{}
	}
	y, x := at.YX()
	return FrameOption{kind: optLabel, mark: &mark{Style: style, labels: []CellLabel{{y, x, text}}}}
}

// Labels puts text on many cells in one style: draw.Labels("red",
// draw.L(2, 5, "12"), draw.L(3, 1, "B")). Labels with empty text are left
// out; the rest are copied. As Label otherwise. One Labels option is one
// group of labels: several are drawn in the order given, later ones on top.
func Labels(style string, labels ...CellLabel) FrameOption {
	n := 0
	for _, l := range labels {
		if l.Text != "" {
			n++
		}
	}
	if n == 0 {
		return FrameOption{}
	}
	out := make([]CellLabel, 0, n)
	for _, l := range labels {
		if l.Text != "" {
			out = append(out, l)
		}
	}
	return FrameOption{kind: optLabel, mark: &mark{Style: style, labels: out}}
}

// LabelGrid labels a whole grid: grid[y][x] on cell (y, x), "" leaves the
// cell out. The cells it keeps are copied, so the grid may change after
// the call, and the file lists them one by one as Labels would: this
// spares the loop, not bytes. As Label otherwise.
func LabelGrid(style string, grid [][]string) FrameOption {
	n := 0
	for _, row := range grid {
		for _, t := range row {
			if t != "" {
				n++
			}
		}
	}
	if n == 0 {
		return FrameOption{}
	}
	out := make([]CellLabel, 0, n)
	for y, row := range grid {
		for x, t := range row {
			if t != "" {
				out = append(out, CellLabel{y, x, t})
			}
		}
	}
	return FrameOption{kind: optLabel, mark: &mark{Style: style, labels: out}}
}

// labelGroup is one entry of a frame's "labels".
type labelGroup struct {
	Cells labelCells `json:"cells"`
	Style string     `json:"style,omitempty"`
}

// labelCells encodes as [[y, x, "text"], ...].
type labelCells []CellLabel

// MarshalJSON writes the cells by hand: a grid of labels is many of them.
func (c labelCells) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, 16*len(c)+2)
	b = append(b, '[')
	for i, l := range c {
		if i > 0 {
			b = append(b, ',')
		}
		b = append(b, '[')
		b = strconv.AppendInt(b, int64(l.Y), 10)
		b = append(b, ',')
		b = strconv.AppendInt(b, int64(l.X), 10)
		b = append(b, ',')
		b = appendString(b, l.Text)
		b = append(b, ']')
	}
	return append(b, ']'), nil
}

// appendString appends s as a JSON string, as encoding/json writes it:
// plain ASCII as is, anything else through json.Marshal.
func appendString(b []byte, s string) []byte {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c < 0x20 || c >= 0x7f || c == '"' || c == '\\' || c == '<' || c == '>' || c == '&' {
			q, _ := json.Marshal(s)
			return append(b, q...)
		}
	}
	b = append(b, '"')
	b = append(b, s...)
	return append(b, '"')
}

// Hold shows this frame for n ticks of the player instead of 1 (a tick is
// one step at the player's fps). Less than 1 is 1.
func Hold(frames int) FrameOption { return FrameOption{kind: optHold, n: max(frames, 1)} }

// HoldFor shows this frame for d, whatever the player's fps (rounded to
// milliseconds, at least 1).
func HoldFor(d time.Duration) FrameOption {
	return FrameOption{kind: optHoldMs, n: max(int(d.Round(time.Millisecond).Milliseconds()), 1)}
}

// Fade keeps this frame's marks after it, fading out over the next n
// ticks. Without it (or with Defaults) they go with the frame: Fade(0).
func Fade(frames int) FrameOption { return FrameOption{kind: optFade, n: max(frames, 0)} }

// FadeFor fades this frame's marks out over d after it ends (rounded to
// milliseconds).
func FadeFor(d time.Duration) FrameOption {
	return FrameOption{kind: optFadeMs, n: max(int(d.Round(time.Millisecond).Milliseconds()), 0)}
}

// timing is a frame's hold and fade, or a defaults line's: at most one of
// each pair is set.
type timing struct {
	Hold   *int `json:"hold,omitempty"`
	HoldMs *int `json:"hold_ms,omitempty"`
	Fade   *int `json:"fade,omitempty"`
	FadeMs *int `json:"fade_ms,omitempty"`
}

// frameOpts is what a frame's options add to its line.
type frameOpts struct {
	Marks  []mark       `json:"marks,omitempty"`
	Labels []labelGroup `json:"labels,omitempty"`
	timing
}

func (o *frameOpts) empty() bool {
	return o.Marks == nil && o.Labels == nil && o.Hold == nil && o.HoldMs == nil && o.Fade == nil && o.FadeMs == nil
}

// collect gathers opts; a later hold or fade replaces an earlier one. Marks
// without cells draw nothing and are left out, and so are label options
// without labels (they are FrameOption{}).
func collect(opts []FrameOption) frameOpts {
	var o frameOpts
	for _, op := range opts {
		n := op.n
		switch op.kind {
		case optMark:
			if op.mark != nil && (op.mark.Cells != nil || op.mark.Poly != nil) {
				o.Marks = append(o.Marks, *op.mark)
			}
		case optLabel:
			o.Labels = append(o.Labels, labelGroup{op.mark.labels, op.mark.Style})
		case optHold:
			o.Hold, o.HoldMs = &n, nil
		case optHoldMs:
			o.Hold, o.HoldMs = nil, &n
		case optFade:
			o.Fade, o.FadeMs = &n, nil
		case optFadeMs:
			o.Fade, o.FadeMs = nil, &n
		}
	}
	return o
}

// collectLabels gathers the label options of a heat frame, and reports
// whether it was given others: heat frames take labels only, the rest is
// dropped.
func collectLabels(opts []FrameOption) (o frameOpts, dropped bool) {
	for _, op := range opts {
		switch op.kind {
		case optLabel:
			o.Labels = append(o.Labels, labelGroup{op.mark.labels, op.mark.Style})
		case 0:
			// a label option with nothing left: nothing to drop
		default:
			dropped = true
		}
	}
	return o, dropped
}

// withOpts adds o's fields to an encoded line (a JSON object and a
// newline): the frame's own fields first, then marks, labels, hold and
// fade.
func withOpts(line []byte, o *frameOpts) []byte {
	if o.empty() {
		return line
	}
	b, err := json.Marshal(o)
	if err != nil || len(b) <= 2 {
		return line
	}
	out := make([]byte, 0, len(line)+len(b))
	out = append(out, line[:len(line)-2]...) // without "}\n"
	out = append(out, ',')
	out = append(out, b[1:]...)
	return append(out, '\n')
}

// Defaults sets the hold and fade of the frames after it, for those that
// do not set their own: f.Defaults(draw.Hold(2), draw.FadeFor(time.Second)).
// Only Hold, HoldFor, Fade and FadeFor count; marks and labels given here
// are ignored. A later call replaces it entirely, and Defaults() with nothing
// goes back to 1 tick and no fade. On nil it returns at once.
//
// Defaults are for text frames: on a heat file (see Heat) it is dropped.
func (fr *FramesFile) Defaults(opts ...FrameOption) {
	if fr == nil {
		return
	}
	fr.defaults(opts)
}

func (fr *FramesFile) defaults(opts []FrameOption) {
	line := struct {
		Defaults timing `json:"defaults"`
	}{collect(opts).timing}
	fr.f.mu.Lock()
	defer fr.f.mu.Unlock()
	if fr.f.afterClose() || !fr.is(textFrames) {
		return
	}
	fr.addLine(line)
}
