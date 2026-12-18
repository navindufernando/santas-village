package scene

import (
	"math"

	"santas-village/internal/geom"
	"santas-village/internal/model"
)

// particle is a sparkle or a puff of chimney smoke.
type particle struct {
	pos, vel      geom.Vec
	life, maxLife float64
	colour        geom.Vec
	smoke         bool
}

// flake is one snowflake.
type flake struct {
	p     geom.Vec
	speed float64
	phase float64
}

// wind blows the snow and smoke sideways, with an occasional gust.
func wind(t float64) float64 {
	return 0.12 + 0.3*math.Pow(math.Max(0, math.Sin(t*0.21)), 4)
}

// burst sends n sparkles flying out from a point.
func (s *Scene) burst(at geom.Vec, n int, speed float64, colours []geom.Vec, lift float64) {
	for i := 0; i < n; i++ {
		d := geom.RandDir(s.rng)
		life := 0.5 + 0.7*s.rng.Float64()
		s.particles = append(s.particles, particle{
			pos: at, vel: d.Mul(speed * (0.3 + 0.7*s.rng.Float64())).Add(geom.Vec{Y: lift}),
			life: life, maxLife: life, colour: colours[s.rng.Intn(len(colours))],
		})
	}
}

// updateEffects handles chimney smoke, glitter from Santa's rainbow, all
// particles and the snow.
func (s *Scene) updateEffects(t, dt float64) {
	w := wind(t)
	s.emitSmoke(t)
	s.emitGlitter(t)

	alive := s.particles[:0]
	for _, p := range s.particles {
		p.life -= dt
		if p.life <= 0 {
			continue
		}
		if p.smoke {
			p.vel.X = w * 0.6
		} else {
			p.vel.Y -= 0.5 * dt
		}
		p.pos = p.pos.Add(p.vel.Mul(dt))
		alive = append(alive, p)
	}
	s.particles = alive

	for i := range s.snow {
		f := &s.snow[i]
		f.p.Y -= f.speed * dt
		f.p.X += (w + 0.06*math.Sin(t*1.3+f.phase)) * dt
		f.p.Z += 0.04 * math.Cos(t*0.9+f.phase) * dt
		if f.p.Y < model.Hill(f.p.X, f.p.Z) { // landed: start again at the top
			f.p.Y = 3
			f.p.X = s.rng.Float64()*7 - 3.5
		}
		if f.p.X > 3.5 {
			f.p.X -= 7
		}
	}
	for i := range s.nearSnow {
		f := &s.nearSnow[i]
		f.p.Y += f.speed * dt
		f.p.X += (w*0.15 + 0.02*math.Sin(t*2+f.phase)) * dt
		if f.p.Y > 1 {
			f.p.Y, f.p.X = 0, s.rng.Float64()
		}
		if f.p.X > 1 {
			f.p.X--
		}
	}
}

// emitSmoke puffs smoke from every chimney; rainbow smoke for a few
// seconds after a present arrives.
func (s *Scene) emitSmoke(t float64) {
	for i := range s.houses {
		h := &s.houses[i]
		if t < h.nextSmoke {
			continue
		}
		h.nextSmoke = t + 0.12
		life := 3.0 + s.rng.Float64()
		colour := geom.Vec{X: 0.5, Y: 0.52, Z: 0.58}
		if h.delivered && t-h.deliveredAt < 3 {
			colour = model.Rainbow[s.rng.Intn(len(model.Rainbow))]
		}
		s.particles = append(s.particles, particle{
			pos: h.chimney.Add(geom.Vec{X: (s.rng.Float64() - 0.5) * 0.02, Y: 0.01}),
			vel: geom.Vec{Y: 0.14}, life: life, maxLife: life, colour: colour, smoke: true,
		})
	}
}

// emitGlitter drops sparkles from along Santa's rainbow trail.
func (s *Scene) emitGlitter(t float64) {
	if !s.flight.poseAt(t).ok {
		return
	}
	for i := 0; i < 3; i++ {
		back := s.rng.Float64() * trailSeconds
		q := s.flight.poseAt(t - back)
		if !q.ok {
			continue
		}
		p := q.place(geom.Vec{X: -0.16, Y: 0.04 + (s.rng.Float64()-0.5)*0.15}, santaSize)
		life := 0.6 + 0.5*s.rng.Float64()
		s.particles = append(s.particles, particle{
			pos: p, vel: geom.Vec{Y: -0.15}, life: life, maxLife: life,
			colour: geom.Lerp(model.White, model.Rainbow[s.rng.Intn(len(model.Rainbow))], s.rng.Float64()),
		})
	}
}
