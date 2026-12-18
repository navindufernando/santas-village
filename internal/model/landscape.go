package model

import (
	"math"

	"santas-village/internal/geom"
)

// HillsStartZ is where the flat village ground ends and the hills begin.
const HillsStartZ = 1.1

// Hill is the height of the snowy hills behind the village at (x, z).
// In front of HillsStartZ the ground is flat (height 0).
func Hill(x, z float64) float64 {
	k := geom.Smooth((z - HillsStartZ) / 1.9)
	return k * (0.32 + 0.12*math.Sin(x*1.7) + 0.08*math.Sin(x*3.1+1))
}

// landscape adds the hills and the snowy pine forest. The flat ground in
// front is not made of points; the renderer draws it directly.
func (b *builder) landscape() {
	for i := 0; i < 6000; i++ {
		x, z := b.rng.Float64()*8-4, HillsStartZ+b.rng.Float64()*2.6
		y := Hill(x, z)
		dz := (Hill(x, z+0.01) - y) / 0.01
		b.add(Point{
			P: geom.Vec{X: x, Y: y, Z: z}, N: geom.Vec{Y: 1, Z: -dz}.Norm(), Col: Snow, Kind: Ground,
			U: b.rng.Float64(), Aux: b.rng.Float64() * geom.Tau,
		})
	}
	for i := 0; i < 11; i++ { // pines on the hills behind the village
		a := 0.12*math.Pi + (float64(i)+b.rng.Float64()*0.6)/11*0.76*math.Pi
		r := 2.1 + b.rng.Float64()*0.9
		x, z := math.Cos(a)*r, math.Sin(a)*r+0.3
		b.pine(geom.Vec{X: x, Y: Hill(x, z), Z: z}, 0.45+b.rng.Float64()*0.3, 0.15+b.rng.Float64()*0.05)
	}
	for _, x := range []float64{-2.4, -2.0, 2.1, 2.5} { // a few at the sides
		z := -0.2 + b.rng.Float64()*0.8
		b.pine(geom.Vec{X: x, Z: z}, 0.4+b.rng.Float64()*0.2, 0.13)
	}
}

// pine adds one snow-covered pine tree standing at base.
func (b *builder) pine(base geom.Vec, height, radius float64) {
	n := int(height*radius*16000) + 80
	for i := 0; i < n; i++ {
		h := 1 - math.Sqrt(b.rng.Float64())
		f := math.Mod(h*3, 1)
		r := radius * (1 - h) * (0.6 + 0.4*(1-f)) * (0.85 + 0.15*b.rng.Float64())
		a := b.rng.Float64() * geom.Tau
		col := geom.Vec{X: 0.02, Y: 0.15, Z: 0.07}.Mul(0.8 + 0.4*b.rng.Float64())
		snowChance := 0.3
		if f < 0.18 {
			snowChance = 0.8 // tier edges hold more snow
		}
		if b.rng.Float64() < snowChance {
			col = Snow
		}
		b.add(Point{
			P: base.Add(geom.Vec{X: math.Cos(a) * r, Y: h * height, Z: math.Sin(a) * r}),
			N: geom.Vec{X: math.Cos(a), Y: 0.8, Z: math.Sin(a)}.Norm(), Col: col,
		})
	}
}
