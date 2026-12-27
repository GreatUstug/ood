package render

import (
	"fmt"
	"image/color"
	"reflect"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"L8/components"
	"L8/domain"
	"L8/ecs"
)

var (
	positionType       = reflect.TypeOf(components.Position{})
	photosynthesisType = reflect.TypeOf(components.Photosynthesis{})
	dietType           = reflect.TypeOf(components.Diet{})
	movementType       = reflect.TypeOf(components.Movement{})
)

type PopulationSample struct {
	Time       float64
	Total      int
	Photo      int
	PlantDiet  int
	AnimalDiet int
	Movable    int
}

type PopulationHistory struct {
	Samples []PopulationSample
	MaxLen  int
}

func NewPopulationHistory(maxLen int) *PopulationHistory {
	return &PopulationHistory{MaxLen: maxLen}
}

func (h *PopulationHistory) Add(sample PopulationSample) {
	h.Samples = append(h.Samples, sample)
	if len(h.Samples) > h.MaxLen {
		h.Samples = h.Samples[len(h.Samples)-h.MaxLen:]
	}
}

func SamplePopulation(s *domain.Simulation) PopulationSample {
	total := len(s.World.Query(positionType))
	photo := len(s.World.Query(positionType, photosynthesisType))
	plantDiet := 0
	animalDiet := 0
	for _, e := range s.World.Query(positionType, dietType) {
		d, ok := ecs.Get[components.Diet](s.World, e)
		if !ok {
			continue
		}
		if d.Plant {
			plantDiet++
		}
		if d.Animal {
			animalDiet++
		}
	}
	movable := len(s.World.Query(positionType, movementType))
	return PopulationSample{
		Time:       s.Time,
		Total:      total,
		Photo:      photo,
		PlantDiet:  plantDiet,
		AnimalDiet: animalDiet,
		Movable:    movable,
	}
}

func DrawPopulationGraph(screen *ebiten.Image, h *PopulationHistory, x, y, w, hgt float64) {
	vector.FillRect(screen, float32(x), float32(y), float32(w), float32(hgt), color.RGBA{0, 0, 0, 180}, false)

	if len(h.Samples) < 2 {
		return
	}

	maxVal := 1
	for _, s := range h.Samples {
		if s.Total > maxVal {
			maxVal = s.Total
		}
	}

	drawSeries := func(get func(PopulationSample) int, col color.RGBA) {
		var path vector.Path
		first := true
		for i, s := range h.Samples {
			t := float64(i) / float64(len(h.Samples)-1)
			px := x + t*w
			py := y + hgt - float64(get(s))/float64(maxVal)*hgt
			if first {
				path.MoveTo(float32(px), float32(py))
				first = false
			} else {
				path.LineTo(float32(px), float32(py))
			}
		}
		op := &vector.DrawPathOptions{}
		op.ColorScale.ScaleWithColor(col)
		vector.StrokePath(screen, &path, &vector.StrokeOptions{Width: 1.5}, op)
	}

	drawSeries(func(s PopulationSample) int { return s.Total }, color.RGBA{220, 220, 220, 255})
	drawSeries(func(s PopulationSample) int { return s.Photo }, color.RGBA{80, 220, 80, 255})
	drawSeries(func(s PopulationSample) int { return s.PlantDiet }, color.RGBA{230, 210, 0, 255})
	drawSeries(func(s PopulationSample) int { return s.AnimalDiet }, color.RGBA{220, 60, 60, 255})
	drawSeries(func(s PopulationSample) int { return s.Movable }, color.RGBA{100, 160, 255, 255})

	legend := fmt.Sprintf("Total white | Photo green | PlantDiet yellow | AnimalDiet red | Movable blue (max %d)", maxVal)
	ebitenutil.DebugPrintAt(screen, legend, int(x)+4, int(y)+2)
}

func DrawSelectedInfo(screen *ebiten.Image, s *domain.Simulation, selected ecs.Entity) {
	if selected == 0 || s.World.IsDead(selected) {
		return
	}

	var lines []string
	add := func(format string, args ...any) {
		lines = append(lines, fmt.Sprintf(format, args...))
	}

	add("Entity %d", selected)
	if pos, ok := ecs.Get[components.Position](s.World, selected); ok {
		add("Position: (%.1f, %.1f)", pos.X, pos.Y)
	}
	if en, ok := ecs.Get[components.Energy](s.World, selected); ok {
		add("Energy: %.1f / %.1f", en.Current, en.Max)
	}
	if m, ok := ecs.Get[components.Metabolism](s.World, selected); ok {
		add("Metabolism: %.2f/s", m.EnergyPerSecond)
	}
	if p, ok := ecs.Get[components.Photosynthesis](s.World, selected); ok {
		add("Photosynthesis: %.2f/s", p.Rate)
	}
	if mv, ok := ecs.Get[components.Movement](s.World, selected); ok {
		add("Movement: speed %.1f, per m %.2f", mv.Speed, mv.EnergyPerMeter)
	}
	if v, ok := ecs.Get[components.Velocity](s.World, selected); ok {
		add("Velocity: (%.1f, %.1f)", v.VX, v.VY)
	}
	if d, ok := ecs.Get[components.Diet](s.World, selected); ok {
		add("Diet: plant=%v animal=%v detect=%.0f eat=%.0f rate=%.1f",
			d.Plant, d.Animal, d.DetectRadius, d.EatRadius, d.EatRate)
	}
	if f, ok := ecs.Get[components.Flee](s.World, selected); ok {
		add("Flee: detect %.0f, speed %.1f", f.DetectRadius, f.Speed)
	}
	if fs, ok := ecs.Get[components.FoodSource](s.World, selected); ok {
		add("FoodSource: plant=%v animal=%v", fs.Plant, fs.Animal)
	}
	if rep, ok := ecs.Get[components.Reproduction](s.World, selected); ok {
		add("Reproduction: threshold %.2f, interval %.1f, count %d, mode %v",
			rep.Threshold, rep.Interval, rep.OffspringCount, rep.Mode)
	}
	if r, ok := ecs.Get[components.Renderable](s.World, selected); ok {
		add("Renderable: shape %v, size %.0f, moveMark %v", r.Shape, r.Size, r.HasMovementMark)
	}

	const pad = 6
	lineH := 14
	w := 380
	h := lineH*len(lines) + pad*2
	x := 8
	y := float64(screen.Bounds().Dy() - h - 70)
	vector.FillRect(screen, float32(x), float32(y), float32(w), float32(h), color.RGBA{0, 0, 0, 200}, false)

	for i, line := range lines {
		ebitenutil.DebugPrintAt(screen, line, x+pad, int(y)+pad+i*lineH)
	}
}
