package model

// Sizes and positions in world units. The ground is y = 0 and the
// village square is centred on the origin.
const (
	HouseRadius = 1.0 // chimneys sit on this circle (Santa flies over it)
	NumHouses   = 5

	TreeBase   = 0.12 // lowest branches
	TreeTop    = 1.32 // tip of the tree
	TreeRadius = 0.44 // widest branches
	StarHeight = TreeTop + 0.06

	// When the tree builds itself (seconds after start).
	TreeStart   = 0.8
	LightsStart = 3.6
)
