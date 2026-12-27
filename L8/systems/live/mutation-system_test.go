package live

import (
	"math"
	"math/rand"
	"testing"

	"L8/components"
	"L8/domain"
	"L8/ecs"
)

func mutationSim(seed int64) *domain.Simulation {
	return domain.NewSimulation(domain.DefaultConfig(), rand.New(rand.NewSource(seed)))
}

// scaled проверяет, что значение изменилось ровно на MutationDelta.
func scaled(t *testing.T, got, was, delta float64) {
	t.Helper()
	if math.Abs(got-was*(1-delta)) > 1e-9 && math.Abs(got-was*(1+delta)) > 1e-9 {
		t.Fatalf("ожидалось изменение %v на %v, получили %v", was, delta, got)
	}
}

func TestMutateSpeed(t *testing.T) {
	s := mutationSim(1)
	e := addEntity(t, s, components.Movement{Speed: 40}, components.Flee{Speed: 60})

	mutateSpeed(s, e)

	m, _ := ecs.Get[components.Movement](s.World, e)
	f, _ := ecs.Get[components.Flee](s.World, e)
	scaled(t, m.Speed, 40, s.Cfg.MutationDelta)
	scaled(t, f.Speed, 60, s.Cfg.MutationDelta)
}

func TestMutatePhotosynthesis(t *testing.T) {
	s := mutationSim(1)
	e := addEntity(t, s, components.Photosynthesis{Rate: 5})

	mutatePhotosynthesis(s, e)

	p, _ := ecs.Get[components.Photosynthesis](s.World, e)
	scaled(t, p.Rate, 5, s.Cfg.MutationDelta)
}

func TestMutateMaxEnergyNeverAddsEnergy(t *testing.T) {
	for seed := int64(0); seed < 20; seed++ {
		s := mutationSim(seed)
		e := addEntity(t, s, components.Energy{Current: 100, Max: 100})

		mutateMaxEnergy(s, e)

		en, _ := ecs.Get[components.Energy](s.World, e)
		scaled(t, en.Max, 100, s.Cfg.MutationDelta)
		if en.Current > en.Max || en.Current > 100 {
			t.Fatalf("энергия %v при максимуме %v", en.Current, en.Max)
		}
	}
}

func TestMutateDetectRadius(t *testing.T) {
	s := mutationSim(1)
	e := addEntity(t, s, components.Diet{Plant: true, DetectRadius: 150})

	mutateDetectRadius(s, e)

	d, _ := ecs.Get[components.Diet](s.World, e)
	scaled(t, d.DetectRadius, 150, s.Cfg.MutationDelta)
}

func TestAddDiet(t *testing.T) {
	s := mutationSim(1)
	e := addEntity(t, s, components.Photosynthesis{Rate: 5})

	addDiet(s, e)

	d, ok := ecs.Get[components.Diet](s.World, e)
	if !ok || !d.Plant || d.EatRate <= 0 || d.EatRadius <= 0 {
		t.Fatalf("ожидался рабочий растительный рацион, получили %+v", d)
	}
}

func TestLoseMovementRemovesRelatedParts(t *testing.T) {
	s := mutationSim(1)
	e := addEntity(t, s,
		components.Movement{Speed: 40}, components.Velocity{VX: 1},
		components.Flee{Speed: 60}, components.Renderable{HasMovementMark: true},
	)

	loseMovement(s, e)

	if ecs.Has[components.Movement](s.World, e) || ecs.Has[components.Velocity](s.World, e) || ecs.Has[components.Flee](s.World, e) {
		t.Fatal("Movement, Velocity и Flee должны исчезнуть")
	}
	if r, _ := ecs.Get[components.Renderable](s.World, e); r.HasMovementMark {
		t.Fatal("признак движения должен сброситься")
	}
}

func TestExtraMutationKeepsParent(t *testing.T) {
	for seed := int64(0); seed < 30; seed++ {
		s := mutationSim(seed)
		s.Cfg.ExtraMutationChance = 1
		parent := addEntity(t, s,
			components.Position{X: 100, Y: 100},
			components.Energy{Current: 80, Max: 100},
			components.Movement{Speed: 40}, components.Velocity{},
			components.Reproduction{
				Threshold: 0.7, OffspringCount: 1,
				EnergyPerOffspring: 30, Mode: components.ReproduceByBirth,
			},
		)

		Reproduction(s)

		m, ok := ecs.Get[components.Movement](s.World, parent)
		en, _ := ecs.Get[components.Energy](s.World, parent)
		if !ok || m.Speed != 40 || en.Max != 100 || ecs.Has[components.Diet](s.World, parent) {
			t.Fatalf("seed %d: родитель изменился", seed)
		}
	}
}
