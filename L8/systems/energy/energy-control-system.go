package energy

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"reflect"
)

func Photosynthesis(s *domain.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(components.Energy{}),
		reflect.TypeOf(components.Photosynthesis{}),
	)
	for _, e := range entities {
		en, ok := ecs.Get[components.Energy](s.World, e)
		if !ok {
			continue
		}
		ps, ok := ecs.Get[components.Photosynthesis](s.World, e)
		if !ok {
			continue
		}
		en.Current += ps.Rate * dt
		if en.Current > en.Max {
			en.Current = en.Max
		}
		if err := ecs.Update(s.World, e, en); err != nil {
			continue
		}
	}
}

func Metabolism(s *domain.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(components.Energy{}),
		reflect.TypeOf(components.Metabolism{}),
	)
	for _, e := range entities {
		en, ok := ecs.Get[components.Energy](s.World, e)
		if !ok {
			continue
		}
		met, ok := ecs.Get[components.Metabolism](s.World, e)
		if !ok {
			continue
		}
		en.Current -= met.EnergyPerSecond * dt
		if en.Current < 0 {
			en.Current = 0
		}
		if err := ecs.Update(s.World, e, en); err != nil {
			continue
		}
	}
}

func Death(s *domain.Simulation) {
	entities := s.World.Query(reflect.TypeOf(components.Energy{}))
	for _, e := range entities {
		en, ok := ecs.Get[components.Energy](s.World, e)
		if !ok {
			continue
		}
		if en.Current == 0 {
			s.Index.Remove(e)
			s.World.DestroyEntity(e)
		}
	}
}
