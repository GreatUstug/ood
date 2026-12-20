package energy_control_system

import (
	"L8/ecs"
	"L8/model"
	"reflect"
)

func Photosynthesis(s *model.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(model.Energy{}),
		reflect.TypeOf(model.Photosynthesis{}),
	)
	for _, e := range entities {
		en, ok := ecs.Get[model.Energy](s.World, e)
		if !ok {
			continue
		}
		ps, ok := ecs.Get[model.Photosynthesis](s.World, e)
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

func Metabolism(s *model.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(model.Energy{}),
		reflect.TypeOf(model.Metabolism{}),
	)
	for _, e := range entities {
		en, ok := ecs.Get[model.Energy](s.World, e)
		if !ok {
			continue
		}
		met, ok := ecs.Get[model.Metabolism](s.World, e)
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

func Death(s *model.Simulation) {
	entities := s.World.Query(reflect.TypeOf(model.Energy{}))
	for _, e := range entities {
		en, ok := ecs.Get[model.Energy](s.World, e)
		if !ok {
			continue
		}
		if en.Current == 0 {
			s.World.DestroyEntity(e)
		}
	}
}
