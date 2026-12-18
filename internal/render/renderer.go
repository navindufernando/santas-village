package render

import (
	"math"

	"santas-village/internal/geom"
)

// Ramp lists characters from light to heavy; brighter points use heavier
// characters.
const Ramp = ".:-=+*xvo#&%@W"

// SkyDepth is the depth given to the moon and stars, which sit behind
// everything.
const SkyDepth = 99

// Cell is one character on screen.
type Cell struct {
	Ch      byte // 0 = nothing drawn
	R, G, B uint8
	Z       float64 // depth (distance from the camera)
	Obj     bool    // part of an object; snow never covers these
}

// NewCell makes a cell from a colour in the 0..1 range.
func NewCell(ch byte, col geom.Vec, depth float64, obj bool) Cell {
	return Cell{ch, To8(col.X), To8(col.Y), To8(col.Z), depth, obj}
}

// Renderer holds the character grid and the camera.
type Renderer struct {
	cols, rows int
	cells      []Cell
	buf        []byte
	truecolor  bool
	cam        camera
}

// New makes a renderer. truecolor chooses 24-bit colour; otherwise the
// 256-colour palette is used.
func New(cols, rows int, truecolor bool) *Renderer {
	r := &Renderer{truecolor: truecolor}
	r.Resize(cols, rows)
	r.SetCamera(0)
	return r
}

// Resize changes the grid size (call it when the terminal is resized).
func (r *Renderer) Resize(cols, rows int) {
	r.cols, r.rows = cols, rows
	r.cells = make([]Cell, cols*rows)
	r.cam.scale = math.Min(float64(rows)*0.42, float64(cols)/6.4)
}

// Size returns the grid width and height in characters.
func (r *Renderer) Size() (cols, rows int) { return r.cols, r.rows }

// Clear empties the grid before a new frame.
func (r *Renderer) Clear() {
	for i := range r.cells {
		r.cells[i] = Cell{Z: math.Inf(1)}
	}
}

// Plot draws an object character at screen position (sx, sy) if nothing
// nearer is already there.
func (r *Renderer) Plot(sx, sy, depth float64, ch byte, col geom.Vec) {
	if c := r.cellAt(sx, sy, depth); c != nil && depth < c.Z {
		*c = NewCell(ch, col, depth, true)
	}
}

// PlotSnow is like Plot, but a snowflake never covers an object, so the
// snow can't hide the village.
func (r *Renderer) PlotSnow(sx, sy, depth float64, ch byte, col geom.Vec) {
	if c := r.cellAt(sx, sy, depth); c != nil && !c.Obj && depth < c.Z {
		*c = NewCell(ch, col, depth, false)
	}
}

// At returns the cell at (x, y). x and y must be inside the grid.
func (r *Renderer) At(x, y int) Cell { return r.cells[y*r.cols+x] }

// Set replaces the cell at (x, y), ignoring depth. Off-grid positions are ignored.
func (r *Renderer) Set(x, y int, c Cell) {
	if x >= 0 && y >= 0 && x < r.cols && y < r.rows {
		r.cells[y*r.cols+x] = c
	}
}

// IsEmpty reports whether nothing at all has been drawn at (x, y) yet.
func (r *Renderer) IsEmpty(x, y int) bool {
	c := r.At(x, y)
	return c.Ch == 0 && math.IsInf(c.Z, 1)
}

func (r *Renderer) cellAt(sx, sy, depth float64) *Cell {
	x, y := int(math.Round(sx)), int(math.Round(sy))
	if depth <= 0 || x < 0 || y < 0 || x >= r.cols || y >= r.rows {
		return nil
	}
	return &r.cells[y*r.cols+x]
}

// Glyph picks a character for a brightness from 0 to 1.
func Glyph(brightness float64) byte {
	return Ramp[int(geom.Clamp(brightness, 0, 1)*float64(len(Ramp)-1)+0.5)]
}

// To8 converts a 0..1 colour channel to 0..255.
func To8(v float64) uint8 { return uint8(geom.Clamp(v, 0, 1)*255 + 0.5) }
