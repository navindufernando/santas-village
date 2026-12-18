package render

import (
	"math"

	"santas-village/internal/geom"
)

// DrawSnowfield draws the flat snowy ground. Instead of using points, it
// works out, for every screen cell below the horizon, where the view ray
// hits the ground (y = 0) and gives that spot a soft, sparkly snow texture.
// Ground farther away than maxZ is left for the hills.
func (r *Renderer) DrawSnowfield(t, maxZ float64) {
	c := &r.cam
	for y := 0; y < r.rows; y++ {
		dy := (float64(r.rows)*screenMid - float64(y)) / (c.scale * CameraDistance)
		den := dy*c.pitchCos - c.pitchSin
		if den >= -1e-6 {
			continue // above the horizon
		}
		dist := (-lookAt.Y - CameraDistance*c.pitchSin) / den // along the view ray
		for x := 0; x < r.cols; x++ {
			dx := (float64(x) - float64(r.cols)/2) / (c.scale * CameraDistance * Aspect)
			qy, qz := dist*dy, dist-CameraDistance
			wx, wz := dist*dx, qy*c.pitchSin+qz*c.pitchCos
			wx, wz = wx*c.yawCos+wz*c.yawSin, -wx*c.yawSin+wz*c.yawCos // undo camera yaw
			if wz > maxZ || math.Abs(wx) > 4 {
				continue
			}
			fade := geom.Clamp(1.2-0.22*(dist-CameraDistance), 0.3, 1.3)
			h := hash2(int(math.Floor(wx*40)), int(math.Floor(wz*40)))
			ch, v := byte(0), 0.0
			switch {
			case h < 0.018 && math.Sin(t*2+h*900) > 0.6:
				ch, v = '*', 0.9 // a glint
			case h < 0.16:
				ch, v = '.', 0.34
			case h < 0.2:
				ch, v = ':', 0.28
			case h < 0.23:
				ch, v = '-', 0.22
			}
			col := geom.Vec{X: 0.85 * v * fade, Y: 0.9 * v * fade, Z: v * fade * 1.05}
			r.cells[y*r.cols+x] = NewCell(ch, col, dist, false)
		}
	}
}

// hash2 gives a stable pseudo-random number in [0, 1] for a grid square.
func hash2(a, b int) float64 {
	h := uint32(a)*374761393 + uint32(b)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	return float64(h^(h>>16)) / 4294967295.0
}
