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
	wg.Wait()
}

// multi key DELs in opposite orders: hangs if shards are locked in key order instead of index order.
func TestConcurrentMultiDel(t *testing.T) {
	s := New()
	var wg sync.WaitGroup

	for i := range 1000 {
		a, b := strconv.Itoa(i), strconv.Itoa(i+1)
		wg.Go(func() { s.Set(a, "x"); s.Del(a, b) })
		wg.Go(func() { s.Set(b, "x"); s.Del(b, a) })
	}
	wg.Wait()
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
