package model_test

import (
	"math"
	"math/rand"
	"testing"

	"santas-village/internal/model"
)

// Santa flies one circle and drops presents straight down, so every
// chimney must be exactly the same distance from the village centre.
func TestChimneysOnSantasCircle(t *testing.T) {
	w := model.BuildWorld(rand.New(rand.NewSource(1)))
	if len(w.Chimneys) != model.NumHouses {
		t.Fatalf("got %d chimneys, want %d", len(w.Chimneys), model.NumHouses)
	}
	r0 := math.Hypot(w.Chimneys[0].X, w.Chimneys[0].Z)
	for i, c := range w.Chimneys {
		if r := math.Hypot(c.X, c.Z); math.Abs(r-r0) > 1e-9 {
			t.Errorf("chimney %d is at radius %.6f, want %.6f", i, r, r0)
		}
		if c.Y <= 0 {
			t.Errorf("chimney %d top is at height %v, want above ground", i, c.Y)
		}
	}
}

func TestEveryHouseHasLightsAndWindows(t *testing.T) {
	w := model.BuildWorld(rand.New(rand.NewSource(1)))
	lights := make([]int, model.NumHouses)
	windows := make([]int, model.NumHouses)
	for _, p := range w.Points {
		switch p.Kind {
		case model.Eave:
			lights[p.Ref]++
		case model.Window:
			windows[p.Ref]++
		}
	}
	for i := 0; i < model.NumHouses; i++ {
		if lights[i] == 0 || windows[i] == 0 {
			t.Errorf("house %d: %d lights, %d window points", i, lights[i], windows[i])
		}
	}
}

func TestSantaHasRudolph(t *testing.T) {
	noses := 0
	for _, p := range model.Santa(rand.New(rand.NewSource(1))) {
		if p.Kind == model.Nose {
			noses++
		}
	}
	if noses == 0 {
		t.Fatal("no red nose points found")
	}
}

func TestTreeRadius(t *testing.T) {
	if r := model.TreeRadiusAt(model.TreeTop + 0.1); r != 0 {
		t.Errorf("radius above the tree = %v, want 0", r)
	}
	if model.TreeRadiusAt(model.TreeBase) <= model.TreeRadiusAt((model.TreeBase+model.TreeTop)/2) {
		t.Error("tree should be wider at the bottom than in the middle")
	}
}

func TestStarPointsInsideOuterRadius(t *testing.T) {
	for _, p := range model.Star(rand.New(rand.NewSource(1))) {
		if math.Hypot(p[0], p[1]) > model.StarOuterRadius+1e-9 {
			t.Fatalf("star point %v outside the star", p)
		}
	}
}
