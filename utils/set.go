package utils

import (
	"iter"
	"maps"
)

type Set[T comparable] struct {
	elems map[T]struct{}
}

func (s *Set[T]) Add(item T) {
	s.elems[item] = struct{}{}
}

func (s *Set[T]) Has(item T) bool {
	_, exists := s.elems[item]
	return exists
}

func (s *Set[T]) Remove(item T) {
	delete(s.elems, item)
}

func (s *Set[T]) Len() int {
	return len(s.elems)
}

// Can be ranged over directly, but iterator return allows
// for slices.Collect and .Sorted usage.
func (s *Set[T]) Items() iter.Seq[T] {
	return maps.Keys(s.elems)
}

func NewSet[T comparable](items ...T) *Set[T] {
	s := &Set[T]{elems: make(map[T]struct{})}
	for _, item := range items {
		s.Add(item)
	}
	return s
}
