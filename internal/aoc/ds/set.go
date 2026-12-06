package ds

import (
	"maps"
	"slices"
)

// Set is an unordered collection of unique values.
type Set[T comparable] struct{
	c map[T]struct{}
}

// Add inserts v and reports whether it was added.
func (s *Set[T]) Add(v T) bool {
	if s.c == nil {
		s.c = make(map[T]struct{})
	}
	if exists := s.Contains(v); !exists {
		s.c[v] = struct{}{}
		return true
	}
	return false
}

// Remove deletes v.
func (s *Set[T]) Remove(v T) {
	delete(s.c, v)
}

// Contains reports whether v is in the set.
func (s *Set[T]) Contains(v T) bool {
	_, found := s.c[v]
	return found
}

// Clear removes all values.
func (s *Set[T]) Clear() {
	s.c = make(map[T]struct{})
}

// Slice returns the values in no particular order.
func (s *Set[T]) Slice() []T {
	return slices.Collect(maps.Keys(s.c))
}

// Len returns the number of values.
func (s *Set[T]) Len() int {
	return len(s.c)
}

// NewSet returns a Set containing the given items.
func NewSet[T comparable](items ...T) Set[T] {
	ret := Set[T]{c: make(map[T]struct{})}
	for _, i := range items {
		ret.Add(i)
	}
	return ret
}
