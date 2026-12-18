package render

import (
	"math"

	"santas-village/internal/geom"
)

const (
	// Aspect is how much taller than wide a terminal character cell is.
	Aspect = 2.0
	// CameraDistance is how far the camera is from the point it looks at.
	CameraDistance = 5.6

	pitch     = 0.2  // camera looks down a little (radians)
	screenMid = 0.52 // the look-at point appears this far down the screen
)

// LightDir is where the light comes from, in camera space: upper left,
// slightly in front.
var LightDir = geom.Vec{X: -0.5, Y: 0.65, Z: -0.55}.Norm()

// lookAt is the world point at the centre of the view.
var lookAt = geom.Vec{Y: 0.6}

type camera struct {
	scale          float64 // characters per world unit at the look-at distance
	yawCos, yawSin float64
	pitchCos       float64
	pitchSin       float64
}

// SetCamera turns the camera around the village by yaw radians.
func (r *Renderer) SetCamera(yaw float64) {
	r.cam.yawCos, r.cam.yawSin = math.Cos(-yaw), math.Sin(-yaw)
	r.cam.pitchCos, r.cam.pitchSin = math.Cos(pitch), math.Sin(pitch)
}

// ToCamera turns a world direction (such as a surface normal) into camera space.
func (r *Renderer) ToCamera(d geom.Vec) geom.Vec {
	c := &r.cam
	d = geom.RotY(d, c.yawCos, c.yawSin)
	return geom.Vec{X: d.X, Y: d.Y*c.pitchCos + d.Z*c.pitchSin, Z: -d.Y*c.pitchSin + d.Z*c.pitchCos}
}

// Project returns where a world point lands on screen (in characters) and
// its depth. depth is negative if the point is behind the camera.
func (r *Renderer) Project(p geom.Vec) (sx, sy, depth float64) {
	q := r.ToCamera(p.Sub(lookAt))
	depth = q.Z + CameraDistance
	if depth < 0.4 {
		return -1, -1, -1
	}
	k := r.Scale(depth)
	return float64(r.cols)/2 + q.X*k*Aspect, float64(r.rows)*screenMid - q.Y*k, depth
}

// Scale is how many characters one world unit covers at the given depth.
func (r *Renderer) Scale(depth float64) float64 {
	return r.cam.scale * CameraDistance / depth
}
