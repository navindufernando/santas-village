package model

import (
	"math"
	"math/rand"

	"santas-village/internal/geom"
)

// StarOuterRadius is the size of the tree-top star (to its points).
const StarOuterRadius = 0.1

// Star returns 2D points that fill a five-pointed star. It is flat because
// it is always drawn facing the camera.
func Star(rng *rand.Rand) [][2]float64 {
	outline := make([][2]float64, 10)
	for i := range outline {
		r := StarOuterRadius
		if i%2 == 1 {
			r = 0.042 // inner corners
		}
		a := math.Pi/2 + float64(i)*geom.Tau/10
		outline[i] = [2]float64{math.Cos(a) * r, math.Sin(a) * r}
	}
	var pts [][2]float64
	for len(pts) < 900 {
		x, y := rng.Float64()*0.22-0.11, rng.Float64()*0.22-0.11
		if insidePolygon(x, y, outline) {
			pts = append(pts, [2]float64{x, y})
		}
	}
	return pts
}

// insidePolygon reports whether (x, y) is inside the polygon (ray casting).
func insidePolygon(x, y float64, poly [][2]float64) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		xi, yi, xj, yj := poly[i][0], poly[i][1], poly[j][0], poly[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			in = !in
		}
	}
	return in
}
