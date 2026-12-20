package live

import (
	"math"
	"reflect"

	"L8/ecs"
	"L8/model"
)

// Reproduction обрабатывает размножение и мутации.
func Reproduction(s *model.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(model.Position{}),
		reflect.TypeOf(model.Energy{}),
		reflect.TypeOf(model.Reproduction{}),
	)
	for _, parent := range entities {
		if s.World.IsDead(parent) {
			continue
		}
		pos, ok := ecs.Get[model.Position](s.World, parent)
		if !ok {
			continue
		}
		en, ok := ecs.Get[model.Energy](s.World, parent)
		if !ok {
			continue
		}
		rep, ok := ecs.Get[model.Reproduction](s.World, parent)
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
		if rep.Mode == model.ReproduceByBirth && en.Current < totalNeeded {
			continue
		}

		positions, ok := findOffspringPositions(s, parent, pos, rep)
		if !ok {
			continue
		}

		var childEnergy float64
		if rep.Mode == model.ReproduceByDivision {
			childEnergy = en.Current / float64(rep.OffspringCount)
		} else {
			childEnergy = rep.EnergyPerOffspring
		}

		for i := 0; i < rep.OffspringCount; i++ {
			child, err := cloneEntityWithEnergy(s, parent, positions[i], childEnergy)
			if err != nil {
				continue
			}
			applyMutation(s, child)
		}

		if rep.Mode == model.ReproduceByDivision {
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
// При неудаче возвращает false — размножение откладывается без траты энергии.
func findOffspringPositions(s *model.Simulation, parent ecs.Entity, pos model.Position, rep model.Reproduction) ([]model.Position, bool) {
	positions := make([]model.Position, 0, rep.OffspringCount)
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

			positions = append(positions, model.Position{X: x, Y: y})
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
func positionIsFree(s *model.Simulation, parent ecs.Entity, x, y, minDist float64, placed []model.Position) bool {
	for _, p := range placed {
		if math.Hypot(p.X-x, p.Y-y) < minDist {
			return false
		}
	}
	candidates := s.Index.QueryRadius(s.World, x, y, minDist, parent)
	for _, other := range candidates {
		food, ok := ecs.Get[model.FoodSource](s.World, other)
		if !ok || !food.Plant {
			continue
		}
		opos, ok := ecs.Get[model.Position](s.World, other)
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
func cloneEntityWithEnergy(s *model.Simulation, parent ecs.Entity, pos model.Position, energy float64) (ecs.Entity, error) {
	child := s.World.CreateEntity()

	parentEnergy, _ := ecs.Get[model.Energy](s.World, parent)

	if v, ok := ecs.Get[model.Metabolism](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[model.Photosynthesis](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[model.FoodSource](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[model.Diet](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[model.Flee](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[model.Movement](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if _, ok := ecs.Get[model.Velocity](s.World, parent); ok {
		_ = ecs.Add(s.World, child, model.Velocity{})
	}
	if v, ok := ecs.Get[model.Renderable](s.World, parent); ok {
		_ = ecs.Add(s.World, child, v)
	}
	if v, ok := ecs.Get[model.Reproduction](s.World, parent); ok {
		v.LastTime = s.Time
		_ = ecs.Add(s.World, child, v)
	}

	_ = ecs.Add(s.World, child, pos)
	_ = ecs.Add(s.World, child, model.Energy{Current: energy, Max: parentEnergy.Max})

	return child, nil
}

// applyMutation с заданной вероятностью добавляет потомку новую способность.
// Родитель не мутирует.
func applyMutation(s *model.Simulation, child ecs.Entity) {
	if s.Rand.Float64() >= s.Cfg.MutationChance {
		return
	}

	food, hasFood := ecs.Get[model.FoodSource](s.World, child)
	if hasFood && food.Plant {
		if !ecs.Has[model.Movement](s.World, child) {
			_ = ecs.Add(s.World, child, model.Movement{
				Speed:          s.Cfg.MutationMoveSpeed,
				EnergyPerMeter: s.Cfg.MutationEnergyPerMeter,
			})
			_ = ecs.Add(s.World, child, model.Velocity{})
			if r, ok := ecs.Get[model.Renderable](s.World, child); ok {
				r.HasMovementMark = true
				_ = ecs.Update(s.World, child, r)
			}
		}
	}
}
