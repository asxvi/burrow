package store

import (
	"strconv"
	"sync"
	"testing"
)

func TestConcurrentAccess(t *testing.T) {
	s := New()
	var wg sync.WaitGroup

	for i := range 100 {
		wg.Go(func() {
			k := strconv.Itoa(i)
			s.Set(k, k)
			s.Get(k)
			s.Del(k)
		})
	}
	wg.Wait()v
}

// all cores writing at once: measures lock contention.
func BenchmarkSet(b *testing.B) {
	s := New()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			s.Set(strconv.Itoa(i%100000), "v")
			i++
		}
	})
}
