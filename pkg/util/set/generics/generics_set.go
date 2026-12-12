package generics

import (
	"sync"
)

type Set[T comparable] map[T]struct{}

func MakeSet[T comparable]() Set[T] {
	return make(Set[T])
}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Delete(v T) {
	delete(s, v)
}

func (s Set[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

func (s Set[T]) Len() int {
	return len(s)
}

func (s Set[T]) Iterate(f func(T)) {
	for v := range s {
		f(v)
	}
}

// ThreadSafeSet is a set safe for concurrent use.
type ThreadSafeSet[T comparable] struct {
	l sync.RWMutex
	m map[T]struct{}
}

// NewThreadSafeSet returns an empty ThreadSafeSet.
func NewThreadSafeSet[T comparable]() *ThreadSafeSet[T] {
	return &ThreadSafeSet[T]{m: make(map[T]struct{})}
}

// Add inserts v.
func (s *ThreadSafeSet[T]) Add(v T) {
	s.l.Lock()
	defer s.l.Unlock()
	s.m[v] = struct{}{}
}

// Delete removes v.
func (s *ThreadSafeSet[T]) Delete(v T) {
	s.l.Lock()
	defer s.l.Unlock()
	delete(s.m, v)
}

// Contains reports whether v is in the set.
func (s *ThreadSafeSet[T]) Contains(v T) bool {
	s.l.RLock()
	defer s.l.RUnlock()
	_, ok := s.m[v]
	return ok
}

// Len returns the number of elements.
func (s *ThreadSafeSet[T]) Len() int {
	s.l.RLock()
	defer s.l.RUnlock()
	return len(s.m)
}

// Iterate calls f for every element while holding the read lock.
func (s *ThreadSafeSet[T]) Iterate(f func(T)) {
	s.l.RLock()
	defer s.l.RUnlock()
	for v := range s.m {
		f(v)
	}
}
