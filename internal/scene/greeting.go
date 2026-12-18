package scene

import (
	"math"

	"santas-village/internal/model"
	"santas-village/internal/render"
)

// greeting is typed out at the bottom of the screen once every house has
// its present.
var greeting = []string{
	"Merry Christmas from Santa's Village!",
	"~  Happy New Year 2027  ~",
}

const (
	letterDelay = 0.06 // seconds between letters
	lineDelay   = 2.4  // seconds before the second line starts
)

func (s *Scene) drawGreeting(r *render.Renderer, t float64) {
	done := s.flight.allDoneAt
	cols, rows := r.Size()
	if done < 0 || t < done+1 || rows < 20 {
		return
	}
	elapsed := t - (done + 1)
	for line, msg := range greeting {
		x0, y := (cols-len(msg))/2, rows-3+line
		for i := 0; i < len(msg); i++ {
			if float64(i)*letterDelay+float64(line)*lineDelay > elapsed {
				break
			}
			col := model.Festive[(i+int(t*4))%len(model.Festive)] // colours ripple along
			if line == 1 {
				col = model.Gold.Mul(0.8 + 0.2*math.Sin(t*3+float64(i)*0.5))
			}
			r.Set(x0+i, y, render.NewCell(msg[i], col, 0, true))
		}
	}
}
