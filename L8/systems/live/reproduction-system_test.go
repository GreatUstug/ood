package live

import (
	"L8/ecs"
	"L8/model"
	"L8/systems/movement"
	"math"
	"math/rand"
	"reflect"
	"testing"
)

func TestReproductionRequiresThreshold(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	parent := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Energy{Current: 10, Max: 100}, // ниже порога 0.7*100
		model.Reproduction{
			Threshold: 0.7, Interval: 0, OffspringCount: 1,
			EnergyPerOffspring: 10, Mode: model.ReproduceByBirth,
		},
		model.FoodSource{Plant: true},
	)

	Reproduction(s, 1.0)

	// Потомков быть не должно.
	all := s.World.Query(reflect.TypeOf(model.Energy{}))
	if len(all) != 1 || all[0] != parent {
		t.Fatalf("при энергии ниже порога потомков быть не должно, получили %v", all)
	}
}

func TestReproductionByBirthKeepsParent(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	parent := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Energy{Current: 80, Max: 100},
		model.Reproduction{
			Threshold: 0.7, Interval: 0, OffspringCount: 1,
			EnergyPerOffspring: 30, Mode: model.ReproduceByBirth,
		},
		model.FoodSource{Plant: true},
		model.Renderable{Shape: model.ShapeTriangle, Size: 12},
	)

	Reproduction(s, 1.0)

	all := s.World.Query(reflect.TypeOf(model.Energy{}))
	if len(all) != 2 {
		t.Fatalf("ожидалось 2 сущности (родитель + потомок), получили %d", len(all))
	}
	if !ecs.Has[model.Energy](s.World, parent) {
		t.Fatal("родитель должен остаться")
	}
	en, _ := ecs.Get[model.Energy](s.World, parent)
	if math.Abs(en.Current-50) > 1e-9 {
		t.Fatalf("родитель должен отдать 30, ожидалось 50, получили %v", en.Current)
	}
}

func TestReproductionByDivisionRemovesParent(t *testing.T) {
	cfg := model.DefaultConfig()
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	parent := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Energy{Current: 80, Max: 100},
		model.Reproduction{
			Threshold: 0.7, Interval: 0, OffspringCount: 2,
			EnergyPerOffspring: 20, Mode: model.ReproduceByDivision,
			MinDistance: 10,
		},
		model.FoodSource{Plant: true},
		model.Renderable{Shape: model.ShapeTriangle, Size: 12},
	)

	Reproduction(s, 1.0)
	s.World.Flush()

	if ecs.Has[model.Energy](s.World, parent) {
		t.Fatal("при делении родитель должен исчезнуть")
	}
	all := s.World.Query(reflect.TypeOf(model.Energy{}))
	if len(all) != 2 {
		t.Fatalf("ожидалось 2 потомка, получили %d", len(all))
	}
	var sum float64
	for _, e := range all {
		en, _ := ecs.Get[model.Energy](s.World, e)
		sum += en.Current
	}
	if math.Abs(sum-80) > 1e-9 {
		t.Fatalf("суммарная энергия потомков должна равняться энергии родителя 80, получили %v", sum)
	}
}

func TestReproductionMutationAddsMovement(t *testing.T) {
	cfg := model.DefaultConfig()
	cfg.MutationChance = 1.0 // гарантированная мутация
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	parent := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Energy{Current: 80, Max: 100},
		model.Reproduction{
			Threshold: 0.7, Interval: 0, OffspringCount: 1,
			EnergyPerOffspring: 30, Mode: model.ReproduceByBirth,
		},
		model.FoodSource{Plant: true},
		model.Renderable{Shape: model.ShapeTriangle, Size: 12},
	)

	Reproduction(s, 1.0)

	all := s.World.Query(reflect.TypeOf(model.Energy{}))
	var child ecs.Entity
	for _, e := range all {
		if e != parent {
			child = e
		}
	}
	if child == 0 {
		t.Fatal("потомок не создан")
	}
	if !ecs.Has[model.Movement](s.World, child) {
		t.Fatal("у потомка должна появиться способность двигаться")
	}
	if !ecs.Has[model.Velocity](s.World, child) {
		t.Fatal("у потомка должен быть Velocity")
	}
	// Родитель не мутирует.
	if ecs.Has[model.Movement](s.World, parent) {
		t.Fatal("родитель не должен мутировать")
	}
	// Визуальный признак обновлён.
	r, _ := ecs.Get[model.Renderable](s.World, child)
	if !r.HasMovementMark {
		t.Fatal("у потомка должен быть признак движения в Renderable")
	}
}

func TestMutatedPlantParticipatesInMovement(t *testing.T) {
	cfg := model.DefaultConfig()
	cfg.MutationChance = 1.0
	s := model.NewSimulation(cfg, rand.New(rand.NewSource(1)))

	parent := addEntity(t, s,
		model.Position{X: 100, Y: 100},
		model.Energy{Current: 80, Max: 100},
		model.Reproduction{
			Threshold: 0.7, Interval: 0, OffspringCount: 1,
			EnergyPerOffspring: 30, Mode: model.ReproduceByBirth,
		},
		model.FoodSource{Plant: true},
		model.Renderable{Shape: model.ShapeTriangle, Size: 12},
	)

	Reproduction(s, 1.0)

	all := s.World.Query(reflect.TypeOf(model.Energy{}))
	var child ecs.Entity
	for _, e := range all {
		if e != parent {
			child = e
		}
	}
	if child == 0 {
		t.Fatal("потомок не создан")
	}

	// Задаём скорость и двигаем — Movement должен обработать потомка.
	_ = ecs.Update(s.World, child, model.Velocity{VX: 10, VY: 0})
	before, _ := ecs.Get[model.Position](s.World, child)

	movement.Movement(s, 1.0)

	after, _ := ecs.Get[model.Position](s.World, child)
	if after.X == before.X {
		t.Fatal("мутировавшее растение должно двигаться через MovementSystem")
	}
}
