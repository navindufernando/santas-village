package model

import (
	"math/rand"

	"santas-village/internal/geom"
)

// World is everything that stays in place: hills, pines, the tree and the
// houses.
type World struct {
	Points   []Point
	Chimneys []geom.Vec // top of each house's chimney, indexed like Point.Ref
}

// BuildWorld makes the village. The same rng seed always gives the same
// village.
func BuildWorld(rng *rand.Rand) World {
	b := &builder{rng: rng}
	b.landscape()
	b.tree()
	var w World
	for i := 0; i < NumHouses; i++ {
		angle := float64(i)*geom.Tau/NumHouses + 0.45
		w.Chimneys = append(w.Chimneys, b.house(i, angle))
	}
	w.Points = b.pts
	return w
}
