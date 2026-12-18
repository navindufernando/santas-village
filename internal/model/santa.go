package model

import (
	"math"
	"math/rand"

	"santas-village/internal/geom"
)

// santaDensity is points per square unit for the sleigh team (it is small,
// so it needs many points to look solid).
const santaDensity = 70000.0

var (
	sleighRed  = geom.Vec{X: 0.82, Y: 0.07, Z: 0.08}
	sleighTrim = geom.Vec{X: 1, Y: 0.75, Z: 0.2}
	deerBrown  = geom.Vec{X: 0.45, Y: 0.27, Z: 0.13}
	antlerTan  = geom.Vec{X: 0.75, Y: 0.6, Z: 0.4}
)

// Santa builds the sleigh, Santa, his sack and four reindeer (Rudolph
// leads on the right). It is built in its own frame: +x forward, +y up,
// +z to the side; the scene moves it along the flight path.
func Santa(rng *rand.Rand) []Point {
	b := &builder{rng: rng}
	b.sleigh()
	b.santa()
	b.reindeer()
	return b.pts
}

func (b *builder) sleigh() {
	const D = santaDensity
	side := func(a, bb float64) (geom.Vec, Kind) {
		if bb > 0.024 || math.Abs(a+0.01) < 0.004 {
			return sleighTrim, Solid // gold trim
		}
		return sleighRed, Solid
	}
	b.rect(geom.Vec{X: -0.01, Y: 0.032, Z: 0.056}, axisX, up, 0.09, 0.032, axisZ, D, side)
	b.rect(geom.Vec{X: -0.01, Y: 0.032, Z: -0.056}, axisX, up, 0.09, 0.032, axisZ.Mul(-1), D, side)
	b.rect(geom.Vec{X: -0.1, Y: 0.045}, axisZ, up, 0.056, 0.045, axisX.Mul(-1), D, solid(sleighRed))
	b.rect(geom.Vec{X: 0.08, Y: 0.02}, axisZ, up, 0.056, 0.02, geom.Vec{X: 1, Y: 0.3}.Norm(), D, solid(sleighRed))

	for _, z := range []float64{-0.05, 0.05} { // runners, curling up at the front
		for i := 0; i <= 60; i++ {
			x := -0.11 + float64(i)/60*0.27
			y := -0.025
			if x > 0.1 {
				y += (x - 0.1) * 1.3
			}
			b.add(Point{P: geom.Vec{X: x, Y: y, Z: z}, N: up, Col: sleighTrim})
		}
		for i := 0; i < 3; i++ { // struts
			x := -0.06 + float64(i)*0.06
			b.line(geom.Vec{X: x, Y: -0.025, Z: z}, geom.Vec{X: x, Z: z}, 6, sleighTrim, Solid)
		}
	}
}

func (b *builder) santa() {
	const D = santaDensity
	b.ellipsoid(geom.Vec{X: -0.03, Y: 0.085}, geom.Vec{X: 0.04, Y: 0.045, Z: 0.042}, D, sleighRed, Solid)                             // body
	b.ellipsoid(geom.Vec{X: -0.022, Y: 0.078}, geom.Vec{X: 0.041, Y: 0.007, Z: 0.043}, D, geom.Vec{X: 0.08, Y: 0.06, Z: 0.05}, Solid) // belt
	b.ellipsoid(geom.Vec{X: -0.004, Y: 0.108}, geom.Vec{X: 0.018, Y: 0.026, Z: 0.028}, D, White, Solid)                               // beard
	b.ellipsoid(geom.Vec{X: -0.025, Y: 0.138}, geom.Vec{X: 0.024, Y: 0.024, Z: 0.024}, D, Skin, Solid)                                // head
	for i := 0; i < 260; i++ {                                                                                                        // hat, bending backwards
		k := b.rng.Float64()
		a := b.rng.Float64() * geom.Tau
		r := 0.025 * (1 - k)
		c := geom.Vec{X: -0.028 - 0.03*k*k, Y: 0.155 + 0.05*k}
		b.add(Point{
			P: c.Add(geom.Vec{X: math.Cos(a) * r, Z: math.Sin(a) * r}),
			N: geom.Vec{X: math.Cos(a), Y: 0.4, Z: math.Sin(a)}.Norm(), Col: sleighRed,
		})
	}
	b.ellipsoid(geom.Vec{X: -0.027, Y: 0.155}, geom.Vec{X: 0.027, Y: 0.007, Z: 0.027}, D, White, Solid) // hat brim
	b.ellipsoid(geom.Vec{X: -0.058, Y: 0.205}, geom.Vec{X: 0.01, Y: 0.01, Z: 0.01}, D, White, Solid)    // pompom

	// sack full of presents
	b.ellipsoid(geom.Vec{X: -0.082, Y: 0.085}, geom.Vec{X: 0.034, Y: 0.042, Z: 0.038}, D, geom.Vec{X: 0.5, Y: 0.33, Z: 0.15}, Solid)
	for i, c := range []geom.Vec{{X: 0.2, Y: 0.5, Z: 1}, {X: 0.2, Y: 0.9, Z: 0.3}, {X: 1, Y: 0.3, Z: 0.6}} {
		b.ellipsoid(geom.Vec{X: -0.09 + float64(i)*0.012, Y: 0.13, Z: -0.015 + float64(i)*0.015},
			geom.Vec{X: 0.011, Y: 0.011, Z: 0.011}, D, c, Solid)
	}

	for _, z := range []float64{-0.03, 0.03} { // harness to the reindeer
		b.line(geom.Vec{X: 0.08, Y: 0.05, Z: z}, geom.Vec{X: 0.42, Y: 0.06, Z: z * 1.4}, 50, sleighTrim, Solid)
	}
}

