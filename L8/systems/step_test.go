package systems

import (
	"math/rand"
	"testing"

	"L8/domain"
)

func TestTimeAdvancesByDT(t *testing.T) {
	cfg := domain.DefaultConfig()
	sim := domain.NewSimulation(cfg, rand.New(rand.NewSource(42)))

	if sim.Time != 0 {
		t.Fatalf("начальное время должно быть 0, получили %v", sim.Time)
	}

	const steps = 10
	for i := 0; i < steps; i++ {
		Step(sim, cfg.DT)
	}

	want := float64(steps) * cfg.DT
	if diff := sim.Time - want; diff < -1e-9 || diff > 1e-9 {
		t.Fatalf("ожидалось время %v, получили %v", want, sim.Time)
	}
}

func TestStepWithEntitiesDoesNotPanic(t *testing.T) {
	cfg := domain.DefaultConfig()
	sim := domain.NewSimulation(cfg, rand.New(rand.NewSource(42)))

	if _, err := domain.NewPlant(sim.World, cfg, 100, 100); err != nil {
		t.Fatalf("NewPlant: %v", err)
	}
	if _, err := domain.NewHerbivore(sim.World, cfg, 200, 200); err != nil {
		t.Fatalf("NewHerbivore: %v", err)
	}
	if _, err := domain.NewPredator(sim.World, cfg, 300, 300); err != nil {
		t.Fatalf("NewPredator: %v", err)
	}

	for i := 0; i < 5; i++ {
		Step(sim, cfg.DT)
	}
}

func TestDeterministicWithSameSeed(t *testing.T) {
	cfg := domain.DefaultConfig()

	run := func() float64 {
		sim := domain.NewSimulation(cfg, rand.New(rand.NewSource(123)))
		if _, err := domain.NewPlant(sim.World, cfg, 100, 100); err != nil {
			t.Fatalf("NewPlant: %v", err)
		}
		if _, err := domain.NewHerbivore(sim.World, cfg, 200, 200); err != nil {
			t.Fatalf("NewHerbivore: %v", err)
		}
		for i := 0; i < 20; i++ {
			Step(sim, cfg.DT)
		}
		return sim.Time
	}

	a := run()
	b := run()
	if a != b {
		t.Fatalf("одинаковый seed должен давать одинаковое состояние, получили %v и %v", a, b)
	}
}
