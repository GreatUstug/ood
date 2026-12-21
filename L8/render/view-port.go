package render

import (
	"L8/domain"
	"math"
)

type Viewport struct {
	X, Y, W, H float64
	Scale      float64
}

func NewViewport(x, y, w, h float64, cfg domain.Config) Viewport {
	scale := math.Min(w/cfg.WorldWidth, h/cfg.WorldHeight)
	return Viewport{X: x, Y: y, W: w, H: h, Scale: scale}
}

func (v Viewport) worldToScreen(wx, wy float64) (float64, float64) {
	return v.X + wx*v.Scale, v.Y + wy*v.Scale
}

// ScreenToWorld — обратное преобразование для добавления мышью.
func (v Viewport) ScreenToWorld(sx, sy float64) (float64, float64) {
	return (sx - v.X) / v.Scale, (sy - v.Y) / v.Scale
}