func (b *builder) reindeer() {
	const D = santaDensity
	for pair, x := range []float64{0.25, 0.42} {
		for side, z := range []float64{-0.045, 0.045} {
			b.ellipsoid(geom.Vec{X: x, Y: 0.05, Z: z}, geom.Vec{X: 0.055, Y: 0.024, Z: 0.022}, D, deerBrown, Solid)          // body
			b.ellipsoid(geom.Vec{X: x + 0.042, Y: 0.072, Z: z}, geom.Vec{X: 0.016, Y: 0.022, Z: 0.013}, D, deerBrown, Solid) // neck
			b.ellipsoid(geom.Vec{X: x + 0.065, Y: 0.088, Z: z}, geom.Vec{X: 0.022, Y: 0.014, Z: 0.013}, D, deerBrown, Solid) // head
			b.ellipsoid(geom.Vec{X: x - 0.055, Y: 0.058, Z: z}, geom.Vec{X: 0.008, Y: 0.008, Z: 0.008}, D, White, Solid)     // tail

			for _, dz := range []float64{-0.008, 0.008} { // antlers
				base := geom.Vec{X: x + 0.058, Y: 0.1, Z: z + dz}
				tip := geom.Vec{X: x + 0.05, Y: 0.135, Z: z + dz*2.4}
				b.line(base, tip, 10, antlerTan, Solid)
				b.line(geom.Lerp(base, tip, 0.5), tip.Add(geom.Vec{X: 0.018, Y: -0.005}), 5, antlerTan, Solid)
			}

			if pair == 1 && side == 1 { // Rudolph
				b.ellipsoid(geom.Vec{X: x + 0.088, Y: 0.088, Z: z}, geom.Vec{X: 0.008, Y: 0.008, Z: 0.008}, D, geom.Vec{X: 1, Y: 0.05, Z: 0.05}, Nose)
			} else {
				b.ellipsoid(geom.Vec{X: x + 0.087, Y: 0.088, Z: z}, geom.Vec{X: 0.005, Y: 0.005, Z: 0.005}, D, geom.Vec{X: 0.1, Y: 0.05, Z: 0.05}, Solid)
			}

			// legs: front and back pairs swing in opposite directions
			for li, lx := range []float64{-0.035, 0.035} {
				for _, lz := range []float64{-0.01, 0.01} {
					phase := float64(li)*math.Pi + float64(pair)*1.3
					for i := 0; i <= 10; i++ {
						y := 0.035 - float64(i)/10*0.06
						b.add(Point{
							P: geom.Vec{X: x + lx, Y: y, Z: z + lz}, N: geom.Vec{Y: 0.3, Z: 1}.Norm(),
							Col: deerBrown.Mul(0.8), Kind: Leg, Aux: phase, U: 0.035, // U = hip height
						})
					}
				}
			}
		}
	}
}
