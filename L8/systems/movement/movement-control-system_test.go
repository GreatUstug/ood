package movement

import (
	"math"
	"math/rand"
	"testing"

	"L8/components"
	"L8/domain"
	"L8/ecs"
)

func newTestSim(t *testing.T) *domain.Simulation {
	t.Helper()
	cfg := domain.DefaultConfig()
	return domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))
}

func addComp(t *testing.T, s *domain.Simulation, e ecs.Entity, c any) {
	t.Helper()
	var err error
	switch v := c.(type) {
	case components.Position:
		err = ecs.Add(s.World, e, v)
	case components.Velocity:
		err = ecs.Add(s.World, e, v)
	case components.Movement:
		err = ecs.Add(s.World, e, v)
	case components.Energy:
		err = ecs.Add(s.World, e, v)
	default:
		t.Fatalf("неизвестный компонент %T", c)
	}
	if err != nil {
		t.Fatalf("Add component %T: %v", c, err)
	}
}

// Movement обрабатывает только сущности с Energy.
func addEnergy(t *testing.T, s *domain.Simulation, e ecs.Entity) {
	t.Helper()
	addComp(t, s, e, components.Energy{Current: 100, Max: 100})
}

func checkPos(t *testing.T, s *domain.Simulation, e ecs.Entity, x, y float64) {
	t.Helper()
	pos, ok := ecs.Get[components.Position](s.World, e)
	if !ok || math.Abs(pos.X-x) > 1e-9 || math.Abs(pos.Y-y) > 1e-9 {
		t.Fatalf("ожидалась позиция (%v, %v), получили %+v", x, y, pos)
	}
}

func checkEnergy(t *testing.T, s *domain.Simulation, e ecs.Entity, want float64) {
	t.Helper()
	en, ok := ecs.Get[components.Energy](s.World, e)
	if !ok || math.Abs(en.Current-want) > 1e-9 {
		t.Fatalf("ожидалась энергия %v, получили %+v", want, en)
	}
}

func TestMovementUpdatesPosition(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{X: 100, Y: 100})
	addComp(t, s, e, components.Velocity{VX: 10, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 100})
	addEnergy(t, s, e)

	Movement(s, 2.0)

	checkPos(t, s, e, 120, 100)
}

func TestMovementSpendsEnergyPerMeter(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{})
	addComp(t, s, e, components.Velocity{VX: 10, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 100, EnergyPerMeter: 0.5})
	addComp(t, s, e, components.Energy{Current: 50, Max: 100})

	Movement(s, 2.0)

	checkEnergy(t, s, e, 40)
}

func TestMovementEnergyNotNegative(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{})
	addComp(t, s, e, components.Velocity{VX: 10, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 100, EnergyPerMeter: 10})
	addComp(t, s, e, components.Energy{Current: 1, Max: 100})

	Movement(s, 2.0)

	checkEnergy(t, s, e, 0)
}

func TestMovementClampsToWorldBounds(t *testing.T) {
	cases := []struct {
		name  string
		pos   components.Position
		vel   components.Velocity
		wantX float64
		wantY float64
	}{
		{"правая граница", components.Position{X: 999, Y: 100}, components.Velocity{VX: 100, VY: 0}, 1000, 100},
		{"левая граница", components.Position{X: 1, Y: 100}, components.Velocity{VX: -100, VY: 0}, 0, 100},
		{"верхняя граница", components.Position{X: 100, Y: 1}, components.Velocity{VX: 0, VY: -100}, 100, 0},
		{"нижняя граница", components.Position{X: 100, Y: 999}, components.Velocity{VX: 0, VY: 100}, 100, 1000},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := newTestSim(t)

			e := s.World.CreateEntity()
			addComp(t, s, e, tc.pos)
			addComp(t, s, e, tc.vel)
			addComp(t, s, e, components.Movement{Speed: 1000, EnergyPerMeter: 0})
			addEnergy(t, s, e)

			Movement(s, 1.0)

			checkPos(t, s, e, tc.wantX, tc.wantY)
		})
	}
}

func TestMovementCapsSpeed(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{})
	addComp(t, s, e, components.Velocity{VX: 1000, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 10})
	addEnergy(t, s, e)

	Movement(s, 1.0)

	checkPos(t, s, e, 10, 0)
}

func TestMovementZeroVelocityNoEnergySpent(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{X: 50, Y: 50})
	addComp(t, s, e, components.Velocity{})
	addComp(t, s, e, components.Movement{Speed: 10, EnergyPerMeter: 5})
	addEnergy(t, s, e)

	Movement(s, 1.0)

	checkEnergy(t, s, e, 100)
	checkPos(t, s, e, 50, 50)
}

func TestMovementWithoutMovementComponent(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{})
	addComp(t, s, e, components.Velocity{VX: 10, VY: 0})
	addEnergy(t, s, e)

	Movement(s, 1.0)

	checkPos(t, s, e, 0, 0)
}
