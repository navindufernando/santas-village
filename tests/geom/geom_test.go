package geom_test

import (
	"math"
	"math/rand"
	"testing"

	"santas-village/internal/geom"
)

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func TestNorm(t *testing.T) {
	v := geom.Vec{X: 3, Y: 4, Z: 0}.Norm()
	if !near(math.Sqrt(v.Dot(v)), 1) {
		t.Fatalf("Norm length = %v, want 1", math.Sqrt(v.Dot(v)))
	}
	if z := (geom.Vec{}).Norm(); z != (geom.Vec{}) {
		t.Fatalf("Norm of zero vector = %v, want zero", z)
	}
}

func TestRotYQuarterTurn(t *testing.T) {
	p := geom.RotY(geom.Vec{X: 1, Y: 2, Z: 0}, math.Cos(math.Pi/2), math.Sin(math.Pi/2))
	if !near(p.X, 0) || !near(p.Y, 2) || !near(p.Z, 1) {
		t.Fatalf("RotY = %v, want {0 2 1}", p)
	}
}

func TestCross(t *testing.T) {
	if c := (geom.Vec{X: 1, Y: 0, Z: 0}).Cross(geom.Vec{X: 0, Y: 1, Z: 0}); c != (geom.Vec{X: 0, Y: 0, Z: 1}) {
		t.Fatalf("x × y = %v, want z", c)
	}
}

func TestWrap(t *testing.T) {
	for _, a := range []float64{-7, -0.1, 0, 3, 13} {
		w := geom.Wrap(a)
		if w < 0 || w >= geom.Tau {
			t.Fatalf("Wrap(%v) = %v, out of range", a, w)
		}
		if !near(math.Sin(w), math.Sin(a)) {
			t.Fatalf("Wrap(%v) changed the angle", a)
		}
	}
}

func TestPopScaleEndsAtOne(t *testing.T) {
	if !near(geom.PopScale(0), 0) || !near(geom.PopScale(1), 1) {
		t.Fatalf("PopScale(0)=%v PopScale(1)=%v, want 0 and 1", geom.PopScale(0), geom.PopScale(1))
	}
}

func TestRandDirIsUnit(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 100; i++ {
		d := geom.RandDir(rng)
		if !near(d.Dot(d), 1) {
			t.Fatalf("RandDir length² = %v", d.Dot(d))
		}
	}
}
