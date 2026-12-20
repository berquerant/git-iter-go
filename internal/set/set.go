// Package set provides a generic set backed by map[T]struct{}.
package set

import (
	"iter"
	"maps"
	"slices"
)

// Set is an unordered collection of unique comparable values.
// A nil Set is safe to read (Has, Len, Values, All) and behaves as an empty set.
type Set[T comparable] map[T]struct{}

// New creates a new Set containing the given items.
func New[T comparable](items ...T) Set[T] {
	s := make(Set[T], len(items))
	s.Add(items...)
	return s
}

// Add inserts items into the set.
func (s Set[T]) Add(items ...T) {
	for _, item := range items {
		s[item] = struct{}{}
	}
}

// Delete removes items from the set.
func (s Set[T]) Delete(items ...T) {
	for _, item := range items {
		delete(s, item)
	}
}

// Has reports whether item is present in the set.
func (s Set[T]) Has(item T) bool {
	_, ok := s[item]
	return ok
}

// Len returns the number of elements in the set.
func (s Set[T]) Len() int {
	return len(s)
}

// All returns an iterator over all elements in the set.
func (s Set[T]) All() iter.Seq[T] {
	return maps.Keys(s)
}

// Values returns a slice containing all elements in the set in unspecified order.
func (s Set[T]) Values() []T {
	return slices.Collect(s.All())
}
