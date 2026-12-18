package model

import (
	"math"
	"math/rand"

	"santas-village/internal/geom"
)

// Gift builds a small present: a box with a gold ribbon and a bow. The
// wrapping points have kind GiftBox so each present can get its own colour.
func Gift(rng *rand.Rand) []Point {
	b := &builder{rng: rng}
	const s, D = 0.03, 60000.0
	face := func(a, bb float64) (geom.Vec, Kind) {
		if math.Abs(a) < 0.006 || math.Abs(bb) < 0.006 {
			return Gold, Solid // ribbon
		}
		return geom.Vec{}, GiftBox
	}
	b.rect(geom.Vec{Y: s}, axisX, axisZ, s, s, up, D, face)
	b.rect(geom.Vec{Z: s}, axisX, up, s, s, axisZ, D, face)
	b.rect(geom.Vec{Z: -s}, axisX, up, s, s, axisZ.Mul(-1), D, face)
	b.rect(geom.Vec{X: s}, axisZ, up, s, s, axisX, D, face)
	b.rect(geom.Vec{X: -s}, axisZ, up, s, s, axisX.Mul(-1), D, face)
	b.ellipsoid(geom.Vec{X: -0.012, Y: s + 0.01}, geom.Vec{X: 0.012, Y: 0.009, Z: 0.006}, D, Gold, Solid) // bow
	b.ellipsoid(geom.Vec{X: 0.012, Y: s + 0.01}, geom.Vec{X: 0.012, Y: 0.009, Z: 0.006}, D, Gold, Solid)
	return b.pts
}
