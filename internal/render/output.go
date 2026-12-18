package render

import (
	"io"
	"strconv"
)

// Background is the escape code for the night-sky background colour.
func (r *Renderer) Background() string {
	if r.truecolor {
		return "\x1b[48;2;6;8;20m"
	}
	return "\x1b[48;5;233m"
}

// Flush writes the whole frame to w in one go. It moves the cursor home
// and redraws over the previous frame (no clearing, so no flicker), and
// only sends a colour code when the colour changes.
func (r *Renderer) Flush(w io.Writer) error {
	b := r.buf[:0]
	b = append(b, "\x1b[H"...)
	b = append(b, r.Background()...)
	lastR, lastG, lastB := -1, -1, -1
	for y := 0; y < r.rows; y++ {
		for x := 0; x < r.cols; x++ {
			c := r.cells[y*r.cols+x]
			if c.Ch == 0 || c.Ch == ' ' {
				b = append(b, ' ')
				continue
			}
			if int(c.R) != lastR || int(c.G) != lastG || int(c.B) != lastB {
				b = r.appendColor(b, c)
				lastR, lastG, lastB = int(c.R), int(c.G), int(c.B)
			}
			b = append(b, c.Ch)
		}
		if y < r.rows-1 {
			b = append(b, '\r', '\n')
		}
	}
	r.buf = b
	_, err := w.Write(b)
	return err
}

func (r *Renderer) appendColor(b []byte, c Cell) []byte {
	if r.truecolor {
		b = append(b, "\x1b[38;2;"...)
		b = strconv.AppendInt(b, int64(c.R), 10)
		b = append(b, ';')
		b = strconv.AppendInt(b, int64(c.G), 10)
		b = append(b, ';')
		b = strconv.AppendInt(b, int64(c.B), 10)
	} else {
		b = append(b, "\x1b[38;5;"...)
		b = strconv.AppendInt(b, int64(To256(c.R, c.G, c.B)), 10)
	}
	return append(b, 'm')
}

// To256 maps an RGB colour to the nearest colour in the xterm 256-colour
// palette (for terminals without 24-bit colour, like macOS Terminal).
func To256(r, g, b uint8) int {
	hi, lo := max(r, g, b), min(r, g, b)
	if hi-lo < 12 { // grey: use the 24-step grey ramp
		if hi < 8 {
			return 16
		}
		return 232 + min(23, (int(hi)-8)/10)
	}
	level := func(v uint8) int { // 0..5 on the colour cube
		switch {
		case v < 48:
			return 0
		case v < 115:
			return 1
		}
		return (int(v) - 35) / 40
	}
	return 16 + 36*level(r) + 6*level(g) + level(b)
}
