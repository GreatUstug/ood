package hunt

import (
	"L8/ecs"
	"L8/model"
	"math"
	"math/rand"
	"testing"
)

func TestFeedingTransfersEnergy(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	eater := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Diet{Plant: true, DetectRadius: 100, EatRadius: 20, EatRate: 10},
		model.Energy{Current: 20, Max: 100},
		model.FoodSource{Animal: true},
	)
	prey := addEntity(t, s,
		model.Position{X: 105, Y: 100},
		model.Energy{Current: 50, Max: 100},
		model.FoodSource{Plant: true},
	)

	s.Index.Rebuild(s.World)
	Feeding(s, 1.0) // amount = min(10, 50, 80) = 10

	enEater, _ := ecs.Get[model.Energy](s.World, eater)
	enPrey, _ := ecs.Get[model.Energy](s.World, prey)
	if math.Abs(enEater.Current-30) > 1e-9 {
		t.Fatalf("потребитель должен получить 10, получили %v", enEater.Current)
	}
	if math.Abs(enPrey.Current-40) > 1e-9 {
		t.Fatalf("жертва должна отдать 10, получили %v", enPrey.Current)
	}
}

func TestFeedingRespectsPreyEnergy(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	eater := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Diet{Plant: true, DetectRadius: 100, EatRadius: 20, EatRate: 100},
		model.Energy{Current: 20, Max: 100},
		model.FoodSource{Animal: true},
	)
	prey := addEntity(t, s,
		model.Position{X: 105, Y: 100},
		model.Energy{Current: 3, Max: 100},
		model.FoodSource{Plant: true},
	)

	s.Index.Rebuild(s.World)
	Feeding(s, 1.0)

	enEater, _ := ecs.Get[model.Energy](s.World, eater)
	enPrey, _ := ecs.Get[model.Energy](s.World, prey)
	if math.Abs(enEater.Current-23) > 1e-9 {
		t.Fatalf("потребитель должен получить 3, получили %v", enEater.Current)
	}
	if enPrey.Current != 0 {
		t.Fatalf("жертва должна обнулиться, получили %v", enPrey.Current)
	}
}

func TestFeedingRespectsEaterCapacity(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	eater := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Diet{Plant: true, DetectRadius: 100, EatRadius: 20, EatRate: 100},
		model.Energy{Current: 95, Max: 100},
		model.FoodSource{Animal: true},
	)
	prey := addEntity(t, s,
		model.Position{X: 105, Y: 100},
		model.Energy{Current: 50, Max: 100},
		model.FoodSource{Plant: true},
	)

	s.Index.Rebuild(s.World)
	Feeding(s, 1.0)

	enEater, _ := ecs.Get[model.Energy](s.World, eater)
	enPrey, _ := ecs.Get[model.Energy](s.World, prey)
	if math.Abs(enEater.Current-100) > 1e-9 {
		t.Fatalf("потребитель не должен превышать максимум, получили %v", enEater.Current)
	}
	if math.Abs(enPrey.Current-45) > 1e-9 {
		t.Fatalf("жертва должна отдать 5, получили %v", enPrey.Current)
	}
}

func TestFeedingIgnoresWrongFood(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	eater := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Diet{Plant: true, DetectRadius: 100, EatRadius: 20, EatRate: 10},
		model.Energy{Current: 20, Max: 100},
		model.FoodSource{Animal: true},
	)
	prey := addEntity(t, s,
		model.Position{X: 105, Y: 100},
		model.Energy{Current: 50, Max: 100},
		model.FoodSource{Animal: true},
		model.Diet{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Feeding(s, 1.0)

	enEater, _ := ecs.Get[model.Energy](s.World, eater)
	enPrey, _ := ecs.Get[model.Energy](s.World, prey)
	if enEater.Current != 20 || enPrey.Current != 50 {
		t.Fatalf("неподходящая пища не должна передавать энергию, получили eater=%v prey=%v", enEater.Current, enPrey.Current)
	}
}

func TestFeedingDoesNotEatSelf(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	eater := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Diet{Plant: true, DetectRadius: 100, EatRadius: 20, EatRate: 10},
		model.Energy{Current: 20, Max: 100},
		model.FoodSource{Plant: true},
	)

	s.Index.Rebuild(s.World)
	Feeding(s, 1.0)

	en, _ := ecs.Get[model.Energy](s.World, eater)
	if en.Current != 20 {
		t.Fatalf("организм не должен есть сам себя, получили %v", en.Current)
	}
}

func TestFeedingMultipleEatersDoNotOverspendPrey(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	prey := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Energy{Current: 10, Max: 100},
		model.FoodSource{Plant: true},
	)
	eater1 := addEntity(t, s,
		model.Position{X: 105, Y: 100},
		model.Diet{Plant: true, DetectRadius: 100, EatRadius: 20, EatRate: 8},
		model.Energy{Current: 0, Max: 100},
		model.FoodSource{Animal: true},
	)
	eater2 := addEntity(t, s,
		model.Position{X: 95, Y: 100},
		model.Diet{Plant: true, DetectRadius: 100, EatRadius: 20, EatRate: 8},
		model.Energy{Current: 0, Max: 100},
		model.FoodSource{Animal: true},
	)

	s.Index.Rebuild(s.World)
	Feeding(s, 1.0)

	enPrey, _ := ecs.Get[model.Energy](s.World, prey)
	en1, _ := ecs.Get[model.Energy](s.World, eater1)
	en2, _ := ecs.Get[model.Energy](s.World, eater2)

	if enPrey.Current < 0 {
		t.Fatalf("жертва не должна уходить в минус, получили %v", enPrey.Current)
	}
	totalGained := en1.Current + en2.Current
	if math.Abs(totalGained-10) > 1e-9 {
		t.Fatalf("суммарно потребители должны получить 10, получили %v", totalGained)
	}
}

func TestFeedingRespectsEatRateBudget(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	eater := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Diet{Plant: true, DetectRadius: 100, EatRadius: 20, EatRate: 10},
		model.Energy{Current: 0, Max: 100},
		model.FoodSource{Animal: true},
	)

	addEntity(t, s, model.Position{X: 105, Y: 100}, model.Energy{Current: 50, Max: 100}, model.FoodSource{Plant: true})
	addEntity(t, s, model.Position{X: 95, Y: 100}, model.Energy{Current: 50, Max: 100}, model.FoodSource{Plant: true})

	s.Index.Rebuild(s.World)
	Feeding(s, 1.0) // бюджет 10, суммарно не больше 10

	en, _ := ecs.Get[model.Energy](s.World, eater)
	if math.Abs(en.Current-10) > 1e-9 {
		t.Fatalf("за шаг потребитель должен съесть не больше EatRate*dt=10, получили %v", en.Current)
	}
}
