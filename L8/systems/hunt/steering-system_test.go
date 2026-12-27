package hunt

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"math"
	"math/rand"
	"testing"
)

func TestSteeringMovesTowardFood(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Movement{Speed: 40, EnergyPerMeter: 0.1},
		components.Diet{Plant: true, DetectRadius: 200, EatRadius: 10, EatRate: 20},
		components.FoodSource{Animal: true},
	)
	addEntity(t, s,
		components.Position{X: 200, Y: 100},
		components.FoodSource{Plant: true},
	)

	s.Index.Rebuild(s.World)
	Steering(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	if vel.VX <= 0 {
		t.Fatalf("травоядное должно двигаться вправо к растению, получили %+v", vel)
	}
	if math.Abs(vel.VY) > 1e-9 {
		t.Fatalf("движение должно быть по горизонтали, получили %+v", vel)
	}
	if math.Abs(math.Hypot(vel.VX, vel.VY)-40) > 1e-9 {
		t.Fatalf("скорость должна быть равна Movement.Speed, получили %v", math.Hypot(vel.VX, vel.VY))
	}
}

func TestSteeringPicksNearestFood(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Movement{Speed: 40, EnergyPerMeter: 0.1},
		components.Diet{Plant: true, DetectRadius: 300, EatRadius: 10, EatRate: 20},
		components.FoodSource{Animal: true},
	)
	// Ближнее растение слева
	addEntity(t, s, components.Position{X: 80, Y: 100}, components.FoodSource{Plant: true})
	// Дальнее растение справа
	addEntity(t, s, components.Position{X: 250, Y: 100}, components.FoodSource{Plant: true})

	s.Index.Rebuild(s.World)
	Steering(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	if vel.VX >= 0 {
		t.Fatalf("должно двигаться влево к ближайшему растению, получили %+v", vel)
	}
}

func TestSteeringIgnoresWrongFood(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Movement{Speed: 40, EnergyPerMeter: 0.1},
		components.Diet{Plant: true, DetectRadius: 200, EatRadius: 10, EatRate: 20},
		components.FoodSource{Animal: true},
	)
	// Рядом хищник — не пища для травоядного
	addEntity(t, s,
		components.Position{X: 120, Y: 100},
		components.FoodSource{Animal: true},
		components.Diet{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Steering(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	// Должно быть случайное блуждание, а не движение к хищнику.
	// Проверяем, что скорость ненулевая и равна Movement.Speed.
	if math.Abs(math.Hypot(vel.VX, vel.VY)-40) > 1e-9 {
		t.Fatalf("при отсутствии пищи должно быть случайное блуждание со скоростью 40, получили %+v", vel)
	}
}

func TestSteeringDoesNotOverrideFlee(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{VX: -50, VY: 0}, // Flee уже задал
		components.Flee{DetectRadius: 100, Speed: 50},
		components.Fleeing{},
		components.Movement{Speed: 40, EnergyPerMeter: 0.1},
		components.Diet{Plant: true, DetectRadius: 200, EatRadius: 10, EatRate: 20},
		components.FoodSource{Animal: true},
	)
	addEntity(t, s, components.Position{X: 200, Y: 100}, components.FoodSource{Plant: true})

	s.Index.Rebuild(s.World)
	Steering(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	if vel.VX != -50 || vel.VY != 0 {
		t.Fatalf("Steering не должен перезаписывать решение Flee, получили %+v", vel)
	}
}

func TestSteeringRandomWanderHasSpeed(t *testing.T) {
	cfg := domain.DefaultConfig()
	s := domain.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	herb := addEntity(t, s,
		components.Position{X: 100, Y: 100},
		components.Velocity{},
		components.Movement{Speed: 40, EnergyPerMeter: 0.1},
		components.Diet{Plant: true, DetectRadius: 50, EatRadius: 10, EatRate: 20},
		components.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Steering(s, 1.0)

	vel, _ := ecs.Get[components.Velocity](s.World, herb)
	speed := math.Hypot(vel.VX, vel.VY)
	if math.Abs(speed-40) > 1e-9 {
		t.Fatalf("случайное блуждание должно иметь скорость Movement.Speed, получили %v", speed)
	}
}
