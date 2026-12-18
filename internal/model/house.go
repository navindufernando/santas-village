package model

import (
	"math"

	"santas-village/internal/geom"
)

// House size (before houseScale). The house is built facing +z, with its
// floor centred on the origin, then turned and moved into place.
const (
	houseWidth  = 0.34
	houseDepth  = 0.26
	wallHeight  = 0.2
	roofRise    = 0.13
	roofOverlap = 0.03
	houseScale  = 0.85
	houseDens   = 15000.0 // points per square unit

	chimneyX    = 0.08
	chimneyZ    = -0.05
	chimneyHalf = 0.024
)

// house adds one cottage and returns the world position of the top of its
// chimney. The chimney is placed exactly on the circle Santa flies around
// (at the given angle), and the front of the house is turned towards the
// camera.
func (b *builder) house(idx int, angle float64) geom.Vec {
	start := len(b.pts)
	b.houseWalls(idx)
	for _, side := range []float64{-1, 1} { // -1 = back, +1 = front
		b.gable(idx, side)
		b.roofSlope(idx, side)
	}
	top := b.chimney()

	// place it: front turned towards the camera (and a little towards the
	// square), with the chimney exactly on Santa's flight circle
	yaw := math.Pi - 0.5*math.Cos(angle)
	c, s := math.Cos(yaw), math.Sin(yaw)
	chimneyXZ := geom.Vec{X: math.Cos(angle) * HouseRadius, Z: math.Sin(angle) * HouseRadius}
	center := chimneyXZ.Sub(geom.RotY(geom.Vec{X: chimneyX, Z: chimneyZ}.Mul(houseScale), c, s))
	for i := start; i < len(b.pts); i++ {
		b.pts[i].P = geom.RotY(b.pts[i].P.Mul(houseScale), c, s).Add(center)
		b.pts[i].N = geom.RotY(b.pts[i].N, c, s)
		b.pts[i].Ref = idx // windows and lights need to know their house
	}
	return geom.RotY(top.Mul(houseScale), c, s).Add(center)
}

// houseWalls adds the four plank walls with glowing windows and a door.
func (b *builder) houseWalls(idx int) {
	const hw, hd, h = houseWidth / 2, houseDepth / 2, wallHeight
	// wallFn draws planks, plus windows at the given (x, y) centres and
	// optionally a door in the middle.
	wallFn := func(windows [][2]float64, door bool) colorFn {
		return func(a, bb float64) (geom.Vec, Kind) {
			y := bb + h/2
			if door && math.Abs(a) < 0.032 && y < 0.125 {
				if math.Abs(a-0.02) < 0.005 && math.Abs(y-0.065) < 0.005 {
					return Gold, Solid // door knob
				}
				return geom.Vec{X: 0.32, Y: 0.15, Z: 0.06}, Solid
			}
			for _, w := range windows {
				if math.Abs(a-w[0]) < 0.03 && math.Abs(y-w[1]) < 0.033 {
					if math.Abs(a-w[0]) < 0.004 || math.Abs(y-w[1]) < 0.004 {
						return geom.Vec{X: 0.25, Y: 0.14, Z: 0.07}, Solid // window frame
					}
					return Warm, Window
				}
			}
			return plankColor(idx, y), Wall
		}
	}
	oneWindow := [][2]float64{{0, 0.11}}
	b.rect(geom.Vec{Y: h / 2, Z: hd}, axisX, up, hw, h/2, axisZ, houseDens, wallFn([][2]float64{{-0.1, 0.105}, {0.1, 0.105}}, true))
	b.rect(geom.Vec{Y: h / 2, Z: -hd}, axisX, up, hw, h/2, axisZ.Mul(-1), houseDens, wallFn(oneWindow, false))
	b.rect(geom.Vec{X: hw, Y: h / 2}, axisZ, up, hd, h/2, axisX, houseDens, wallFn(oneWindow, false))
	b.rect(geom.Vec{X: -hw, Y: h / 2}, axisZ, up, hd, h/2, axisX.Mul(-1), houseDens, wallFn(oneWindow, false))
}

// plankColor is the wall colour of house idx at height y, with a darker
// line between planks.
func plankColor(idx int, y float64) geom.Vec {
	wall := WallColors[idx%len(WallColors)]
	if math.Mod(y, 0.03) < 0.004 {
		return wall.Mul(0.7)
	}
	return wall
}

