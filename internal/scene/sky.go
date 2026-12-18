package scene

import (
	"math"

	"santas-village/internal/geom"
	"santas-village/internal/render"
)

// Moon placement, as fractions of the screen size.
const (
	moonX      = 0.15
	moonY      = 0.13
	moonRadius = 0.085 // of the screen height
)

// craters on the moon: x, y (in moon radii) and size
var craters = [][3]float64{{-0.3, -0.25, 0.22}, {0.25, 0.1, 0.3}, {-0.1, 0.45, 0.16}, {0.4, -0.4, 0.12}}

// drawSky fills the empty sky with the moon and twinkling stars.
func (s *Scene) drawSky(r *render.Renderer, t float64) {
	s.drawMoon(r)
	cols, rows := r.Size()
	for _, st := range s.skyStars {
		x, y := int(st[0]*float64(cols)), int(st[1]*float64(rows))
		if x >= cols || y >= rows || !r.IsEmpty(x, y) {
			continue
		}
		twinkle := 0.5 + 0.5*math.Sin(t*2+st[2])
		ch := byte('.')
		if twinkle > 0.92 {
			ch = '+'
		}
		v := 0.3 + 0.5*twinkle
		r.Set(x, y, render.NewCell(ch, geom.Vec{X: v, Y: v, Z: v * 1.1}, render.SkyDepth, false))
	}
}

// drawMoon draws a shaded moon with craters and a faint glow around it.
func (s *Scene) drawMoon(r *render.Renderer) {
	cols, rows := r.Size()
	mx, my := float64(cols)*moonX, float64(rows)*moonY
	rm := float64(rows) * moonRadius
	for y := int(my - rm*1.8); y <= int(my+rm*1.8); y++ {
		for x := int(mx - rm*3.6); x <= int(mx+rm*3.6); x++ {
			if x < 0 || y < 0 || x >= cols || y >= rows || !r.IsEmpty(x, y) {
				continue
			}
			dx, dy := (float64(x)-mx)/render.Aspect/rm, (float64(y)-my)/rm
			d := math.Hypot(dx, dy)
			switch {
			case d < 1: // the moon itself, lit from the upper left
				nz := math.Sqrt(1 - d*d)
				light := 0.35 + 0.65*geom.Clamp(-0.45*dx-0.25*dy+0.85*nz, 0, 1)
				for _, c := range craters {
					if math.Hypot(dx-c[0], dy-c[1]) < c[2] {
						light *= 0.75
					}
				}
				col := geom.Vec{X: 0.98 * light, Y: 0.94 * light, Z: 0.78 * light}
				r.Set(x, y, render.NewCell(render.Glyph(light), col, render.SkyDepth, false))
			case d < 1.7 && (x*7+y*13)%5 == 0: // glow
				g := (1.7 - d) / 0.7 * 0.35
				r.Set(x, y, render.NewCell('.', geom.Vec{X: g, Y: g, Z: g * 1.2}, render.SkyDepth, false))
			}
		}
	}
}
