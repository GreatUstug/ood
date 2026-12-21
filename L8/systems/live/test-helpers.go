package live

import (
	"L8/domain"
	"L8/ecs"
	"testing"
)

func addEntity(t *testing.T, s *domain.Simulation, comps ...any) ecs.Entity {
	t.Helper()
	e := s.World.CreateEntity()
	for _, c := range comps {
		if err := ecs.Add(s.World, e, c); err != nil {
			t.Fatalf("Add component %T: %v", c, err)
		}
	}
	return e
}
