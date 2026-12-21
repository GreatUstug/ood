package render

import (
	"L8/components"
	"L8/domain"
	"L8/domain/simulation"
	"L8/ecs"
	"fmt"
	"image/color"
	"math"
	"reflect"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Viewport хранит область экрана под мир и масштаб.
type Viewport struct {
	X, Y, W, H float64
	Scale      float64 // пикселей на метр
}

func NewViewport(x, y, w, h float64, cfg domain.Config) Viewport {
	scale := math.Min(w/cfg.WorldWidth, h/cfg.WorldHeight)
	return Viewport{X: x, Y: y, W: w, H: h, Scale: scale}
}

// worldToScreen переводит мировые метры в экранные пиксели.
func (v Viewport) worldToScreen(wx, wy float64) (float64, float64) {
	return v.X + wx*v.Scale, v.Y + wy*v.Scale
}

// ScreenToWorld — обратное преобразование для добавления мышью.
func (v Viewport) ScreenToWorld(sx, sy float64) (float64, float64) {
	return (sx - v.X) / v.Scale, (sy - v.Y) / v.Scale
}

// Draw рисует все сущности с Position и Renderable.
func Draw(screen *ebiten.Image, s *simulation.Simulation, vp Viewport) {
	entities := s.World.Query(
		reflect.TypeOf(components.Position{}),
		reflect.TypeOf(components.Renderable{}),
	)
	for _, e := range entities {
		pos, ok := ecs.Get[components.Position](s.World, e)
		if !ok {
			continue
		}
		r, ok := ecs.Get[components.Renderable](s.World, e)
		if !ok {
			continue
		}

		sx, sy := vp.worldToScreen(pos.X, pos.Y)
		size := r.Size

		col := color.RGBA{r.Color.R, r.Color.G, r.Color.B, 255}

		if _, ok := ecs.Get[components.Photosynthesis](s.World, e); ok {
			col = mix(col, color.RGBA{0, 200, 0, 255}, 0.5)
		}
		if diet, ok := ecs.Get[components.Diet](s.World, e); ok && diet.Plant {
			col = mix(col, color.RGBA{230, 210, 0, 255}, 0.4)
		}
		if diet, ok := ecs.Get[components.Diet](s.World, e); ok && diet.Animal {
			col = mix(col, color.RGBA{220, 30, 30, 255}, 0.5)
		}

		switch r.Shape {
		case components.ShapeTriangle:
			drawTriangle(screen, sx, sy, size, col)
		default:
			drawSquare(screen, sx, sy, size, col)
		}

		if ecs.Has[components.Movement](s.World, e) || r.HasMovementMark {
			drawTail(screen, sx, sy, size, col)
		}

		if en, ok := ecs.Get[components.Energy](s.World, e); ok && en.Max > 0 {
			ratio := en.Current / en.Max
			if ratio < 0 {
				ratio = 0
			}
			if ratio > 1 {
				ratio = 1
			}
			barW := size
			barH := 3.0
			bx := sx - barW/2
			by := sy - size/2 - barH - 2
			vector.DrawFilledRect(screen, float32(bx), float32(by), float32(barW), float32(barH), color.RGBA{40, 40, 40, 255}, false)
			vector.DrawFilledRect(screen, float32(bx), float32(by), float32(barW*ratio), float32(barH), color.RGBA{80, 220, 80, 255}, false)
		}
	}
}

func drawTriangle(screen *ebiten.Image, cx, cy, size float64, col color.RGBA) {
	half := float32(size / 2)
	x := float32(cx)
	y := float32(cy)

	var path vector.Path
	path.MoveTo(x, y-half)      // верхняя вершина
	path.LineTo(x-half, y+half) // левая нижняя
	path.LineTo(x+half, y+half) // правая нижняя
	path.Close()

	op := &vector.DrawPathOptions{}
	op.ColorScale.ScaleWithColor(col)
	vector.FillPath(screen, &path, nil, op)
}

func drawSquare(screen *ebiten.Image, cx, cy, size float64, col color.RGBA) {
	half := size / 2
	vector.DrawFilledRect(screen, float32(cx-half), float32(cy-half), float32(size), float32(size), col, false)
}

func drawTail(screen *ebiten.Image, cx, cy, size float64, col color.RGBA) {
	vector.StrokeLine(screen,
		float32(cx+size/2), float32(cy),
		float32(cx+size/2+size/3), float32(cy),
		2, col, false)
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	return color.RGBA{
		R: uint8(float64(a.R)*(1-t) + float64(b.R)*t),
		G: uint8(float64(a.G)*(1-t) + float64(b.G)*t),
		B: uint8(float64(a.B)*(1-t) + float64(b.B)*t),
		A: 255,
	}
}

// DrawStats рисует статистику в левом верхнем углу.
func DrawStats(screen *ebiten.Image, s *simulation.Simulation) {
	total := len(s.World.Query(reflect.TypeOf(components.Energy{})))
	photo := len(s.World.Query(reflect.TypeOf(components.Photosynthesis{})))
	plantDiet := 0
	animalDiet := 0
	for _, e := range s.World.Query(reflect.TypeOf(components.Diet{})) {
		d, _ := ecs.Get[components.Diet](s.World, e)
		if d.Plant {
			plantDiet++
		}
		if d.Animal {
			animalDiet++
		}
	}
	movable := len(s.World.Query(reflect.TypeOf(components.Movement{})))

	text := fmt.Sprintf("Time: %.2f s\nTotal: %d\nPhotosynthesis: %d\nPlant diet: %d\nAnimal diet: %d\nMovable: %d",
		s.Time, total, photo, plantDiet, animalDiet, movable)
	ebitenutil.DebugPrintAt(screen, text, 8, 8)
}
