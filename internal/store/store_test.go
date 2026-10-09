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
