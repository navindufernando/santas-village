package render_test

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"santas-village/internal/geom"
	"santas-village/internal/render"
)

func TestTo256(t *testing.T) {
	cases := []struct {
		r, g, b uint8
		want    int
	}{
		{0, 0, 0, 16},        // black
		{255, 255, 255, 255}, // white (top of the grey ramp)
		{255, 0, 0, 196},     // pure red
		{0, 255, 0, 46},      // pure green
		{0, 0, 255, 21},      // pure blue
	}
	for _, c := range cases {
		if got := render.To256(c.r, c.g, c.b); got != c.want {
			t.Errorf("To256(%d,%d,%d) = %d, want %d", c.r, c.g, c.b, got, c.want)
		}
	}
}

func TestLookAtPointIsMidScreen(t *testing.T) {
	r := render.New(100, 40, true)
	sx, sy, depth := r.Project(geom.Vec{Y: 0.6})
	if math.Abs(sx-50) > 1e-9 || math.Abs(sy-20.8) > 1e-9 {
		t.Fatalf("look-at point drawn at (%.2f, %.2f), want (50, 20.8)", sx, sy)
	}
	if math.Abs(depth-render.CameraDistance) > 1e-9 {
		t.Fatalf("depth = %v, want %v", depth, render.CameraDistance)
	}
}

func TestNearerWins(t *testing.T) {
	r := render.New(10, 5, true)
	r.Clear()
	r.Plot(3, 2, 5, 'a', geom.Vec{X: 1})
	r.Plot(3, 2, 7, 'b', geom.Vec{X: 1}) // farther: hidden
	r.Plot(3, 2, 2, 'c', geom.Vec{X: 1}) // nearer: wins
	if got := r.At(3, 2).Ch; got != 'c' {
		t.Fatalf("cell = %q, want 'c'", got)
	}
}

func TestSnowNeverCoversObjects(t *testing.T) {
	r := render.New(10, 5, true)
	r.Clear()
	r.Plot(3, 2, 5, '#', geom.Vec{X: 1})
	r.PlotSnow(3, 2, 1, '*', geom.Vec{X: 1, Y: 1, Z: 1}) // nearer, but still hidden
	if got := r.At(3, 2).Ch; got != '#' {
		t.Fatalf("cell = %q, want the object '#'", got)
	}
	r.PlotSnow(4, 2, 1, '*', geom.Vec{X: 1, Y: 1, Z: 1}) // open sky: shows
	if got := r.At(4, 2).Ch; got != '*' {
		t.Fatalf("cell = %q, want snow '*'", got)
	}
}

func TestFlushWritesEveryRow(t *testing.T) {
	r := render.New(8, 3, false)
	r.Clear()
	r.Plot(1, 1, 1, 'x', geom.Vec{X: 1})
	var out bytes.Buffer
	if err := r.Flush(&out); err != nil {
		t.Fatal(err)
	}
	s := out.String()
	if n := strings.Count(s, "\r\n"); n != 2 {
		t.Errorf("got %d line breaks, want 2", n)
	}
	if !strings.Contains(s, "\x1b[38;5;196mx") {
		t.Errorf("expected a red 'x' in 256-colour mode, got %q", s)
	}
}

func TestGlyph(t *testing.T) {
	if render.Glyph(-1) != render.Ramp[0] || render.Glyph(2) != render.Ramp[len(render.Ramp)-1] {
		t.Fatal("Glyph should clamp to the ends of the ramp")
	}
}
