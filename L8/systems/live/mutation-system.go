package live

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
)

type mutation struct {
	name     string
	canApply func(s *domain.Simulation, e ecs.Entity) bool
	apply    func(s *domain.Simulation, e ecs.Entity)
}

var extraMutations = []mutation{
	{"speed", has[components.Movement], mutateSpeed},
	{"photosynthesis", has[components.Photosynthesis], mutatePhotosynthesis},
	{"max energy", has[components.Energy], mutateMaxEnergy},
	{"detect radius", has[components.Diet], mutateDetectRadius},
	{"new diet", lacks[components.Diet], addDiet},
	{"lose flee", has[components.Flee], loseFlee},
	{"lose movement", has[components.Movement], loseMovement},
	{"poison", canPoison, addPoison},
	{"resistance", canResist, addResistance},
}

func has[T any](s *domain.Simulation, e ecs.Entity) bool   { return ecs.Has[T](s.World, e) }
func lacks[T any](s *domain.Simulation, e ecs.Entity) bool { return !ecs.Has[T](s.World, e) }

func applyMutation(s *domain.Simulation, child ecs.Entity) {
	if s.Rand.Float64() < s.Cfg.ExtraMutationChance {
		applyRandomExtra(s, child)
	}
	if s.Rand.Float64() < s.Cfg.MutationChance {
		addMobility(s, child)
	}
}

func applyRandomExtra(s *domain.Simulation, child ecs.Entity) {
	var possible []mutation
	for _, m := range extraMutations {
		if m.canApply(s, child) {
			possible = append(possible, m)
		}
	}
	if len(possible) > 0 {
		possible[s.Rand.Intn(len(possible))].apply(s, child)
	}
}

func addMobility(s *domain.Simulation, child ecs.Entity) {
	food, ok := ecs.Get[components.FoodSource](s.World, child)
	if !ok || !food.Plant || ecs.Has[components.Movement](s.World, child) {
		return
	}
	_ = ecs.Add(s.World, child, components.Movement{
		Speed:          s.Cfg.MutationMoveSpeed,
		EnergyPerMeter: s.Cfg.MutationEnergyPerMeter,
	})
	_ = ecs.Add(s.World, child, components.Velocity{})
	setMovementMark(s, child, true)
}

func factor(s *domain.Simulation) float64 {
	if s.Rand.Float64() < 0.5 {
		return 1 - s.Cfg.MutationDelta
	}
	return 1 + s.Cfg.MutationDelta
}

func mutateSpeed(s *domain.Simulation, e ecs.Entity) {
	k := factor(s)
	if m, ok := ecs.Get[components.Movement](s.World, e); ok {
		m.Speed *= k
		_ = ecs.Update(s.World, e, m)
	}
	if f, ok := ecs.Get[components.Flee](s.World, e); ok {
		f.Speed *= k
		_ = ecs.Update(s.World, e, f)
	}
}

func mutatePhotosynthesis(s *domain.Simulation, e ecs.Entity) {
	if p, ok := ecs.Get[components.Photosynthesis](s.World, e); ok {
		p.Rate *= factor(s)
		_ = ecs.Update(s.World, e, p)
	}
}

func mutateMaxEnergy(s *domain.Simulation, e ecs.Entity) {
	if en, ok := ecs.Get[components.Energy](s.World, e); ok {
		en.Max *= factor(s)
		en.Current = min(en.Current, en.Max)
		_ = ecs.Update(s.World, e, en)
	}
}

func mutateDetectRadius(s *domain.Simulation, e ecs.Entity) {
	if d, ok := ecs.Get[components.Diet](s.World, e); ok {
		d.DetectRadius *= factor(s)
		_ = ecs.Update(s.World, e, d)
	}
}

func addDiet(s *domain.Simulation, e ecs.Entity) {
	_ = ecs.Add(s.World, e, s.Cfg.MutationDiet)
}

func loseFlee(s *domain.Simulation, e ecs.Entity) {
	ecs.Remove[components.Flee](s.World, e)
}

func loseMovement(s *domain.Simulation, e ecs.Entity) {
	ecs.Remove[components.Movement](s.World, e)
	ecs.Remove[components.Velocity](s.World, e)
	ecs.Remove[components.Flee](s.World, e)
	setMovementMark(s, e, false)
}

func canPoison(s *domain.Simulation, e ecs.Entity) bool {
	return !ecs.Has[components.Poison](s.World, e) && ecs.Has[components.FoodSource](s.World, e)
}

func addPoison(s *domain.Simulation, e ecs.Entity) {
	_ = ecs.Add(s.World, e, components.Poison{Strength: s.Cfg.MutationPoisonStrength})
}

func canResist(s *domain.Simulation, e ecs.Entity) bool {
	return !ecs.Has[components.PoisonResistance](s.World, e) && ecs.Has[components.Energy](s.World, e)
}

func addResistance(s *domain.Simulation, e ecs.Entity) {
	_ = ecs.Add(s.World, e, components.PoisonResistance{Level: s.Cfg.MutationResistLevel})
}

func setMovementMark(s *domain.Simulation, e ecs.Entity, on bool) {
	if r, ok := ecs.Get[components.Renderable](s.World, e); ok {
		r.HasMovementMark = on
		_ = ecs.Update(s.World, e, r)
	}
}
