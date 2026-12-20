package ecs

import (
	"reflect"
	"testing"
)

type Position struct{ X, Y float64 }
type Energy struct{ Current, Max float64 }

func TestCreateEntityUnique(t *testing.T) {
	w := NewWorld()
	a := w.CreateEntity()
	b := w.CreateEntity()
	if a == b {
		t.Fatalf("ожидались разные ID, получили %d и %d", a, b)
	}
}

func TestDestroyRemovesComponents(t *testing.T) {
	w := NewWorld()
	e := w.CreateEntity()
	if err := Add(w, e, Position{1, 2}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}
	if err := Add(w, e, Energy{10, 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}

	w.DestroyEntity(e)
	w.Flush()

	if Has[Position](w, e) {
		t.Fatal("Position должен быть удалён")
	}
	if Has[Energy](w, e) {
		t.Fatal("Energy должен быть удалён")
	}
}

func TestQueryChangesWithComponentSet(t *testing.T) {
	w := NewWorld()
	e := w.CreateEntity()
	if err := Add(w, e, Position{0, 0}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}

	posType := reflect.TypeOf(Position{})
	enType := reflect.TypeOf(Energy{})

	if got := w.Query(posType); len(got) != 1 {
		t.Fatalf("ожидалась 1 сущность с Position, получили %d", len(got))
	}
	if got := w.Query(posType, enType); len(got) != 0 {
		t.Fatalf("ожидалось 0 сущностей с Position+Energy, получили %d", len(got))
	}

	if err := Add(w, e, Energy{5, 10}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}
	if got := w.Query(posType, enType); len(got) != 1 {
		t.Fatalf("ожидалась 1 сущность с Position+Energy, получили %d", len(got))
	}

	Remove[Energy](w, e)
	if got := w.Query(posType, enType); len(got) != 0 {
		t.Fatalf("после удаления Energy ожидалось 0, получили %d", len(got))
	}
}

func TestDestroyedEntityExcludedFromQuery(t *testing.T) {
	w := NewWorld()
	e := w.CreateEntity()
	if err := Add(w, e, Position{0, 0}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}

	w.DestroyEntity(e)
	if got := w.Query(reflect.TypeOf(Position{})); len(got) != 0 {
		t.Fatalf("удалённая сущность не должна попадать в Query, получили %d", len(got))
	}
	w.Flush()
	if Has[Position](w, e) {
		t.Fatal("после Flush компоненты должны быть удалены")
	}
}

func TestAddDuplicateReturnsError(t *testing.T) {
	w := NewWorld()
	e := w.CreateEntity()
	if err := Add(w, e, Position{1, 2}); err != nil {
		t.Fatalf("первый Add: %v", err)
	}
	if err := Add(w, e, Position{3, 4}); err == nil {
		t.Fatal("ожидалась ошибка при повторном Add")
	}
	p, ok := Get[Position](w, e)
	if !ok || p.X != 1 || p.Y != 2 {
		t.Fatalf("компонент не должен был измениться, получили %+v ok=%v", p, ok)
	}
}

func TestUpdateReplacesComponent(t *testing.T) {
	w := NewWorld()
	e := w.CreateEntity()
	if err := Add(w, e, Position{1, 2}); err != nil {
		t.Fatalf("Add: %v", err)
	}
	if err := Update(w, e, Position{3, 4}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	p, ok := Get[Position](w, e)
	if !ok || p.X != 3 || p.Y != 4 {
		t.Fatalf("ожидалось Position{3,4}, получили %+v ok=%v", p, ok)
	}
}

func TestUpdateMissingComponentReturnsError(t *testing.T) {
	w := NewWorld()
	e := w.CreateEntity()
	if err := Update(w, e, Position{3, 4}); err == nil {
		t.Fatal("ожидалась ошибка при Update отсутствующего компонента")
	}
}

func TestQueryPicksSmallestStore(t *testing.T) {
	w := NewWorld()

	for i := 0; i < 100; i++ {
		e := w.CreateEntity()
		if err := Add(w, e, Position{float64(i), 0}); err != nil {
			t.Fatalf("Add Position: %v", err)
		}
	}
	target := w.CreateEntity()
	if err := Add(w, target, Position{999, 999}); err != nil {
		t.Fatalf("Add Position: %v", err)
	}
	if err := Add(w, target, Energy{50, 100}); err != nil {
		t.Fatalf("Add Energy: %v", err)
	}

	got := w.Query(reflect.TypeOf(Position{}), reflect.TypeOf(Energy{}))
	if len(got) != 1 || got[0] != target {
		t.Fatalf("ожидалась только целевая сущность %d, получили %v", target, got)
	}
}
