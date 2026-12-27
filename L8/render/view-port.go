package render

import (
	"L8/domain"
	"math"
)

const (
	minZoom = 1.0
	maxZoom = 8.0
)

type Viewport struct {
	X, Y, W, H float64
	Scale      float64

	CamX, CamY     float64
	baseScale      float64
	zoom           float64
	worldW, worldH float64
}

func NewViewport(x, y, w, h float64, cfg domain.Config) Viewport {
	scale := math.Min(w/cfg.WorldWidth, h/cfg.WorldHeight)
	v := Viewport{
		X: x, Y: y, W: w, H: h,
		Scale:     scale,
		baseScale: scale,
		zoom:      minZoom,
		worldW:    cfg.WorldWidth,
		worldH:    cfg.WorldHeight,
	}
	v.clamp()
	return v
}

func (v Viewport) worldToScreen(wx, wy float64) (float64, float64) {
	return v.X + (wx-v.CamX)*v.Scale, v.Y + (wy-v.CamY)*v.Scale
}

// ScreenToWorld — обратное преобразование для добавления мышью.
func (v Viewport) ScreenToWorld(sx, sy float64) (float64, float64) {
	return v.CamX + (sx-v.X)/v.Scale, v.CamY + (sy-v.Y)/v.Scale
}

// Pan сдвигает изображение на (dx, dy) пикселей.
func (v *Viewport) Pan(dx, dy float64) {
	v.CamX -= dx / v.Scale
	v.CamY -= dy / v.Scale
	v.clamp()
}

// ZoomAt меняет масштаб так, чтобы точка мира под (sx, sy) осталась на месте,
// насколько это позволяют границы мира.
func (v *Viewport) ZoomAt(sx, sy, factor float64) {
	wx, wy := v.ScreenToWorld(sx, sy)
	v.zoom = math.Max(minZoom, math.Min(maxZoom, v.zoom*factor))
	v.Scale = v.baseScale * v.zoom
	v.CamX = wx - (sx-v.X)/v.Scale
	v.CamY = wy - (sy-v.Y)/v.Scale
	v.clamp()
}

func (v *Viewport) clamp() {
	v.CamX = clampAxis(v.CamX, v.W/v.Scale, v.worldW)
	v.CamY = clampAxis(v.CamY, v.H/v.Scale, v.worldH)
}

// clampAxis не даёт увести вид за край мира; если мир меньше окна, центрирует его.
func clampAxis(cam, visible, world float64) float64 {
	if visible >= world {
		return (world - visible) / 2
	}
	return math.Max(0, math.Min(world-visible, cam))
}
