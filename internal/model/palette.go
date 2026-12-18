package model

import "santas-village/internal/geom"

// Colours used across the scene (RGB, 0..1).
var (
	Red    = geom.Vec{X: 0.85, Y: 0.08, Z: 0.08}
	Gold   = geom.Vec{X: 1.0, Y: 0.7, Z: 0.18}
	White  = geom.Vec{X: 1.0, Y: 0.97, Z: 0.9}
	Snow   = geom.Vec{X: 0.88, Y: 0.92, Z: 1.0}
	Brown  = geom.Vec{X: 0.42, Y: 0.25, Z: 0.12}
	Skin   = geom.Vec{X: 0.95, Y: 0.74, Z: 0.6}
	Brick  = geom.Vec{X: 0.55, Y: 0.2, Z: 0.13}
	Warm   = geom.Vec{X: 1.0, Y: 0.62, Z: 0.25} // window light before delivery
	Bright = geom.Vec{X: 1.0, Y: 0.86, Z: 0.5}  // window light after delivery

	// Rainbow is the six bands of Santa's trail, top to bottom.
	Rainbow = []geom.Vec{
		{X: 1, Y: 0.12, Z: 0.12}, {X: 1, Y: 0.52, Z: 0.05}, {X: 1, Y: 0.92, Z: 0.12},
		{X: 0.15, Y: 0.9, Z: 0.25}, {X: 0.15, Y: 0.5, Z: 1}, {X: 0.62, Y: 0.22, Z: 1},
	}
	// Festive is used for Christmas lights, presents and the greeting.
	Festive = []geom.Vec{
		{X: 1, Y: 0.15, Z: 0.15}, {X: 1, Y: 0.8, Z: 0.2}, {X: 0.2, Y: 1, Z: 0.35}, {X: 0.25, Y: 0.55, Z: 1},
	}
	// WallColors gives each house its own colour.
	WallColors = []geom.Vec{
		{X: 0.55, Y: 0.32, Z: 0.18}, {X: 0.78, Y: 0.72, Z: 0.6}, {X: 0.3, Y: 0.42, Z: 0.62},
		{X: 0.62, Y: 0.22, Z: 0.18}, {X: 0.42, Y: 0.55, Z: 0.32},
	}
)
