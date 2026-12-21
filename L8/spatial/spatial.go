package spatial

import (
	"L8/components"
	"L8/ecs"
	"math"
	"reflect"
)

type cellKey struct {
	X, Y int
}

type SpatialIndex struct {
	CellSize float64
	cells    map[cellKey][]ecs.Entity
}

func NewSpatialIndex(cellSize float64) *SpatialIndex {
	return &SpatialIndex{
		CellSize: cellSize,
		cells:    make(map[cellKey][]ecs.Entity),
	}
}

func (s *SpatialIndex) cellOf(x, y float64) cellKey {
	return cellKey{
		X: int(math.Floor(x / s.CellSize)),
		Y: int(math.Floor(y / s.CellSize)),
	}
}

func (s *SpatialIndex) Rebuild(w *ecs.World) {
	s.cells = make(map[cellKey][]ecs.Entity)
	entities := w.Query(reflect.TypeOf(components.Position{}))
	for _, e := range entities {
		pos, ok := ecs.Get[components.Position](w, e)
		if !ok {
			continue
		}
		key := s.cellOf(pos.X, pos.Y)
		s.cells[key] = append(s.cells[key], e)
	}
}

func (s *SpatialIndex) QueryRadius(w *ecs.World, x, y, r float64, exclude ecs.Entity) []ecs.Entity {
	if r < 0 {
		return nil
	}

	minX := int(math.Floor((x - r) / s.CellSize))
	maxX := int(math.Floor((x + r) / s.CellSize))
	minY := int(math.Floor((y - r) / s.CellSize))
	maxY := int(math.Floor((y + r) / s.CellSize))

	r2 := r * r
	var result []ecs.Entity

	for cx := minX; cx <= maxX; cx++ {
		for cy := minY; cy <= maxY; cy++ {
			for _, e := range s.cells[cellKey{cx, cy}] {
				if e == exclude {
					continue
				}
				pos, ok := ecs.Get[components.Position](w, e)
				if !ok {
					continue
				}
				dx := pos.X - x
				dy := pos.Y - y
				if dx*dx+dy*dy <= r2 {
					result = append(result, e)
				}
			}
		}
	}
	return result
}
