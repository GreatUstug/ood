package render

import (
	"image/color"
	"reflect"

	"L8/components"
	"L8/domain"
	"L8/ecs"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type DebugOptions struct {
	Grid, Detect, Eat, Flee bool
}

// gridLines возвращает мировые координаты линий сетки от 0 до size.
func gridLines(size, cell float64) []float64 {
	if cell <= 0 {
		return nil
	}
	var lines []float64
	for i := 0; float64(i)*cell <= size; i++ {
		lines = append(lines, float64(i)*cell)
	}
	return lines
}

func DrawDebug(screen *ebiten.Image, s *domain.Simulation, vp Viewport, opt DebugOptions) {
	if opt.Grid {
		drawGrid(screen, s.Cfg, vp)
	}

	for _, e := range s.World.Query(reflect.TypeOf(components.Position{})) {
		pos, ok := ecs.Get[components.Position](s.World, e)
		if !ok {
			continue
		}
		if diet, ok := ecs.Get[components.Diet](s.World, e); ok {
			if opt.Detect {
				drawRadius(screen, vp, pos, diet.DetectRadius, color.RGBA{200, 200, 0, 255})
			}
			if opt.Eat {
				drawRadius(screen, vp, pos, diet.EatRadius, color.RGBA{255, 255, 255, 255})
			}
		}
		if flee, ok := ecs.Get[components.Flee](s.World, e); ok && opt.Flee {
			drawRadius(screen, vp, pos, flee.DetectRadius, color.RGBA{80, 160, 255, 255})
		}
	}
}

func drawGrid(screen *ebiten.Image, cfg domain.Config, vp Viewport) {
	col := color.RGBA{60, 60, 80, 255}
	for _, x := range gridLines(cfg.WorldWidth, cfg.CellSize) {
		x1, y1 := vp.worldToScreen(x, 0)
		x2, y2 := vp.worldToScreen(x, cfg.WorldHeight)
		vector.StrokeLine(screen, float32(x1), float32(y1), float32(x2), float32(y2), 1, col, false)
	}
	for _, y := range gridLines(cfg.WorldHeight, cfg.CellSize) {
		x1, y1 := vp.worldToScreen(0, y)
		x2, y2 := vp.worldToScreen(cfg.WorldWidth, y)
		vector.StrokeLine(screen, float32(x1), float32(y1), float32(x2), float32(y2), 1, col, false)
	}
}

func drawRadius(screen *ebiten.Image, vp Viewport, pos components.Position, r float64, col color.RGBA) {
	x, y := vp.worldToScreen(pos.X, pos.Y)
	vector.StrokeCircle(screen, float32(x), float32(y), float32(r*vp.Scale), 1, col, true)
}
