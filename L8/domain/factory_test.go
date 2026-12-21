package domain

import (
	"L8/components"
	"L8/ecs"
	"reflect"
	"testing"
)

func TestNewPlantComponents(t *testing.T) {
	w := ecs.NewWorld()
	cfg := DefaultConfig()

	e, err := NewPlant(w, cfg, 100, 200)
	if err != nil {
		t.Fatalf("NewPlant: %v", err)
	}

	if !ecs.Has[components.Position](w, e) {
		t.Fatal("у растения должна быть Position")
	}
	if !ecs.Has[components.Energy](w, e) {
		t.Fatal("у растения должна быть Energy")
	}
	if !ecs.Has[components.Photosynthesis](w, e) {
		t.Fatal("у растения должен быть Photosynthesis")
	}
	if !ecs.Has[components.Reproduction](w, e) {
		t.Fatal("у растения должен быть Reproduction")
	}
	if !ecs.Has[components.Renderable](w, e) {
		t.Fatal("у растения должен быть Renderable")
	}

	fs, ok := ecs.Get[components.FoodSource](w, e)
	if !ok || !fs.Plant || fs.Animal {
		t.Fatalf("растение должно быть FoodSource{Plant:true}, получили %+v ok=%v", fs, ok)
	}

	if ecs.Has[components.Movement](w, e) {
		t.Fatal("у растения не должно быть Movement")
	}
	if ecs.Has[components.Diet](w, e) {
		t.Fatal("у растения не должно быть Diet")
	}

	pos, _ := ecs.Get[components.Position](w, e)
	if pos.X != 100 || pos.Y != 200 {
		t.Fatalf("ожидалось Position{100,200}, получили %+v", pos)
	}
}

func TestNewHerbivoreComponents(t *testing.T) {
	w := ecs.NewWorld()
	cfg := DefaultConfig()

	e, err := NewHerbivore(w, cfg, 10, 20)
	if err != nil {
		t.Fatalf("NewHerbivore: %v", err)
	}

	if !ecs.Has[components.Movement](w, e) {
		t.Fatal("у травоядного должен быть Movement")
	}
	if !ecs.Has[components.Velocity](w, e) {
		t.Fatal("у травоядного должен быть Velocity")
	}
	if !ecs.Has[components.Diet](w, e) {
		t.Fatal("у травоядного должен быть Diet")
	}
	if !ecs.Has[components.Flee](w, e) {
		t.Fatal("у травоядного должен быть Flee")
	}

	fs, _ := ecs.Get[components.FoodSource](w, e)
	if !fs.Animal || fs.Plant {
		t.Fatalf("травоядное должно быть FoodSource{Animal:true}, получили %+v", fs)
	}

	diet, _ := ecs.Get[components.Diet](w, e)
	if !diet.Plant || diet.Animal {
		t.Fatalf("рацион травоядного должен быть растительным, получили %+v", diet)
	}

	if ecs.Has[components.Photosynthesis](w, e) {
		t.Fatal("у травоядного не должно быть Photosynthesis")
	}
}

func TestNewPredatorComponents(t *testing.T) {
	w := ecs.NewWorld()
	cfg := DefaultConfig()

	e, err := NewPredator(w, cfg, 30, 40)
	if err != nil {
		t.Fatalf("NewPredator: %v", err)
	}

	if !ecs.Has[components.Movement](w, e) {
		t.Fatal("у хищника должен быть Movement")
	}
	if !ecs.Has[components.Diet](w, e) {
		t.Fatal("у хищника должен быть Diet")
	}

	fs, _ := ecs.Get[components.FoodSource](w, e)
	if !fs.Animal {
		t.Fatalf("хищник должен быть FoodSource{Animal:true}, получили %+v", fs)
	}

	diet, _ := ecs.Get[components.Diet](w, e)
	if !diet.Animal || diet.Plant {
		t.Fatalf("рацион хищника должен быть животным, получили %+v", diet)
	}

	if ecs.Has[components.Flee](w, e) {
		t.Fatal("у хищника по шаблону не должно быть Flee")
	}
}

func TestFactoryEntitiesFoundByQuery(t *testing.T) {
	w := ecs.NewWorld()
	cfg := DefaultConfig()

	if _, err := NewPlant(w, cfg, 0, 0); err != nil {
		t.Fatalf("NewPlant: %v", err)
	}
	if _, err := NewHerbivore(w, cfg, 0, 0); err != nil {
		t.Fatalf("NewHerbivore: %v", err)
	}
	if _, err := NewPredator(w, cfg, 0, 0); err != nil {
		t.Fatalf("NewPredator: %v", err)
	}

	photos := w.Query(reflect.TypeOf(components.Position{}), reflect.TypeOf(components.Photosynthesis{}))
	if len(photos) != 1 {
		t.Fatalf("ожидалась 1 фотосинтезирующая сущность, получили %d", len(photos))
	}

	movable := w.Query(reflect.TypeOf(components.Position{}), reflect.TypeOf(components.Movement{}))
	if len(movable) != 2 {
		t.Fatalf("ожидались 2 подвижные сущности, получили %d", len(movable))
	}

	plantDiet := w.Query(reflect.TypeOf(components.Diet{}))
	if len(plantDiet) != 2 {
		t.Fatalf("ожидались 2 сущности с Diet, получили %d", len(plantDiet))
	}
}
