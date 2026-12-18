package scene_test

import (
	"math/rand"
	"testing"

	"santas-village/internal/render"
	"santas-village/internal/scene"
)

const fps = 30.0

// run steps the scene from `from` to `to` seconds at 30 frames per second,
// calling check after every step.
func run(s *scene.Scene, from, to float64, check func(t float64)) {
	for frame := int(from * fps); float64(frame)/fps < to; frame++ {
		t := float64(frame) / fps
		s.Update(t, 1/fps)
		if check != nil {
			check(t)
		}
	}
}

func TestSceneDeliversEveryPresent(t *testing.T) {
	s := scene.New(rand.New(rand.NewSource(1)), 0.1)
	if s.AllDelivered() {
		t.Fatal("scene should start before any presents are delivered")
	}
	deliveredOnce := false
	run(s, 0, 70, func(_ float64) {
		deliveredOnce = deliveredOnce || s.AllDelivered()
	})
	if !deliveredOnce {
		t.Fatal("every house should have received a present after the route")
	}
}

func TestDrawOnAnyScreenSize(t *testing.T) {
	s := scene.New(rand.New(rand.NewSource(1)), 0.2)
	for _, size := range [][2]int{{1, 1}, {10, 5}, {200, 70}} {
		r := render.New(size[0], size[1], false)
		run(s, 0, 25, nil)
		for _, at := range []float64{0, 4, 9, 18, 24} {
			s.Draw(r, at) // must not panic
		}
	}
}
