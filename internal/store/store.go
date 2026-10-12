package store

import (
	"hash/maphash"
	"sync"
)

const nShards = 16

// one slice of the keyspace with its own lock.
type shard struct {
	mu   sync.Mutex
	data map[string]string
}

// in memory key/value store. safe for concurrent use.
type Store struct {
	seed   maphash.Seed
	shards [nShards]shard
}

// returns an empty Store.
func New() *Store {
	s := &Store{seed: maphash.MakeSeed()}
	for i := range s.shards {
		s.shards[i].data = make(map[string]string)
	}
	return s
}

// index of the shard that owns key.
func (s *Store) index(key string) int {
	return int(maphash.String(s.seed, key) % nShards)
}

// returns the value for key, and false if the key is missing.
func (s *Store) Get(key string) (string, bool) {
	sh := &s.shards[s.index(key)]
	sh.mu.Lock()
	defer sh.mu.Unlock()

	val, ok := sh.data[key]
	return val, ok
}

// stores val under key, overwriting any previous value.
func (s *Store) Set(key, val string) {
	sh := &s.shards[s.index(key)]
	sh.mu.Lock()
	defer sh.mu.Unlock()

	sh.data[key] = val
}

// removes keys and returns how many existed. atomic across shards.
func (s *Store) Del(keys ...string) int {
	// lock every involved shard in index order, so two DELs can never deadlock
	var involved [nShards]bool
	for _, key := range keys {
		involved[s.index(key)] = true
	}
	for i := range involved {
		if involved[i] {
			s.shards[i].mu.Lock()
		}
	}
	defer func() {
		for i := range involved {
			if involved[i] {
				s.shards[i].mu.Unlock()
			}
		}
	}()

	n := 0
	for _, key := range keys {
		sh := &s.shards[s.index(key)]
		if _, ok := sh.data[key]; ok {
			delete(sh.data, key)
			n++
		}
	}
	return n
}
