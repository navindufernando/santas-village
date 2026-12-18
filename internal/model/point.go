package model

import "santas-village/internal/geom"

// Kind tells the renderer how to light and draw a point.
type Kind uint8

const (
	Solid     Kind = iota // ordinary lit surface
	Wall                  // wooden house wall (drawn with plank characters)
	Ground                // snowy hills: kept dim
	Window                // glows; brighter once the house got its present
	Eave                  // Christmas light on a house roof, on after delivery
	TreeLight             // light on the tree, colours chase upwards
	Nose                  // Rudolph's blinking nose
	Leg                   // reindeer leg, swings while galloping
	GiftBox               // present wrapping, coloured per present

	skip Kind = 255 // returned by a colour function to leave a hole
)

// Point is one dot of a 3D model.
type Point struct {
	P, N geom.Vec // position and surface normal
	Col  geom.Vec // base colour
	Kind Kind
	Ref  int     // house index (Window, Eave)
	Aux  float64 // extra value: leg phase, colour index, twinkle phase
	U    float64 // extra value: order along a light string, hip height
	T0   float64 // time (seconds) the point appears; 0 = always there
}
