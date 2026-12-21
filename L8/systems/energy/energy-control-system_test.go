package energy

import (
	"L8/components"
	"L8/domain/simulation"
	"math"
	"math/rand"
	"reflect"
	"testing"

	"L8/domain"
	"L8/ecs"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func newTestSim() *simulation.Simulation {
	cfg := domain.DefaultConfig()
	return simulation.NewSimulation(cfg, rand.New(rand.NewSource(1)))
}

func TestPhotosynthesisIncreasesEnergy(t *testing.T) {
	s := newTestSim()

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Energy{Current: 10, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Photosynthesis{Rate: 5}); err != nil {
		t.Fatalf("Add Photosynthesis: %v", err)
	}

	Photosynthesis(s, 2.0) // 10 + 5*2 = 20

	en, _ := ecs.Get[components.Energy](s.World, e)
	if !almostEqual(en.Current, 20) {
		t.Fatalf("ожидалось 20, получили %v", en.Current)
	}
}

func TestPhotosynthesisClampsToMax(t *testing.T) {
	s := newTestSim()

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Energy{Current: 95, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Photosynthesis{Rate: 10}); err != nil {
		t.Fatalf("Add Photosynthesis: %v", err)
	}

	Photosynthesis(s, 2.0)

	en, _ := ecs.Get[components.Energy](s.World, e)
	if !almostEqual(en.Current, 100) {
		t.Fatalf("энергия должна ограничиваться максимумом, получили %v", en.Current)
	}
}

func TestMetabolismDecreasesEnergy(t *testing.T) {
	s := newTestSim()

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Energy{Current: 50, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Metabolism{EnergyPerSecond: 5}); err != nil {
		t.Fatalf("Add Metabolism: %v", err)
	}

	Metabolism(s, 2.0) // 50 - 10 = 40

	en, _ := ecs.Get[components.Energy](s.World, e)
	if !almostEqual(en.Current, 40) {
		t.Fatalf("ожидалось 40, получили %v", en.Current)
	}
}

func TestMetabolismClampsToZero(t *testing.T) {
	s := newTestSim()

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Energy{Current: 3, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}
	if err := ecs.Add(s.World, e, components.Metabolism{EnergyPerSecond: 10}); err != nil {
		t.Fatalf("Add Metabolism: %v", err)
	}

	Metabolism(s, 2.0)

	en, _ := ecs.Get[components.Energy](s.World, e)
	if !almostEqual(en.Current, 0) {
		t.Fatalf("энергия не должна уходить в минус, получили %v", en.Current)
	}
}

func TestPhotosynthesisOnlyTouchesPhotosynthetic(t *testing.T) {
	s := newTestSim()

	withPS := s.World.CreateEntity()
	if err := ecs.Add(s.World, withPS, components.Energy{Current: 10, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}
	if err := ecs.Add(s.World, withPS, components.Photosynthesis{Rate: 5}); err != nil {
		t.Fatalf("Add Photosynthesis: %v", err)
	}

	withoutPS := s.World.CreateEntity()
	if err := ecs.Add(s.World, withoutPS, components.Energy{Current: 10, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}

	Photosynthesis(s, 2.0)

	en1, _ := ecs.Get[components.Energy](s.World, withPS)
	en2, _ := ecs.Get[components.Energy](s.World, withoutPS)
	if !almostEqual(en1.Current, 20) {
		t.Fatalf("фотосинтезирующая сущность должна получить энергию, получили %v", en1.Current)
	}
	if !almostEqual(en2.Current, 10) {
		t.Fatalf("сущность без фотосинтеза не должна меняться, получили %v", en2.Current)
	}
}

func TestDeathRemovesZeroEnergy(t *testing.T) {
	s := newTestSim()

	dead := s.World.CreateEntity()
	if err := ecs.Add(s.World, dead, components.Energy{Current: 0, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}
	alive := s.World.CreateEntity()
	if err := ecs.Add(s.World, alive, components.Energy{Current: 10, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}

	Death(s)
	s.World.Flush()

	if ecs.Has[components.Energy](s.World, dead) {
		t.Fatal("сущность с нулевой энергией должна быть удалена")
	}
	if !ecs.Has[components.Energy](s.World, alive) {
		t.Fatal("живая сущность не должна быть удалена")
	}
}

func TestDeathQueryExcludesDeadBeforeFlush(t *testing.T) {
	s := newTestSim()

	e := s.World.CreateEntity()
	if err := ecs.Add(s.World, e, components.Energy{Current: 0, Max: 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}

	Death(s)
	got := s.World.Query(reflect.TypeOf(components.Energy{}))
	if len(got) != 0 {
		t.Fatalf("погибшая сущность не должна участвовать в выборке, получили %v", got)
	}
}
