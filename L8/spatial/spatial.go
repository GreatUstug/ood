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
	CellSize   float64
	cells      map[cellKey][]ecs.Entity
	entityCell map[ecs.Entity]cellKey
}

func NewSpatialIndex(cellSize float64) *SpatialIndex {
	return &SpatialIndex{
		CellSize:   cellSize,
		cells:      make(map[cellKey][]ecs.Entity),
		entityCell: make(map[ecs.Entity]cellKey),
	}
}

func (s *SpatialIndex) cellOf(x, y float64) cellKey {
	return cellKey{
		X: int(math.Floor(x / s.CellSize)),
		Y: int(math.Floor(y / s.CellSize)),
	}
}

func (s *SpatialIndex) Add(e ecs.Entity, pos components.Position) {
	key := s.cellOf(pos.X, pos.Y)
	if old, ok := s.entityCell[e]; ok {
		if old == key {
			return
		}
		s.removeFromCell(old, e)
	}
	s.cells[key] = append(s.cells[key], e)
	s.entityCell[e] = key
}

func (s *SpatialIndex) Remove(e ecs.Entity) {
	key, ok := s.entityCell[e]
	if !ok {
		return
	}
	s.removeFromCell(key, e)
	delete(s.entityCell, e)
}

func (s *SpatialIndex) Update(e ecs.Entity, oldPos, newPos components.Position) {
	oldKey := s.cellOf(oldPos.X, oldPos.Y)
	newKey := s.cellOf(newPos.X, newPos.Y)
	if oldKey == newKey {
		return
	}
	s.removeFromCell(oldKey, e)
	s.cells[newKey] = append(s.cells[newKey], e)
	s.entityCell[e] = newKey
}

func (s *SpatialIndex) removeFromCell(key cellKey, e ecs.Entity) {
	ids, ok := s.cells[key]
	if !ok {
		return
	}
	for i, id := range ids {
		if id == e {
			ids[i] = ids[len(ids)-1]
			s.cells[key] = ids[:len(ids)-1]
			break
		}
	}
	if len(s.cells[key]) == 0 {
		delete(s.cells, key)
	}
}

func (s *SpatialIndex) Rebuild(w *ecs.World) {
	s.cells = make(map[cellKey][]ecs.Entity)
	s.entityCell = make(map[ecs.Entity]cellKey)
	entities := w.Query(reflect.TypeOf(components.Position{}))
	for _, e := range entities {
		pos, ok := ecs.Get[components.Position](w, e)
		if !ok {
			continue
		}
		s.Add(e, pos)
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
				if w.IsDead(e) {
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
