package ecs

type Store[T any] struct {
	data map[Entity]T
}

func NewStore[T any]() *Store[T] {
	return &Store[T]{data: make(map[Entity]T)}
}

func (s *Store[T]) Add(e Entity, v T) bool {
	if _, exists := s.data[e]; exists {
		return false
	}
	s.data[e] = v
	return true
}

func (s *Store[T]) Get(e Entity) (T, bool) {
	v, ok := s.data[e]
	return v, ok
}

func (s *Store[T]) Update(e Entity, v T) bool {
	if _, exists := s.data[e]; !exists {
		return false
	}
	s.data[e] = v
	return true
}

func (s *Store[T]) Remove(e Entity) {
	delete(s.data, e)
}

func (s *Store[T]) Has(e Entity) bool {
	_, ok := s.data[e]
	return ok
}

func (s *Store[T]) Len() int { return len(s.data) }

func (s *Store[T]) Entities() []Entity {
	out := make([]Entity, 0, len(s.data))
	for e := range s.data {
		out = append(out, e)
	}
	return out
}

// anyStore - общий интерфейс для операций, не зависящих от типа T.
type anyStore interface {
	Has(Entity) bool
	Remove(Entity)
	Len() int
	Entities() []Entity
}
