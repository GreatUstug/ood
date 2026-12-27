package live

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"testing"
)

func addEntity(t *testing.T, s *domain.Simulation, comps ...any) ecs.Entity {
	t.Helper()
	e := s.World.CreateEntity()
	for _, c := range comps {
		var err error
		switch v := c.(type) {
		case components.Diet:
			err = ecs.Add(s.World, e, v)
		case components.Energy:
			err = ecs.Add(s.World, e, v)
		case components.Flee:
			err = ecs.Add(s.World, e, v)
		case components.FoodSource:
			err = ecs.Add(s.World, e, v)
		case components.Metabolism:
			err = ecs.Add(s.World, e, v)
		case components.Movement:
			err = ecs.Add(s.World, e, v)
		case components.Photosynthesis:
			err = ecs.Add(s.World, e, v)
		case components.Poison:
			err = ecs.Add(s.World, e, v)
		case components.PoisonResistance:
			err = ecs.Add(s.World, e, v)
		case components.Position:
			err = ecs.Add(s.World, e, v)
		case components.Renderable:
			err = ecs.Add(s.World, e, v)
		case components.Reproduction:
			err = ecs.Add(s.World, e, v)
		case components.Velocity:
			err = ecs.Add(s.World, e, v)
		default:
			t.Fatalf("неизвестный компонент %T", c)
		}
		if err != nil {
			t.Fatalf("Add component %T: %v", c, err)
		}
	}
	return e
}
