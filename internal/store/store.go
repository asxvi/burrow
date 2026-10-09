package store

import (
	"sync"
)

// in memory key/value store. safe for concurrent use.
type Store struct {
	mu   sync.Mutex
	data map[string]string
}

// returns an empty Store.
func New() *Store {
	return &Store{data: make(map[string]string)}
}

// returns the value for key, and false if the key is missing.
func (s *Store) Get(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	val, ok := s.data[key]
	return val, ok
}

// stores val under key, overwriting any previous value.
func (s *Store) Set(key, val string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[key] = val
}

// removes key and reports whether it existed.
func (s *Store) Del(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.data[key]; ok {
		delete(s.data, key)
		return true
	}
	return false
}
