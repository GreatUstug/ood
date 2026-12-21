package systems

import (
	"L8/domain"
	"L8/domain/simulation"
	"math/rand"
	"testing"
)

func setupSim(n int) *simulation.Simulation {
	cfg := domain.DefaultConfig()
	cfg.MutationChance = 0
	sim := simulation.NewSimulation(cfg, rand.New(rand.NewSource(42)))

	for i := 0; i < n; i++ {
		x := rand.Float64() * cfg.WorldWidth
		y := rand.Float64() * cfg.WorldHeight
		switch i % 3 {
		case 0:
			_, _ = domain.NewPlant(sim.World, cfg, x, y)
		case 1:
			_, _ = domain.NewHerbivore(sim.World, cfg, x, y)
		default:
			_, _ = domain.NewPredator(sim.World, cfg, x, y)
		}
	}
	return sim
}

func benchmarkStep(b *testing.B, n int) {
	sim := setupSim(n)
	dt := sim.Cfg.DT
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Step(sim, dt)
	}
}

func BenchmarkStep100(b *testing.B)   { benchmarkStep(b, 100) }
func BenchmarkStep1000(b *testing.B)  { benchmarkStep(b, 1000) }
func BenchmarkStep10000(b *testing.B) { benchmarkStep(b, 10000) }
