package scene

import (
	"math"

	"santas-village/internal/geom"
)

// flight is Santa's round: swoop in, circle the village, fly away.
type flight struct {
	radius     float64 // circle over the chimneys
	start      float64 // time this round started
	startAngle float64
	leaveAt    float64 // when he starts leaving (+Inf = not yet)
	allDoneAt  float64 // when the last present landed (-1 = not yet)
	resetDone  bool    // house lights already switched off this round
	arrived    bool    // arrival sparkle already shown
}

// angleAt is where Santa is around the circle at time t.
func (f *flight) angleAt(t float64) float64 {
	return f.startAngle + santaSpeed*(t-f.start)
}

// circling reports whether Santa is over the chimneys (not arriving/leaving).
func (f *flight) circling(t float64) bool {
	return t-f.start > arriveTime && t < f.leaveAt
}

// position is where the sleigh is at time t, and whether he's in the sky.
func (f *flight) position(t float64) (geom.Vec, bool) {
	if t < f.start || t > f.leaveAt+leaveTime {
		return geom.Vec{}, false
	}
	angle := f.angleAt(t)
	in := geom.Smooth((t - f.start) / arriveTime) // 0 → 1 while arriving
	r := f.radius + (1-in)*2.4
	y := santaHeight + (1-in)*1.5 + 0.03*math.Sin(t*2.6) // gentle bobbing
	if t > f.leaveAt {
		out := (t - f.leaveAt) / leaveTime // 0 → 1 while leaving
		r += out * out * 3.5
		y += out * out * 2.6
	}
	return geom.Vec{X: r * math.Cos(angle), Y: y, Z: r * math.Sin(angle)}, true
}

// pose is the sleigh's position and orientation.
type pose struct {
	pos, fwd, up, side geom.Vec
	ok                 bool
}

// poseAt works out which way the sleigh faces at time t, banking into the turn.
func (f *flight) poseAt(t float64) pose {
	p, ok := f.position(t)
	if !ok {
		return pose{}
	}
	before, _ := f.position(t - 0.02)
	after, _ := f.position(t + 0.02)
	fwd := after.Sub(before).Norm()
	inward := geom.Vec{X: -p.X, Z: -p.Z}.Norm()
	up := geom.Vec{Y: 1}.Add(inward.Mul(0.3))
	up = up.Sub(fwd.Mul(up.Dot(fwd))).Norm()
	return pose{p, fwd, up, fwd.Cross(up), true}
}

// place moves a point from the sleigh's own frame into the world.
func (p pose) place(local geom.Vec, scale float64) geom.Vec {
	return p.pos.Add(p.fwd.Mul(local.X * scale)).Add(p.up.Mul(local.Y * scale)).Add(p.side.Mul(local.Z * scale))
}

// turn rotates a direction from the sleigh's frame into the world.
func (p pose) turn(d geom.Vec) geom.Vec {
	return p.fwd.Mul(d.X).Add(p.up.Mul(d.Y)).Add(p.side.Mul(d.Z))
}
