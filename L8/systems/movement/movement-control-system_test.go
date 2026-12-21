package movement

import (
	"L8/components"
	"L8/domain"
	"L8/domain/simulation"
	"L8/ecs"
	"math"
	"math/rand"
	"testing"
)

func TestMovementUpdatesPosition(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := simulation.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Position{X: 100, Y: 100}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Velocity{VX: 10, VY: 0}); err != nil {
		t.Fatalf("Add Velocity: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Movement{Speed: 100, EnergyPerMeter: 0}); err != nil {
		t.Fatalf("Add Movement: %v", err)
	}

	Movement(s, 2.0) // dx = 20

	pos, _ := ecs.Get[components.Position](s.World, e)
	if math.Abs(pos.X-120) > 1e-9 || math.Abs(pos.Y-100) > 1e-9 {
		t.Fatalf("ожидалось Position{120,100}, получили %+v", pos)
	}
}

func TestMovementSpendsEnergyPerMeter(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := simulation.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Position{X: 0, Y: 0}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Velocity{VX: 10, VY: 0}); err != nil {
		t.Fatalf("Add Velocity: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Movement{Speed: 100, EnergyPerMeter: 0.5}); err != nil {
		t.Fatalf("Add Movement: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Energy{Current: 50, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}

	Movement(s, 2.0) // dist = 20, расход = 10

	en, _ := ecs.Get[components.Energy](s.World, e)
	if math.Abs(en.Current-40) > 1e-9 {
		t.Fatalf("ожидалось 40, получили %v", en.Current)
	}
}

func TestMovementEnergyNotNegative(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := simulation.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Position{X: 0, Y: 0}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Velocity{VX: 10, VY: 0}); err != nil {
		t.Fatalf("Add Velocity: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Movement{Speed: 100, EnergyPerMeter: 10}); err != nil {
		t.Fatalf("Add Movement: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Energy{Current: 1, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}

	Movement(s, 2.0) // расход 200 > 1

	en, _ := ecs.Get[components.Energy](s.World, e)
	if en.Current < 0 {
		t.Fatalf("энергия не должна уходить в минус, получили %v", en.Current)
	}
	if en.Current != 0 {
		t.Fatalf("ожидалось 0, получили %v", en.Current)
	}
}

func TestMovementClampsToWorldBounds(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := simulation.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	cases := []struct {
		name  string
		pos   components.Position
		vel   components.Velocity
		wantX float64
		wantY float64
	}{
		{"правая граница", components.Position{X: cfg.WorldWidth - 1, Y: 100}, components.Velocity{VX: 100, VY: 0}, cfg.WorldWidth, 100},
		{"левая граница", components.Position{X: 1, Y: 100}, components.Velocity{VX: -100, VY: 0}, 0, 100},
		{"верхняя граница", components.Position{X: 100, Y: 1}, components.Velocity{VX: 0, VY: -100}, 100, 0},
		{"нижняя граница", components.Position{X: 100, Y: cfg.WorldHeight - 1}, components.Velocity{VX: 0, VY: 100}, 100, cfg.WorldHeight},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := s.World.CreateEntity()
			if err := ecs.Add(s.World, e, tc.pos); err != nil {
				t.Fatalf("Add Position: %v", err)
			}
			if err := ecs.Add(s.World, e, tc.vel); err != nil {
				t.Fatalf("Add Velocity: %v", err)
			}
			if err := ecs.Add(s.World, e, components.Movement{Speed: 1000, EnergyPerMeter: 0}); err != nil {
				t.Fatalf("Add Movement: %v", err)
			}

			Movement(s, 1.0)

			pos, _ := ecs.Get[components.Position](s.World, e)
			if pos.X != tc.wantX || pos.Y != tc.wantY {
				t.Fatalf("ожидалось Position{%v,%v}, получили %+v", tc.wantX, tc.wantY, pos)
			}
		})
	}
}

func TestMovementCapsSpeed(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := simulation.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Position{X: 0, Y: 0}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Velocity{VX: 1000, VY: 0}); err != nil {
		t.Fatalf("Add Velocity: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Movement{Speed: 10, EnergyPerMeter: 0}); err != nil {
		t.Fatalf("Add Movement: %v", err)
	}

	Movement(s, 1.0) // максимум 10 метров

	pos, _ := ecs.Get[components.Position](s.World, e)
	if math.Abs(pos.X-10) > 1e-9 {
		t.Fatalf("скорость должна ограничиваться Movement.Speed, ожидалось 10, получили %v", pos.X)
	}
}

func TestMovementZeroVelocityNoEnergySpent(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := simulation.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Position{X: 50, Y: 50}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Velocity{VX: 0, VY: 0}); err != nil {
		t.Fatalf("Add Velocity: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Movement{Speed: 10, EnergyPerMeter: 5}); err != nil {
		t.Fatalf("Add Movement: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Energy{Current: 50, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}

	Movement(s, 1.0)

	en, _ := ecs.Get[components.Energy](s.World, e)
	if en.Current != 50 {
		t.Fatalf("стоящий организм не должен тратить энергию на движение, получили %v", en.Current)
	}
	pos, _ := ecs.Get[components.Position](s.World, e)
	if pos.X != 50 || pos.Y != 50 {
		t.Fatalf("позиция не должна меняться, получили %+v", pos)
	}
}
