package scene

import (
	"math"

	"santas-village/internal/geom"
	"santas-village/internal/model"
	"santas-village/internal/render"
)

// shade picks the character and colour for one point, given its normal in
// world space and its depth. ok is false if the point shouldn't be drawn
// (a house light that is off). giftColour is used for present wrapping.
func (s *Scene) shade(r *render.Renderer, p *model.Point, normal geom.Vec, depth, t float64, giftColour geom.Vec) (ch byte, col geom.Vec, ok bool) {
	diffuse := math.Max(0, r.ToCamera(normal).Dot(render.LightDir))
	fade := geom.Clamp(1.15-0.25*(depth-render.CameraDistance), 0.3, 1.3) // far = dimmer
	brightness, col := 0.0, p.Col

	switch p.Kind {
	case model.Solid, model.Leg:
		brightness = (0.12 + 0.95*diffuse) * fade
	case model.Wall:
		brightness = (0.25 + 0.75*diffuse) * fade
		return "-=="[min(2, int(brightness*3))], col.Mul(geom.Clamp(brightness*1.2, 0.1, 1.3)), true
	case model.GiftBox:
		col = giftColour
		brightness = (0.3 + 0.8*diffuse) * fade
	case model.Ground:
		brightness = math.Min((0.06+0.1*p.U+0.12*diffuse)*fade, 0.17)
	case model.Window:
		return s.windowLight(p, t)
	case model.Eave:
		return s.roofLight(p, t)
	case model.TreeLight:
		idx := ((int(p.U*60)-int(t*9))%6 + 6) % 6 // colours run up the spiral
		twinkle := 0.7 + 0.3*math.Sin(t*6+p.Aux)
		if twinkle > 0.85 {
			return '*', model.Rainbow[idx], true
		}
		return 'o', model.Rainbow[idx].Mul(0.6 + 0.4*twinkle), true
	case model.Nose:
		if math.Sin(t*8) > -0.3 {
			return '@', geom.Vec{X: 1, Y: 0.1, Z: 0.1}, true
		}
		return 'o', geom.Vec{X: 0.6, Y: 0.05, Z: 0.05}, true
	}
	return render.Glyph(brightness), col.Mul(geom.Clamp(brightness*1.25, 0.05, 1.5)), true
}

// windowLight: warm and dim, then a flash and bright once the present arrives.
func (s *Scene) windowLight(p *model.Point, t float64) (byte, geom.Vec, bool) {
	h := &s.houses[p.Ref]
	flicker := 0.85 + 0.15*math.Sin(t*7+p.P.X*40)
	switch {
	case !h.delivered:
		return '#', model.Warm.Mul(0.5 * flicker), true
	case t-h.deliveredAt < 0.4:
		return '#', model.White, true
	default:
		return '#', model.Bright.Mul(flicker), true
	}
}

// roofLight: a twinkling Christmas light, only on after delivery.
func (s *Scene) roofLight(p *model.Point, t float64) (byte, geom.Vec, bool) {
	if !s.houses[p.Ref].lightOn(t, p.U) {
		return 0, geom.Vec{}, false
	}
	twinkle := 0.6 + 0.4*math.Sin(t*5+p.U*30)
	c := model.Festive[(int(p.Aux)+int(t*2))%len(model.Festive)]
	if twinkle > 0.75 {
		return '*', c, true
	}
	return 'o', c.Mul(0.5 + 0.5*twinkle), true
}
