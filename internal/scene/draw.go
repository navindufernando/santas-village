package scene

import (
	"math"

	"santas-village/internal/geom"
	"santas-village/internal/model"
	"santas-village/internal/render"
)

// Draw paints the scene at time t. Order matters only for things that
// ignore depth (sky and text come last).
func (s *Scene) Draw(r *render.Renderer, t float64) {
	r.Clear()
	r.DrawSnowfield(t, model.HillsStartZ)
	s.drawWorld(r, t)
	s.drawStar(r, t)
	s.drawSanta(r, t)
	s.drawGifts(r, t)
	s.drawParticles(r)
	s.drawSnow(r)
	s.drawSky(r, t)
	s.drawGreeting(r, t)
}

// drawWorld draws everything that stays in place. Points that have just
// appeared (the tree building itself) sparkle white for a moment.
func (s *Scene) drawWorld(r *render.Renderer, t float64) {
	for i := range s.world {
		p := &s.world[i]
		if t < p.T0 {
			continue
		}
		sx, sy, depth := r.Project(p.P)
		if depth < 0 {
			continue
		}
		ch, col, ok := s.shade(r, p, p.N, depth, t, geom.Vec{})
		if !ok {
			continue
		}
		if age := t - p.T0; p.T0 > 0 && age < sparkleTime {
			ch, col = "**+"[int(age/sparkleTime*3)], geom.Lerp(model.White, col, age/sparkleTime)
		}
		r.Plot(sx, sy, depth, ch, col)
	}
}

// drawStar draws the tree-top star (always facing the camera) with
// slowly turning rays.
func (s *Scene) drawStar(r *render.Renderer, t float64) {
	if t < starStart {
		return
	}
	cx, cy, depth := r.Project(geom.Vec{Y: model.StarHeight})
	k := r.Scale(depth)
	age := t - starStart
	grow := geom.PopScale(age)
	for _, o := range s.star {
		twinkle := 0.8 + 0.2*math.Sin(t*6+o[0]*90)
		col := geom.Lerp(model.White, model.Gold, math.Hypot(o[0], o[1])/model.StarOuterRadius).Mul(twinkle)
		if age < sparkleTime {
			col = model.White
		}
		r.Plot(cx+o[0]*grow*k*render.Aspect, cy-o[1]*grow*k, depth-0.3, render.Glyph(0.8+0.2*twinkle), col)
	}
	for ray := 0; ray < 4; ray++ {
		a := t*0.7 + float64(ray)*math.Pi/4
		length := (0.16 + 0.04*math.Sin(t*3+float64(ray))) * k
		ch := "-\\|/"[int(math.Round(geom.Wrap(a)/(math.Pi/4)))%4]
		for j := 0.55; j < 1; j += 0.08 {
			for _, dir := range []float64{-1, 1} {
				x := cx + dir*math.Cos(a)*length*j*render.Aspect
				y := cy - dir*math.Sin(a)*length*j
				r.Plot(x, y, depth-0.25, ch, model.Gold.Mul(1.1-j*0.6))
			}
		}
	}
}

// drawSanta draws the sleigh team and the rainbow trail behind it.
func (s *Scene) drawSanta(r *render.Renderer, t float64) {
	pz := s.flight.poseAt(t)
	if !pz.ok {
		return
	}
	for i := range s.santa {
		p := &s.santa[i]
		local := p.P
		if p.Kind == model.Leg { // gallop: swing the leg around the hip
			local.X += math.Sin(t*14+p.Aux) * (p.U - local.Y) * 0.9
		}
		sx, sy, depth := r.Project(pz.place(local, santaSize))
		if depth < 0 {
			continue
		}
		ch, col, _ := s.shade(r, p, pz.turn(p.N), depth, t, geom.Vec{})
		r.Plot(sx, sy, depth, ch, col)
	}
	s.drawRainbow(r, t)
}

// drawRainbow draws six coloured bands along where the sleigh has just
// been, waving gently and fading towards the end.
func (s *Scene) drawRainbow(r *render.Renderer, t float64) {
	for back := 0.0; back < trailSeconds; back += 0.008 {
		q := s.flight.poseAt(t - back)
		if !q.ok {
			break
		}
		fade := 1 - back/trailSeconds
		origin := q.place(geom.Vec{X: -0.15, Y: 0.06}, santaSize) // behind the sleigh
		for band, colour := range model.Rainbow {
			for sub := 0.0; sub < 1; sub += 0.5 {
				off := (float64(band)+sub-3)*0.024 + 0.018*math.Sin(back*7-t*5)*(back/trailSeconds)
				for _, across := range []float64{-0.025, 0.025} {
					sx, sy, depth := r.Project(origin.Add(q.up.Mul(off)).Add(q.side.Mul(across)))
					r.Plot(sx, sy, depth, render.Glyph(0.45+0.55*fade), colour.Mul(0.35+0.75*fade))
				}
			}
		}
	}
}

// drawGifts draws the presents falling into chimneys, spinning as they go.
func (s *Scene) drawGifts(r *render.Renderer, t float64) {
	for _, g := range s.gifts {
		gt := t - g.t0
		pos := geom.Vec{X: g.x, Y: g.height(t), Z: g.z}
		c, sn := math.Cos(gt*5), math.Sin(gt*5)
		for i := range s.giftModel {
			p := &s.giftModel[i]
			sx, sy, depth := r.Project(geom.RotY(p.P.Mul(giftSize), c, sn).Add(pos))
			ch, col, _ := s.shade(r, p, geom.RotY(p.N, c, sn), depth, t, g.colour)
			r.Plot(sx, sy, depth, ch, col)
		}
	}
}

func (s *Scene) drawParticles(r *render.Renderer) {
	for _, p := range s.particles {
		k := p.life / p.maxLife // 1 when new, 0 when gone
		sx, sy, depth := r.Project(p.pos)
		if p.smoke {
			r.Plot(sx, sy, depth, ".:~o"[min(3, int((1-k)*4))], p.colour.Mul(0.25+0.6*k))
		} else {
			r.Plot(sx, sy, depth-0.05, "..+**"[int(k*4.99)], p.colour.Mul(0.4+0.7*k))
		}
	}
}

// drawSnow: nearer flakes are bigger and brighter. Snow only shows in open
// sky and over the ground, so it never hides the village.
func (s *Scene) drawSnow(r *render.Renderer) {
	for _, f := range s.snow {
		sx, sy, depth := r.Project(f.p)
		if depth < 0 {
			continue
		}
		ch, v := byte('.'), 0.45
		switch {
		case depth < render.CameraDistance-1.2:
			ch, v = '*', 1
		case depth < render.CameraDistance+0.2:
			ch, v = '+', 0.8
		case depth < render.CameraDistance+1.5:
			ch, v = '.', 0.75
		}
		r.PlotSnow(sx, sy, depth, ch, geom.Vec{X: 0.85 * v, Y: 0.9 * v, Z: v})
	}
	cols, rows := r.Size()
	for _, f := range s.nearSnow {
		x, y := int(f.p.X*float64(cols)), int(f.p.Y*float64(rows))
		if x >= 0 && x < cols && y >= 0 && y < rows && !r.At(x, y).Obj {
			r.Set(x, y, render.Cell{Ch: '*', R: 215, G: 222, B: 240})
		}
	}
}
