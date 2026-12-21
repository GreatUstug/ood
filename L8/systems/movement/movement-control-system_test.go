package movement

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/require"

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
	require.NoError(t, ecs.Add(s.World, e, c))
}

func TestMovementUpdatesPosition(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{X: 100, Y: 100})
	addComp(t, s, e, components.Velocity{VX: 10, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 100, EnergyPerMeter: 0})

	Movement(s, 2.0)

	pos, ok := ecs.Get[components.Position](s.World, e)
	require.True(t, ok)
	require.InDelta(t, 120, pos.X, 1e-9)
	require.InDelta(t, 100, pos.Y, 1e-9)
}

func TestMovementSpendsEnergyPerMeter(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{X: 0, Y: 0})
	addComp(t, s, e, components.Velocity{VX: 10, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 100, EnergyPerMeter: 0.5})
	addComp(t, s, e, components.Energy{Current: 50, Max: 100})

	Movement(s, 2.0)

	en, ok := ecs.Get[components.Energy](s.World, e)
	require.True(t, ok)
	require.InDelta(t, 40, en.Current, 1e-9)
}

func TestMovementEnergyNotNegative(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{X: 0, Y: 0})
	addComp(t, s, e, components.Velocity{VX: 10, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 100, EnergyPerMeter: 10})
	addComp(t, s, e, components.Energy{Current: 1, Max: 100})

	Movement(s, 2.0)

	en, ok := ecs.Get[components.Energy](s.World, e)
	require.True(t, ok)
	require.GreaterOrEqual(t, en.Current, 0.0)
	require.InDelta(t, 0, en.Current, 1e-9)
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
			s := newTestSim(t) // новый мир на каждый кейс

			e := s.World.CreateEntity()
			addComp(t, s, e, tc.pos)
			addComp(t, s, e, tc.vel)
			addComp(t, s, e, components.Movement{Speed: 1000, EnergyPerMeter: 0})

			Movement(s, 1.0)

			pos, ok := ecs.Get[components.Position](s.World, e)
			require.True(t, ok)
			require.Equal(t, tc.wantX, pos.X)
			require.Equal(t, tc.wantY, pos.Y)
		})
	}
}

func TestMovementCapsSpeed(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{X: 0, Y: 0})
	addComp(t, s, e, components.Velocity{VX: 1000, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 10, EnergyPerMeter: 0})

	Movement(s, 1.0)

	pos, ok := ecs.Get[components.Position](s.World, e)
	require.True(t, ok)
	require.InDelta(t, 10, pos.X, 1e-9)
}

func TestMovementZeroVelocityNoEnergySpent(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{X: 50, Y: 50})
	addComp(t, s, e, components.Velocity{VX: 0, VY: 0})
	addComp(t, s, e, components.Movement{Speed: 10, EnergyPerMeter: 5})
	addComp(t, s, e, components.Energy{Current: 50, Max: 100})

	Movement(s, 1.0)

	en, ok := ecs.Get[components.Energy](s.World, e)
	require.True(t, ok)
	require.InDelta(t, 50, en.Current, 1e-9)

	pos, ok := ecs.Get[components.Position](s.World, e)
	require.True(t, ok)
	require.Equal(t, 50.0, pos.X)
	require.Equal(t, 50.0, pos.Y)
}

func TestMovementWithoutMovementComponent(t *testing.T) {
	s := newTestSim(t)

	e := s.World.CreateEntity()
	addComp(t, s, e, components.Position{X: 0, Y: 0})
	addComp(t, s, e, components.Velocity{VX: 10, VY: 0})

	Movement(s, 1.0)

	pos, ok := ecs.Get[components.Position](s.World, e)
	require.True(t, ok)
	require.InDelta(t, 10, pos.X, 1e-9)
}
