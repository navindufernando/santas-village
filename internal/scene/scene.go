package scene

import (
	"math"
	"math/rand"

	"santas-village/internal/geom"
	"santas-village/internal/model"
)

// Scene is the whole animated village.
type Scene struct {
	rng *rand.Rand

	// models (built once)
	world     []model.Point
	santa     []model.Point
	giftModel []model.Point
	star      [][2]float64

	// what is happening now
	houses    []house
	gifts     []gift
	particles []particle
	snow      []flake
	nearSnow  []flake      // big flakes right in front of the camera (screen space)
	skyStars  [][3]float64 // x, y (0..1 of the screen) and twinkle phase

	flight flight
}

// New builds the village. snowAmount scales how much snow falls (1 = normal).
func New(rng *rand.Rand, snowAmount float64) *Scene {
	s := &Scene{rng: rng}

	w := model.BuildWorld(rng)
	s.world = w.Points
	for _, c := range w.Chimneys {
		s.houses = append(s.houses, house{
			chimney: c, angle: geom.Wrap(math.Atan2(c.Z, c.X)),
			deliveredAt: -1, lightsOffAt: math.Inf(1),
		})
	}
	s.santa = model.Santa(rng)
	s.giftModel = model.Gift(rng)
	s.star = model.Star(rng)

	// Santa flies right over the chimneys, which all sit on one circle.
	s.flight = flight{
		radius: math.Hypot(w.Chimneys[0].X, w.Chimneys[0].Z),
		start:  santaStart, startAngle: santaStartAng,
		leaveAt: math.Inf(1), allDoneAt: -1,
	}

	for i := 0; i < int(3200*snowAmount); i++ {
		s.snow = append(s.snow, flake{
			p:     geom.Vec{X: rng.Float64()*7 - 3.5, Y: rng.Float64() * 3, Z: rng.Float64()*6.5 - 3},
			speed: 0.16 + rng.Float64()*0.22, phase: rng.Float64() * geom.Tau,
		})
	}
	for i := 0; i < int(45*snowAmount); i++ {
		s.nearSnow = append(s.nearSnow, flake{
			p:     geom.Vec{X: rng.Float64(), Y: rng.Float64()},
			speed: 0.12 + rng.Float64()*0.12, phase: rng.Float64() * geom.Tau,
		})
	}
	for i := 0; i < 170; i++ {
		s.skyStars = append(s.skyStars, [3]float64{rng.Float64(), rng.Float64() * 0.55, rng.Float64() * geom.Tau})
	}
	return s
}

// Update moves everything forward to time t (seconds since start).
// dt is the time since the previous frame.
func (s *Scene) Update(t, dt float64) {
	s.updateSchedule(t, dt)
	s.updateGifts(t)
	s.updateEffects(t, dt)
	if t >= starStart && t-starStart < 0.05 { // the star bursts into light
		s.burst(geom.Vec{Y: model.StarHeight}, 90, 0.8, []geom.Vec{model.White, model.Gold, model.Bright}, 0.1)
	}
}

// AllDelivered reports whether every house currently has its present.
func (s *Scene) AllDelivered() bool {
	for _, h := range s.houses {
		if !h.delivered {
			return false
		}
	}
	return true
}
