package live

import (
	"L8/components"
	"L8/domain"
	"math"
	"reflect"

	"L8/ecs"
)

func Reproduction(s *domain.Simulation) {
	entities := s.World.Query(
		reflect.TypeOf(components.Position{}),
		reflect.TypeOf(components.Energy{}),
		reflect.TypeOf(components.Reproduction{}),
	)
	for _, parent := range entities {
		if s.World.IsDead(parent) {
			continue
		}
		pos, ok := ecs.Get[components.Position](s.World, parent)
		if !ok {
			continue
		}
		en, ok := ecs.Get[components.Energy](s.World, parent)
		if !ok {
			continue
		}
		rep, ok := ecs.Get[components.Reproduction](s.World, parent)
		if !ok {
			continue
		}

		if rep.OffspringCount <= 0 {
			continue
		}
		if en.Current < rep.Threshold*en.Max {
			continue
		}
		if s.Time-rep.LastTime < rep.Interval {
			continue
		}

		totalNeeded := rep.EnergyPerOffspring * float64(rep.OffspringCount)
		if rep.Mode == components.ReproduceByBirth && en.Current < totalNeeded {
			continue
		}

		positions, ok := findOffspringPositions(s, parent, pos, rep)
		if !ok {
			rep.LastTime = s.Time - rep.Interval + 1
			_ = ecs.Update(s.World, parent, rep)
			continue

		}

		var childEnergy float64
		if rep.Mode == components.ReproduceByDivision {
			childEnergy = en.Current / float64(rep.OffspringCount)
		} else {
			childEnergy = rep.EnergyPerOffspring
		}

		for i := 0; i < rep.OffspringCount; i++ {
			child, err := cloneEntityWithEnergy(s, parent, positions[i], childEnergy)
			if err != nil {
				continue
			}
			s.Index.Add(child, positions[i])
			applyMutation(s, child)
		}

		if rep.Mode == components.ReproduceByDivision {
			s.Index.Remove(parent)
			s.World.DestroyEntity(parent)
		} else {
			en.Current -= totalNeeded
			if en.Current < 0 {
				en.Current = 0
			}
			_ = ecs.Update(s.World, parent, en)
		}

		rep.LastTime = s.Time
		_ = ecs.Update(s.World, parent, rep)
	}
}

// findOffspringPositions ищет позиции для потомков в пределах MinDistance вокруг родителя.
// При неудаче возвращает false - размножение откладывается без траты энергии.
func findOffspringPositions(s *domain.Simulation, parent ecs.Entity, pos components.Position, rep components.Reproduction) ([]components.Position, bool) {
	positions := make([]components.Position, 0, rep.OffspringCount)
	const maxAttempts = 20

	for i := 0; i < rep.OffspringCount; i++ {
		found := false
		for attempt := 0; attempt < maxAttempts; attempt++ {
			angle := s.Rand.Float64() * 2 * math.Pi
			r := s.Rand.Float64() * rep.MinDistance
			x := pos.X + math.Cos(angle)*r
			y := pos.Y + math.Sin(angle)*r

			if x < 0 || x > s.Cfg.WorldWidth || y < 0 || y > s.Cfg.WorldHeight {
				continue
			}
			if !positionIsFree(s, parent, x, y, rep.MinDistance, positions) {
				continue
			}

			positions = append(positions, components.Position{X: x, Y: y})
			found = true
			break
		}
		if !found {
			return nil, false
		}
	}
	return positions, true
}

// positionIsFree проверяет, что в точке (x,y) нет других растений
// и уже размещённых потомков ближе minDist.
func positionIsFree(s *domain.Simulation, parent ecs.Entity, x, y, minDist float64, placed []components.Position) bool {
	for _, p := range placed {
		if math.Hypot(p.X-x, p.Y-y) < minDist {
			return false
		}
	}
	candidates := s.Index.QueryRadius(s.World, x, y, minDist, parent)
	for _, other := range candidates {
		food, ok := ecs.Get[components.FoodSource](s.World, other)
		if !ok || !food.Plant {
			continue
		}
		opos, ok := ecs.Get[components.Position](s.World, other)
		if !ok {
			continue
		}
		if math.Hypot(opos.X-x, opos.Y-y) < minDist {
			return false
		}
	}
	return true
}

// cloneEntityWithEnergy создаёт потомка с компонентами родителя.
// Position, Energy, Velocity, LastTime и визуальные признаки инициализируются заново.
func cloneEntityWithEnergy(s *domain.Simulation, parent ecs.Entity, pos components.Position, energy float64) (ecs.Entity, error) {
	child := s.World.CreateEntity()

	parentEnergy, _ := ecs.Get[components.Energy](s.World, parent)

	if v, ok := ecs.Get[components.Metabolism](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[components.Photosynthesis](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[components.FoodSource](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[components.Diet](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[components.Flee](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[components.Movement](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if _, ok := ecs.Get[components.Velocity](s.World, parent); ok {
		_ = ecs.Add(s.World, child, components.Velocity{})
	}
	if v, ok := ecs.Get[components.Renderable](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[components.Reproduction](s.World, parent); ok {
		v.LastTime = s.Time
		_ = ecs.Add(s.World, child, v)
	}

	_ = ecs.Add(s.World, child, pos)
	_ = ecs.Add(s.World, child, components.Energy{Current: energy, Max: parentEnergy.Max})

	return child, nil
}

// applyMutation с заданной вероятностью добавляет потомку новую способность.
// Родитель не мутирует.
func applyMutation(s *domain.Simulation, child ecs.Entity) {
	if s.Rand.Float64() >= s.Cfg.MutationChance {
		return
	}

	food, hasFood := ecs.Get[components.FoodSource](s.World, child)
	if hasFood && food.Plant {
		if !ecs.Has[components.Movement](s.World, child) {
			_ = ecs.Add(s.World, child, components.Movement{
				Speed:          s.Cfg.MutationMoveSpeed,
				EnergyPerMeter: s.Cfg.MutationEnergyPerMeter,
			})
			_ = ecs.Add(s.World, child, components.Velocity{})
			if r, ok := ecs.Get[components.Renderable](s.World, child); ok {
				r.HasMovementMark = true
				_ = ecs.Update(s.World, child, r)
			}
		}
	}
}
