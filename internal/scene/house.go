package scene

import "santas-village/internal/geom"

// house is what the show remembers about each house.
type house struct {
	chimney     geom.Vec // top of the chimney
	angle       float64  // its angle around the village (where Santa drops)
	delivered   bool
	deliveredAt float64 // when it got its present (-1 = never)
	lightsOffAt float64 // when its lights started switching off (+Inf = on)
	giftFalling bool
	nextSmoke   float64
}

// lightOn reports whether one roof light is on. order (0..1) is the light's
// place along the roof, so they switch on, and later off, one after another.
func (h *house) lightOn(t, order float64) bool {
	if h.deliveredAt < 0 || t < h.deliveredAt+0.6*order {
		return false
	}
	return t < h.lightsOffAt+0.6*(1-order)
}
