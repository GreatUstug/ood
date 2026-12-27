package ecs

import (
	"fmt"
	"reflect"
	"slices"
)

type Entity uint64

type World struct {
	nextID Entity
	stores map[reflect.Type]any // reflect.Type -> *Store[T]
	dead   map[Entity]bool
}

func NewWorld() *World {
	return &World{
		nextID: 1,
		stores: make(map[reflect.Type]any),
		dead:   make(map[Entity]bool),
	}
}

func (w *World) CreateEntity() Entity {
	e := w.nextID
	w.nextID++
	return e
}

func (w *World) DestroyEntity(entity Entity) {
	w.dead[entity] = true
}

func (w *World) Flush() {
	for e := range w.dead {
		for _, s := range w.stores {
			s.(anyStore).Remove(e)
		}
		delete(w.dead, e)
	}
}

// storeFor возвращает типизированный store для T, создавая его при необходимости.
func storeFor[T any](w *World) *Store[T] {
	typ := reflect.TypeOf((*T)(nil)).Elem()
	if s, ok := w.stores[typ]; ok {
		return s.(*Store[T])
	}
	s := NewStore[T]()
	w.stores[typ] = s
	return s
}

// storeByType возвращает store по reflect.Type как anyStore.
func (w *World) storeByType(typ reflect.Type) (anyStore, bool) {
	s, ok := w.stores[typ]
	if !ok {
		return nil, false
	}
	return s.(anyStore), true
}

func (w *World) RemoveComponent(e Entity, typ reflect.Type) {
	if s, ok := w.storeByType(typ); ok {
		s.Remove(e)
	}
}

func (w *World) HasComponent(entity Entity, typ reflect.Type) bool {
	s, ok := w.storeByType(typ)
	if !ok {
		return false
	}
	return s.Has(entity)
}

func (w *World) Query(types ...reflect.Type) []Entity {
	if len(types) == 0 {
		return nil
	}
	stores := make([]anyStore, len(types))
	smallest := 0
	for i, typ := range types {
		s, ok := w.storeByType(typ)
		if !ok {
			return nil
		}
		stores[i] = s
		if s.Len() < stores[smallest].Len() {
			smallest = i
		}
	}
	base := stores[smallest]
	entities := base.Entities()
	result := make([]Entity, 0, len(entities))
	for _, e := range entities {
		if w.dead[e] {
			continue
		}
		all := true
		for i, s := range stores {
			if i == smallest {
				continue
			}
			if !s.Has(e) {
				all = false
				break
			}
		}
		if all {
			result = append(result, e)
		}
	}
	slices.Sort(result) // порядок map случаен, а от него зависит повторяемость по seed
	return result
}

func (w *World) IsDead(e Entity) bool {
	return w.dead[e]
}

// --- Дженерик-обёртки, основной путь ---

func Add[T any](w *World, entity Entity, comp T) error {
	s := storeFor[T](w)
	if !s.Add(entity, comp) {
		return fmt.Errorf("component already exists for entity %d: %T", entity, comp)
	}
	return nil
}

func Update[T any](w *World, entity Entity, comp T) error {
	s := storeFor[T](w)
	if !s.Update(entity, comp) {
		return fmt.Errorf("component not found for entity %d: %T", entity, comp)
	}
	return nil
}

func Get[T any](w *World, e Entity) (T, bool) {
	var zero T
	s, ok := w.stores[reflect.TypeOf((*T)(nil)).Elem()]
	if !ok {
		return zero, false
	}
	return s.(*Store[T]).Get(e)
}

func Has[T any](w *World, e Entity) bool {
	s, ok := w.stores[reflect.TypeOf((*T)(nil)).Elem()]
	if !ok {
		return false
	}
	return s.(anyStore).Has(e)
}

func Remove[T any](w *World, e Entity) {
	s, ok := w.stores[reflect.TypeOf((*T)(nil)).Elem()]
	if ok {
		s.(anyStore).Remove(e)
	}
}
