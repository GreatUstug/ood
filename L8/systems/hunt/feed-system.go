package hunt

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"reflect"
)

func Feeding(s *domain.Simulation, dt float64) {
	eaters := s.World.Query(
		reflect.TypeOf(components.Position{}),
		reflect.TypeOf(components.Diet{}),
		reflect.TypeOf(components.Energy{}),
	)
	for _, eater := range eaters {
		if s.World.IsDead(eater) {
			continue
		}
		pos, ok := ecs.Get[components.Position](s.World, eater)
		if !ok {
			continue
		}
		diet, ok := ecs.Get[components.Diet](s.World, eater)
		if !ok {
			continue
		}
		eaterEnergy, ok := ecs.Get[components.Energy](s.World, eater)
		if !ok || eaterEnergy.Current <= 0 {
			continue
		}

		budget := diet.EatRate * dt
		if budget <= 0 {
			continue
		}

		candidates := s.Index.QueryRadius(s.World, pos.X, pos.Y, diet.EatRadius, eater)
		for _, prey := range candidates {
			if budget <= 0 {
				break
			}
			if s.World.IsDead(prey) {
				continue
			}
			if !canEat(s, eater, prey) {
				continue
			}
			if avoidsPoison(s, eater, prey) {
				continue
			}
			preyEnergy, ok := ecs.Get[components.Energy](s.World, prey)
			if !ok {
				continue
			}

			poison, isPoisonous := ecs.Get[components.Poison](s.World, prey)
			if isPoisonous {
				resist := 0.0
				if r, ok := ecs.Get[components.PoisonResistance](s.World, eater); ok {
					resist = r.Level
				}
				loss := poison.Strength * (1 - resist) * dt
				if loss > eaterEnergy.Current {
					loss = eaterEnergy.Current
				}
				eaterEnergy.Current -= loss
				if eaterEnergy.Current < 0 {
					eaterEnergy.Current = 0
				}
				_ = ecs.Update(s.World, eater, eaterEnergy)
				rememberPoison(s, eater, prey)
				budget -= loss
				continue
			}

			amount := budget
			if amount > preyEnergy.Current {
				amount = preyEnergy.Current
			}
			free := eaterEnergy.Max - eaterEnergy.Current
			if amount > free {
				amount = free
			}
			if amount <= 0 {
				continue
			}

			preyEnergy.Current -= amount
			if preyEnergy.Current < 0 {
				preyEnergy.Current = 0
			}
			eaterEnergy.Current += amount
			if eaterEnergy.Current > eaterEnergy.Max {
				eaterEnergy.Current = eaterEnergy.Max
			}
			budget -= amount

			if err := ecs.Update(s.World, prey, preyEnergy); err != nil {
				continue
			}
			if err := ecs.Update(s.World, eater, eaterEnergy); err != nil {
				continue
			}
		}
	}
}

func canEat(s *domain.Simulation, predator, prey ecs.Entity) bool {
	diet, ok := ecs.Get[components.Diet](s.World, predator)
	if !ok {
		return false
	}
	food, ok := ecs.Get[components.FoodSource](s.World, prey)
	if !ok {
		return false
	}
	if diet.Plant && food.Plant {
		return true
	}
	if diet.Animal && food.Animal {
		preyDiet, hasDiet := ecs.Get[components.Diet](s.World, prey)
		if hasDiet && preyDiet.Animal {
			return false
		}
		return true
	}
	return false
}

func avoidsPoison(s *domain.Simulation, eater, prey ecs.Entity) bool {
	mem, ok := ecs.Get[components.PoisonMemory](s.World, eater)
	if !ok {
		return false
	}
	return mem.Source == uint64(prey) && mem.Until > s.Time
}

func rememberPoison(s *domain.Simulation, eater, prey ecs.Entity) {
	mem := components.PoisonMemory{
		Source: uint64(prey),
		Until:  s.Time + 5.0,
	}
	if ecs.Has[components.PoisonMemory](s.World, eater) {
		_ = ecs.Update(s.World, eater, mem)
	} else {
		_ = ecs.Add(s.World, eater, mem)
	}
}
