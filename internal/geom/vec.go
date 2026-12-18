package geom

import "math"

// Tau is a full turn in radians (2π).
const Tau = 2 * math.Pi

// Vec is a 3D vector. It is also used for RGB colours (X=red, Y=green, Z=blue).
type Vec struct{ X, Y, Z float64 }

// Add returns a + b.
func (a Vec) Add(b Vec) Vec { return Vec{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }

// Sub returns a - b.
func (a Vec) Sub(b Vec) Vec { return Vec{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }

// Mul returns a scaled by s.
func (a Vec) Mul(s float64) Vec { return Vec{a.X * s, a.Y * s, a.Z * s} }

// Dot returns the dot product of a and b.
func (a Vec) Dot(b Vec) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

// Cross returns the cross product a × b.
func (a Vec) Cross(b Vec) Vec {
	return Vec{a.Y*b.Z - a.Z*b.Y, a.Z*b.X - a.X*b.Z, a.X*b.Y - a.Y*b.X}
}

// Norm returns a with length 1 (or a unchanged if it has zero length).
func (a Vec) Norm() Vec {
	if l := math.Sqrt(a.Dot(a)); l > 0 {
		return a.Mul(1 / l)
	}
	return a
}

// Lerp blends from a (t=0) to b (t=1).
func Lerp(a, b Vec, t float64) Vec { return a.Add(b.Sub(a).Mul(t)) }

// RotY rotates p around the vertical axis, given the cosine and sine of the angle.
func RotY(p Vec, cos, sin float64) Vec {
	return Vec{p.X*cos - p.Z*sin, p.Y, p.X*sin + p.Z*cos}
}