// gable adds the triangle of wall under the roof at one end of the house.
func (b *builder) gable(idx int, side float64) {
	const hw, hd = houseWidth / 2, houseDepth / 2
	area := hd * roofRise * houseDens * 1.2 // a little extra: gables face the camera
	for i := 0; i < int(area); i++ {
		z := (b.rng.Float64()*2 - 1) * hd
		y := wallHeight + b.rng.Float64()*roofRise*(1-math.Abs(z)/hd)
		b.add(Point{P: geom.Vec{X: side * hw, Y: y, Z: z}, N: geom.Vec{X: side}, Col: plankColor(idx, y), Kind: Wall})
	}
}

// roofSlope adds one snowy roof slope (side +1 = front, -1 = back) and the
// Christmas lights along its edges. The lights stay off until the house
// gets its present.
func (b *builder) roofSlope(idx int, s float64) {
	const hw, hd, h, oh = houseWidth / 2, houseDepth / 2, wallHeight, roofOverlap
	drop := oh * roofRise / hd // the roof overhangs a bit below the wall top
	slope := math.Hypot(hd+oh, roofRise+drop)

	cnt := int((houseWidth + 2*oh) * slope * houseDens)
	nrm := geom.Vec{Y: hd, Z: s * roofRise}.Norm()
	for i := 0; i < cnt; i++ {
		x := (b.rng.Float64()*2 - 1) * (hw + oh)
		v := b.rng.Float64() // 0 at the eave, 1 at the ridge
		col := Snow.Mul(0.88 + 0.12*b.rng.Float64())
		if v < 0.07 {
			col = geom.Vec{X: 0.5, Y: 0.12, Z: 0.1} // roof tiles peeking out under the snow
		}
		b.add(Point{P: geom.Vec{X: x, Y: h - drop + (roofRise+drop)*v, Z: s * (hd + oh) * (1 - v)}, N: nrm, Col: col})
	}

	// lights along the eave; U orders them so they switch on one by one
	for i := 0; i < 26; i++ {
		k := float64(i) / 25
		b.add(Point{
			P:    geom.Vec{X: -(hw + oh) + k*(houseWidth+2*oh), Y: h - drop - 0.008, Z: s * (hd + oh + 0.004)},
			N:    geom.Vec{Z: s},
			Kind: Eave, Ref: idx, Aux: float64(i % 4), U: k*0.5 + 0.25*(1-s),
		})
	}
	// ...and up both sloping edges
	for _, ex := range []float64{-1, 1} {
		for i := 0; i < 9; i++ {
			v := float64(i) / 9
			b.add(Point{
				P:    geom.Vec{X: ex * (hw + oh + 0.004), Y: h - drop + (roofRise+drop)*v + 0.006, Z: s * (hd + oh) * (1 - v)},
				N:    geom.Vec{X: ex, Y: 0.5}.Norm(),
				Kind: Eave, Ref: idx, Aux: float64((i + 2) % 4), U: 0.5 + 0.5*v,
			})
		}
	}
}

// chimney adds a brick chimney and returns the centre of its top.
func (b *builder) chimney() geom.Vec {
	const cs = chimneyHalf
	y0 := wallHeight + roofRise*(1-math.Abs(chimneyZ)/(houseDepth/2)) - 0.02
	y1 := wallHeight + roofRise + 0.07
	brick := func(a, bb float64) (geom.Vec, Kind) {
		y := bb + (y0+y1)/2
		if math.Mod(y, 0.022) < 0.004 || math.Mod(a+math.Floor(y/0.022)*0.012, 0.024) < 0.003 {
			return geom.Vec{X: 0.7, Y: 0.62, Z: 0.55}, Solid // mortar
		}
		return Brick, Solid
	}
	mid := geom.Vec{X: chimneyX, Y: (y0 + y1) / 2, Z: chimneyZ}
	half := (y1 - y0) / 2
	b.rect(mid.Add(geom.Vec{Z: cs}), axisX, up, cs, half, axisZ, houseDens*1.5, brick)
	b.rect(mid.Add(geom.Vec{Z: -cs}), axisX, up, cs, half, axisZ.Mul(-1), houseDens*1.5, brick)
	b.rect(mid.Add(geom.Vec{X: cs}), axisZ, up, cs, half, axisX, houseDens*1.5, brick)
	b.rect(mid.Add(geom.Vec{X: -cs}), axisZ, up, cs, half, axisX.Mul(-1), houseDens*1.5, brick)

	top := geom.Vec{X: chimneyX, Y: y1, Z: chimneyZ}
	b.rect(top, axisX, axisZ, cs, cs, up, houseDens*1.5, func(a, bb float64) (geom.Vec, Kind) {
		if math.Abs(a) < cs-0.008 && math.Abs(bb) < cs-0.008 {
			return geom.Vec{X: 0.05, Y: 0.03, Z: 0.03}, Solid // the dark hole Santa aims for
		}
		return Snow, Solid
	})
	return top
}
