package scene

import (
	"math"

	"santas-village/internal/geom"
	"santas-village/internal/model"
)

// gift is a present on its way down a chimney.
type gift struct {
	house  int
	t0     float64 // when it was dropped
	x, z   float64 // straight above the chimney
	y0     float64 // drop height
	colour geom.Vec
}

func (g gift) height(t float64) float64 {
	gt := t - g.t0
	return g.y0 - 0.5*gravity*gt*gt
}

// updateSchedule runs Santa's round: arrive, drop a present when passing
// over each chimney, leave when all are done, switch the lights off and
// start a new round.
func (s *Scene) updateSchedule(t, dt float64) {
	f := &s.flight

	if t >= f.start && !f.arrived { // arrival sparkle
		f.arrived = true
		if p, ok := f.position(t + 0.05); ok {
			s.burst(p, 60, 0.6, model.Rainbow, 0)
		}
	}

	if f.circling(t) {
		before, now := f.angleAt(t-dt), f.angleAt(t)
		for i := range s.houses {
			h := &s.houses[i]
			passedOver := geom.Wrap(h.angle-before) < now-before
			if !h.delivered && !h.giftFalling && passedOver {
				h.giftFalling = true
				p, _ := f.position(t)
				s.gifts = append(s.gifts, gift{
					house: i, t0: t, x: h.chimney.X, z: h.chimney.Z, y0: p.Y + 0.05,
					colour: model.Festive[s.rng.Intn(len(model.Festive))],
				})
			}
		}
	}

	if f.allDoneAt >= 0 && math.IsInf(f.leaveAt, 1) && t > f.allDoneAt+leaveDelay {
		f.leaveAt = t
	}
	if math.IsInf(f.leaveAt, 1) {
		return
	}
	if t > f.leaveAt+lightsOffTime && !f.resetDone { // the night goes on: lights off
		f.resetDone = true
		f.allDoneAt = -1
		for i := range s.houses {
			s.houses[i].delivered = false
			s.houses[i].lightsOffAt = t
		}
	}
	if t > f.leaveAt+returnTime { // ...and Santa comes back for another round
		f.start, f.startAngle = t, s.rng.Float64()*geom.Tau
		f.leaveAt, f.resetDone, f.arrived = math.Inf(1), false, false
	}
}

// updateGifts moves falling presents and handles them landing in a chimney.
func (s *Scene) updateGifts(t float64) {
	falling := s.gifts[:0]
	for _, g := range s.gifts {
		h := &s.houses[g.house]
		for k := 0; k < 2; k++ { // sparkle trail behind the present
			life := 0.4 + 0.3*s.rng.Float64()
			s.particles = append(s.particles, particle{
				pos: geom.Vec{X: g.x + (s.rng.Float64()-0.5)*0.05, Y: g.height(t) + 0.05, Z: g.z},
				vel: geom.Vec{Y: 0.1}, life: life, maxLife: life,
				colour: geom.Lerp(model.Gold, model.White, s.rng.Float64()),
			})
		}
		if g.height(t) > h.chimney.Y {
			falling = append(falling, g)
			continue
		}
		// down the chimney!
		h.delivered, h.giftFalling = true, false
		h.deliveredAt, h.lightsOffAt = t, math.Inf(1)
		s.burst(h.chimney.Add(geom.Vec{Y: 0.03}), 70, 0.55, model.Rainbow, 0.35)
		if s.AllDelivered() {
			s.flight.allDoneAt = t
		}
	}
	s.gifts = falling
}
