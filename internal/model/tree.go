package model

import (
	"math"

	"santas-village/internal/geom"
)

// TreeRadiusAt is the tree's radius at height y: a cone made of five
// flared tiers.
func TreeRadiusAt(y float64) float64 {
	h := (y - TreeBase) / (TreeTop - TreeBase)
	if h > 1 {
		return 0
	}
	h = math.Max(h, 0)
	f := math.Mod(h*5, 1) // position inside the current tier
	return TreeRadius*(1-h)*(0.58+0.42*(1-f)) + 0.01
}

// tree adds the village Christmas tree. Its points appear over time so it
// "grows" from the ground up when the show starts.
func (b *builder) tree() {
	for i := 0; i < 500; i++ { // trunk
		y := b.rng.Float64() * (TreeBase + 0.03)
		a := b.rng.Float64() * geom.Tau
		n := geom.Vec{X: math.Cos(a), Z: math.Sin(a)}
		b.add(Point{P: n.Mul(0.045).Add(geom.Vec{Y: y}), N: n, Col: Brown, T0: TreeStart + y})
	}

	dark, light := geom.Vec{X: 0.02, Y: 0.2, Z: 0.07}, geom.Vec{X: 0.08, Y: 0.42, Z: 0.14}
	for i := 0; i < 14000; i++ { // needles, with snow on each tier's edge
		h := 1 - math.Sqrt(b.rng.Float64()) // more points low down, where it's wider
		y := TreeBase + h*(TreeTop-TreeBase)
		a := b.rng.Float64() * geom.Tau
		r := TreeRadiusAt(y)
		outer := b.rng.Float64() < 0.85
		if outer {
			r *= 0.85 + 0.15*b.rng.Float64()
		} else {
			r *= 0.9 * math.Sqrt(b.rng.Float64())
		}
		n := geom.Vec{X: math.Cos(a), Y: 0.6, Z: math.Sin(a)}.Add(geom.RandDir(b.rng).Mul(0.5)).Norm()
		col := geom.Lerp(dark, light, b.rng.Float64())
		if f := math.Mod(h*5, 1); outer && f < 0.09 && b.rng.Float64() < 0.8 {
			col = Snow.Mul(0.8 + 0.2*b.rng.Float64())
		}
		b.add(Point{
			P: geom.Vec{X: math.Cos(a) * r, Y: y, Z: math.Sin(a) * r}, N: n, Col: col,
			T0: TreeStart + 2.6*h + 0.3*a/geom.Tau + 0.1*b.rng.Float64(),
		})
	}

	for s := 0; s < 2; s++ { // two light strings spiralling up
		for i := 0; i < 170; i++ {
			u := float64(i) / 169
			ag := geom.Tau*4.5*u + float64(s)*math.Pi
			y := TreeBase + 0.04 + u*(TreeTop-TreeBase-0.1)
			r := TreeRadiusAt(y) + 0.014
			b.add(Point{
				P:    geom.Vec{X: math.Cos(ag) * r, Y: y, Z: math.Sin(ag) * r},
				N:    geom.Vec{X: math.Cos(ag), Z: math.Sin(ag)},
				Kind: TreeLight, U: u, Aux: b.rng.Float64() * geom.Tau, T0: LightsStart + 1.3*u,
			})
		}
	}
}
