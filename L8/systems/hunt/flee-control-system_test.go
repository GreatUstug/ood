package hunt

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"math"
	"math/rand"
	"testing"
)

func addEntity(t *testing.T, s *domain.Simulation, comps ...any) ecs.Entity {
	t.Helper()
	e := s.World.CreateEntity()
	for _, c := range comps {
		// ecs.Add обобщённый, поэтому тип нужно восстановить из any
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
		case components.Fleeing:
			err = ecs.Add(s.World, e, v)
		case components.PoisonMemory:
			err = ecs.Add(s.World, e, v)
		case components.Wander:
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

func TestFleeFromSingleThreat(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Flee{DetectRadius: 100, Speed: 50},
		components.FoodSource{Animal: true},
	)
	addEntity(t, s,
		components.Position{X: 150, Y: 100},
		components.Diet{Animal: true},
		components.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	if math.Abs(vel.VX-(-50)) > 1e-9 || math.Abs(vel.VY) > 1e-9 {
		t.Fatalf("ожидалось Velocity{-50,0}, получили %+v", vel)
	}
}

func TestFleeFromMultipleThreats(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	// Угрозы слева и сверху - вправо и вниз.
	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Flee{DetectRadius: 200, Speed: 50},
		components.FoodSource{Animal: true},
	)
	addEntity(t, s,
		components.Position{X: 50, Y: 100},
		components.Diet{Animal: true},
		components.FoodSource{Animal: true},
	)
	addEntity(t, s,
		components.Position{X: 100, Y: 50},
		components.Diet{Animal: true},
		components.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	if vel.VX <= 0 || vel.VY <= 0 {
		t.Fatalf("ожидалось движение вправо-вниз, получили %+v", vel)
	}
	if math.Abs(math.Hypot(vel.VX, vel.VY)-50) > 1e-9 {
		t.Fatalf("скорость должна быть равна Flee.Speed, получили %v", math.Hypot(vel.VX, vel.VY))
	}
}

func TestFleeNoThreatsLeavesVelocity(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{VX: 7, VY: 3},
		components.Flee{DetectRadius: 50, Speed: 50},
		components.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	if vel.VX != 7 || vel.VY != 3 {
		t.Fatalf("без угроз Velocity не должно меняться, получили %+v", vel)
	}
}

func TestFleeIgnoresNonThreats(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Flee{DetectRadius: 100, Speed: 50},
		components.FoodSource{Animal: true},
	)
	addEntity(t, s,
		components.Position{X: 120, Y: 100},
		components.FoodSource{Plant: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	if vel.VX != 0 || vel.VY != 0 {
		t.Fatalf("растение не должно считаться угрозой, получили %+v", vel)
	}
}

func TestFleeSamePositionPicksNonZeroDirection(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Flee{DetectRadius: 100, Speed: 50},
		components.FoodSource{Animal: true},
	)
	addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Diet{Animal: true},
		components.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	speed := math.Hypot(vel.VX, vel.VY)
	if math.Abs(speed-50) > 1e-9 {
		t.Fatalf("при совпадении координат должно выбираться ненулевое направление, получили %+v", vel)
	}
}

func TestFleePredatorNotThreatToPredator(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	pred := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Flee{DetectRadius: 100, Speed: 50},
		components.FoodSource{Animal: true},
		components.Diet{Animal: true},
	)
	addEntity(t, s,
		components.Position{X: 120, Y: 100},
		components.FoodSource{Animal: true},
		components.Diet{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, pred)
	if vel.VX != 0 || vel.VY != 0 {
		t.Fatalf("хищник не должен убегать от хищника, получили %+v", vel)
	}
}
