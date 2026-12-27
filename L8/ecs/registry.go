package ecs

import (
	"fmt"
	"reflect"
)

type Entity uint64

type World struct {
	nextID     Entity
	components map[reflect.Type]map[Entity]any
	dead       map[Entity]bool
}

func NewWorld() *World {
	return &World{
		nextID:     1,
		components: make(map[reflect.Type]map[Entity]any),
		dead:       make(map[Entity]bool),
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
		for _, store := range w.components {
			delete(store, e)
		}
		delete(w.dead, e)
	}
}

func (w *World) AddComponent(entity Entity, comp any) error {
	typ := reflect.TypeOf(comp)
	store, ok := w.components[typ]
	if !ok {
		store = make(map[Entity]any)
		w.components[typ] = store
	}
	if _, exists := store[entity]; exists {
		return fmt.Errorf("component already exists for entity %d: %v", entity, typ)
	}
	store[entity] = comp
	return nil
}

func (w *World) UpdateComponentValue(entity Entity, comp any) error {
	typ := reflect.TypeOf(comp)
	store, ok := w.components[typ]
	if !ok {
		return fmt.Errorf("component type not found: %v", typ)
	}
	if _, exists := store[entity]; !exists {
		return fmt.Errorf("component not found for entity %d: %v", entity, typ)
	}
	store[entity] = comp
	return nil
}

func (w *World) RemoveComponent(e Entity, typ reflect.Type) {
	if store, ok := w.components[typ]; ok {
		delete(store, e)
	}
}

func (w *World) HasComponent(entity Entity, typ reflect.Type) bool {
	store, ok := w.components[typ]
	if !ok {
		return false
	}
	_, exists := store[entity]
	return exists
}

func (w *World) GetComponent(e Entity, target any) bool {
	typ := reflect.TypeOf(target).Elem()
	store, ok := w.components[typ]
	if !ok {
		return false
	}
	c, exists := store[e]
	if !exists {
		return false
	}
	reflect.ValueOf(target).Elem().Set(reflect.ValueOf(c))
	return true
}

func (w *World) Query(types ...reflect.Type) []Entity {
	if len(types) == 0 {
		return nil
	}
	first, ok := w.components[types[0]]
	if !ok {
		return nil
	}
	stores := make([]map[Entity]any, len(types))
	smallest := 0
	for i, typ := range types {
		store, ok := w.components[typ]
		if !ok {
			return nil
		}
		stores[i] = store
		if len(store) < len(stores[smallest]) {
			smallest = i
		}
	}
	result := make([]Entity, 0, len(first))
	for e := range stores[smallest] {
		if w.dead[e] {
			continue
		}
		all := true
		for i, store := range stores {
			if i == smallest {
				continue
			}
			if _, ok = store[e]; !ok {
				all = false
				break
			}

		}
		if all {
			result = append(result, e)
		}
	}
	return result
}

func (w *World) IsDead(e Entity) bool {
	return w.dead[e]
}

func Add[T any](w *World, entity Entity, comp T) error {
	return w.AddComponent(entity, comp)
}

func Update[T any](w *World, entity Entity, comp T) error {
	return w.UpdateComponentValue(entity, comp)
}

func Get[T any](w *World, e Entity) (T, bool) {
	var zero T
	typ := reflect.TypeOf((*T)(nil)).Elem()
	store, ok := w.components[typ]
	if !ok {
		return zero, false
	}
	c, exists := store[e]
	if !exists {
		return zero, false
	}
	v, ok := c.(T)
	return v, ok
}

func Has[T any](w *World, e Entity) bool {
	return w.HasComponent(e, reflect.TypeOf((*T)(nil)).Elem())
}

func Remove[T any](w *World, e Entity) {
	w.RemoveComponent(e, reflect.TypeOf((*T)(nil)).Elem())
}
