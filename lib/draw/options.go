package draw

import (
	"encoding/json"
	"time"
)

// YXer is a cell position: row y, column x (code points, as rows are
// counted everywhere). Pt is one; give your own point type a YX method to
// pass it to Highlight and Poly as it is.
type YXer interface{ YX() (y, x int) }

// Pt is a cell position, row Y and column X: draw.P(3, 5).
type Pt struct{ Y, X int }

// YX returns the row and the column.
func (p Pt) YX() (int, int) { return p.Y, p.X }

// P is the cell at row y, column x.
func P(y, x int) Pt { return Pt{y, x} }

// FrameOption changes one frame: Highlight and Poly mark cells, Hold and
// HoldFor set how long it is shown, Fade and FadeFor how long its marks
// stay after it. Pass any number to Frame, FrameBytes, FrameRunes or
// FrameCells; for timing the last one given wins.
type FrameOption struct {
	kind optKind
	n    int   // ticks or milliseconds, for timing
	mark *mark // for a mark (a pointer: options are passed by value, keep them small)
}

type optKind uint8

const (
	optMark optKind = 1 + iota
	optHold
	optHoldMs
	optFade
	optFadeMs
)

// mark is one entry of a frame's "marks": cells to highlight, or the
// vertices of a closed outline.
type mark struct {
	Cells [][2]int `json:"cells,omitempty"`
	Poly  [][2]int `json:"poly,omitempty"`
	Style string   `json:"style"`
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
	Marks []mark `json:"marks,omitempty"`
	timing
}

func (o *frameOpts) empty() bool {
	return o.Marks == nil && o.Hold == nil && o.HoldMs == nil && o.Fade == nil && o.FadeMs == nil
}

// collect gathers opts; a later hold or fade replaces an earlier one. Marks
// without cells draw nothing and are left out.
func collect(opts []FrameOption) frameOpts {
	var o frameOpts
	for _, op := range opts {
		n := op.n
		switch op.kind {
		case optMark:
			if op.mark != nil && (op.mark.Cells != nil || op.mark.Poly != nil) {
				o.Marks = append(o.Marks, *op.mark)
			}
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

// withOpts adds o's fields to an encoded line (a JSON object and a
// newline): the frame's own fields first, then marks, hold and fade.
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
// Only Hold, HoldFor, Fade and FadeFor count; marks given here are
// ignored. A later call replaces it entirely, and Defaults() with nothing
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
