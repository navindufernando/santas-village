package geom

import (
	"math"
	"math/rand"
)

// Clamp limits x to the range [lo, hi].
func Clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }

// Smooth is smoothstep: an S-curve from 0 to 1 as x goes from 0 to 1.
func Smooth(x float64) float64 {
	x = Clamp(x, 0, 1)
	return x * x * (3 - 2*x)
}

// Wrap brings an angle into the range [0, Tau).
func Wrap(a float64) float64 { return math.Mod(math.Mod(a, Tau)+Tau, Tau) }

// PopScale goes 0 → slightly over 1 → 1 during the first 0.4 seconds of
// age, so things "pop" into place (an ease-out-back curve).
func PopScale(age float64) float64 {
	x := Clamp(age/0.4, 0, 1) - 1
	return 1 + 2.70158*x*x*x + 1.70158*x*x
}

// RandDir returns a random direction (a unit vector).
func RandDir(rng *rand.Rand) Vec {
	for {
		p := Vec{rng.Float64()*2 - 1, rng.Float64()*2 - 1, rng.Float64()*2 - 1}
		if d := p.Dot(p); d > 0.01 && d <= 1 {
			return p.Norm()
		}
	}
}
