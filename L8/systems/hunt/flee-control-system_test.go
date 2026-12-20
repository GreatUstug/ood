package hunt

import (
	"L8/ecs"
	"L8/model"
	"math"
	"math/rand"
	"testing"
)

func addEntity(t *testing.T, s *model.Simulation, comps ...any) ecs.Entity {
	t.Helper()
	e := s.World.CreateEntity()
	for _, c := range comps {
		if err := ecs.Add(s.World, e, c); err != nil {
			t.Fatalf("Add component %T: %v", c, err)
		}
	}
	return e
}

func TestFleeFromSingleThreat(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	// Травоядное в (100,100), хищник справа в (150,100) — бежит влево.
	herb := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Velocity{},
		model.Flee{DetectRadius: 100, Speed: 50},
		model.FoodSource{Animal: true},
	)
	addEntity(t, s,
		model.Position{X: 150, Y: 100},
		model.Diet{Animal: true},
		model.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[model.Velocity](s.World, herb)
	if math.Abs(vel.VX-(-50)) > 1e-9 || math.Abs(vel.VY) > 1e-9 {
		t.Fatalf("ожидалось Velocity{-50,0}, получили %+v", vel)
	}
}

func TestFleeFromMultipleThreats(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	// Угрозы слева и сверху — бежит вправо и вниз.
	herb := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Velocity{},
		model.Flee{DetectRadius: 200, Speed: 50},
		model.FoodSource{Animal: true},
	)
	addEntity(t, s,
		model.Position{X: 50, Y: 100},
		model.Diet{Animal: true},
		model.FoodSource{Animal: true},
	)
	addEntity(t, s,
		model.Position{X: 100, Y: 50},
		model.Diet{Animal: true},
		model.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[model.Velocity](s.World, herb)
	if vel.VX <= 0 || vel.VY <= 0 {
		t.Fatalf("ожидалось движение вправо-вниз, получили %+v", vel)
	}
	if math.Abs(math.Hypot(vel.VX, vel.VY)-50) > 1e-9 {
		t.Fatalf("скорость должна быть равна Flee.Speed, получили %v", math.Hypot(vel.VX, vel.VY))
	}
}

func TestFleeNoThreatsLeavesVelocity(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Velocity{VX: 7, VY: 3},
		model.Flee{DetectRadius: 50, Speed: 50},
		model.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[model.Velocity](s.World, herb)
	if vel.VX != 7 || vel.VY != 3 {
		t.Fatalf("без угроз Velocity не должно меняться, получили %+v", vel)
	}
}

func TestFleeIgnoresNonThreats(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	// Растение рядом — не угроза для травоядного.
	herb := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Velocity{},
		model.Flee{DetectRadius: 100, Speed: 50},
		model.FoodSource{Animal: true},
	)
	addEntity(t, s,
		model.Position{X: 120, Y: 100},
		model.FoodSource{Plant: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[model.Velocity](s.World, herb)
	if vel.VX != 0 || vel.VY != 0 {
		t.Fatalf("растение не должно считаться угрозой, получили %+v", vel)
	}
}

func TestFleeSamePositionPicksNonZeroDirection(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Velocity{},
		model.Flee{DetectRadius: 100, Speed: 50},
		model.FoodSource{Animal: true},
	)
	addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Diet{Animal: true},
		model.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[model.Velocity](s.World, herb)
	speed := math.Hypot(vel.VX, vel.VY)
	if math.Abs(speed-50) > 1e-9 {
		t.Fatalf("при совпадении координат должно выбираться ненулевое направление, получили %+v", vel)
	}
}

func TestFleePredatorNotThreatToPredator(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	// Хищник с Flee не должен бояться другого хищника: хищник не ест хищников.
	pred := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Velocity{},
		model.Flee{DetectRadius: 100, Speed: 50},
		model.FoodSource{Animal: true},
		model.Diet{Animal: true},
	)
	addEntity(t, s,
		model.Position{X: 120, Y: 100},
		model.FoodSource{Animal: true},
		model.Diet{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Flee(s, 1.0)

	vel, _ := ecs.Get[model.Velocity](s.World, pred)
	if vel.VX != 0 || vel.VY != 0 {
		t.Fatalf("хищник не должен убегать от хищника, получили %+v", vel)
	}
}
