package scene

// The show's timing (seconds) and Santa's flight settings. The tree's own
// build times are in package model, because they are baked into its points.
const (
	starStart     = 5.0  // the star on the tree lights up
	santaStart    = 6.5  // Santa first arrives
	arriveTime    = 3.5  // swooping down from the sky to the village
	leaveTime     = 4.5  // flying up and away
	leaveDelay    = 3.0  // after the last present, before he leaves
	lightsOffTime = 11.0 // after leaving, the house lights go off...
	returnTime    = 15.0 // ...and Santa comes back for another round

	santaHeight   = 1.05 // flying height over the chimneys
	santaSpeed    = 0.5  // radians per second around the village
	santaSize     = 2.0  // scale of the sleigh team model
	santaStartAng = -0.6 // where on the circle he arrives the first time

	trailSeconds = 1.8 // length of the rainbow, in seconds of flight
	gravity      = 2.2 // how fast presents fall
	giftSize     = 2.2 // scale of a present model

	sparkleTime = 0.28 // a point sparkles this long when it first appears
)
