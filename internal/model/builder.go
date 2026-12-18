package model

import (
	"math"
	"math/rand"

	"santas-village/internal/geom"
)

// builder collects points while a model is being made.
type builder struct {
	pts []Point
	rng *rand.Rand
}

func (b *builder) add(p Point) { b.pts = append(b.pts, p) }

// colorFn picks a colour and kind for a spot (a, b) on a flat rectangle.
type colorFn func(a, b float64) (geom.Vec, Kind)

func solid(c geom.Vec) colorFn {
	return func(a, b float64) (geom.Vec, Kind) { return c, Solid }
}

// ellipsoid samples an ellipsoid surface evenly (Fibonacci spiral).
// density is points per square world unit.
func (b *builder) ellipsoid(c, r geom.Vec, density float64, col geom.Vec, kind Kind) {
	area := 4 * math.Pi * (r.X*r.Y + r.X*r.Z + r.Y*r.Z) / 3
	n := int(area*density) + 10
	for j := 0; j < n; j++ {
		z := 1 - 2*(float64(j)+0.5)/float64(n)
		rr := math.Sqrt(1 - z*z)
		phi := float64(j) * 2.39996 // golden angle
		d := geom.Vec{X: math.Cos(phi) * rr, Y: z, Z: math.Sin(phi) * rr}
		b.add(Point{
			P:   c.Add(geom.Vec{X: d.X * r.X, Y: d.Y * r.Y, Z: d.Z * r.Z}),
			N:   geom.Vec{X: d.X / r.X, Y: d.Y / r.Y, Z: d.Z / r.Z}.Norm(),
			Col: col, Kind: kind,
		})
	}
}

// line places n+1 points evenly from a to c.
func (b *builder) line(a, c geom.Vec, n int, col geom.Vec, kind Kind) {
	for i := 0; i <= n; i++ {
		b.add(Point{P: geom.Lerp(a, c, float64(i)/float64(n)), N: up, Col: col, Kind: kind})
	}
}

// rect samples a flat rectangle centred on c, spanning ±hu along u and ±hv
// along v, facing n. fn decides the colour of each spot.
func (b *builder) rect(c, u, v geom.Vec, hu, hv float64, n geom.Vec, density float64, fn colorFn) {
	cnt := int(4*hu*hv*density) + 6
	for i := 0; i < cnt; i++ {
		a := (b.rng.Float64()*2 - 1) * hu
		bb := (b.rng.Float64()*2 - 1) * hv
		col, kind := fn(a, bb)
		if kind == skip {
			continue
		}
		b.add(Point{P: c.Add(u.Mul(a)).Add(v.Mul(bb)), N: n, Col: col, Kind: kind})
	}
}

// Axis directions, used when building boxes.
var (
	axisX = geom.Vec{X: 1}
	up    = geom.Vec{Y: 1}
	axisZ = geom.Vec{Z: 1}
)
