package bitcask

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

// opens a fresh DB in a temp dir that is removed after the test.
func openTemp(t *testing.T) *DB {
	t.Helper()
	db, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestSetGet(t *testing.T) {
	tests := []struct {
		name, key, val string
	}{
		{"basic", "a", "hello"},
		{"empty value", "empty", ""},
		{"binary", "k\r\n\x00", "\xff\x00\r\n"},
		{"large value", "big", strings.Repeat("x", 1<<20)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openTemp(t)
			if err := db.Set(tt.key, tt.val); err != nil {
				t.Fatalf("set: %v", err)
			}
			got, ok, err := db.Get(tt.key)
			if err != nil || !ok || got != tt.val {
				t.Errorf("get %q = len %d, %v, %v; want len %d, true, nil", tt.key, len(got), ok, err, len(tt.val))
			}
		})
	}
}

// many keys in one file: catches wrong offsets, since a bad position reads a neighbors bytes.
func TestSetGetMany(t *testing.T) {
	db := openTemp(t)
	for i := range 100 {
		if err := db.Set("key"+strconv.Itoa(i), "val"+strconv.Itoa(i)); err != nil {
			t.Fatalf("set %d: %v", i, err)
		}
	}
	for i := range 100 {
		want := "val" + strconv.Itoa(i)
		if got, ok, err := db.Get("key" + strconv.Itoa(i)); err != nil || !ok || got != want {
			t.Errorf("key%d = %q, %v, %v; want %q", i, got, ok, err, want)
		}
	}
}

func TestOverwrite(t *testing.T) {
	db := openTemp(t)
	db.Set("a", "first")
	db.Set("a", "second")
	if got, _, _ := db.Get("a"); got != "second" {
		t.Errorf("get = %q, want %q", got, "second")
	}
}

func TestGetMissing(t *testing.T) {
	db := openTemp(t)
	got, ok, err := db.Get("naur")
	if err != nil || ok || got != "" {
		t.Errorf("get = %q, %v, %v; want \"\", false, nil", got, ok, err)
	}
}

func TestDel(t *testing.T) {
	db := openTemp(t)
	db.Set("a", "1")
	db.Set("b", "2")
	db.Set("c", "3")

	// missing key in the middle must not stop the others
	n, err := db.Del("a", "missing", "b")
	if err != nil || n != 2 {
		t.Fatalf("del = %d, %v; want 2, nil", n, err)
	}
	for _, k := range []string{"a", "b"} {
		if _, ok, _ := db.Get(k); ok {
			t.Errorf("%s still present after del", k)
		}
	}
	if got, ok, _ := db.Get("c"); !ok || got != "3" {
		t.Errorf("c = %q, %v; want untouched", got, ok)
	}
	if n, _ := db.Del("a"); n != 0 {
		t.Errorf("second del = %d, want 0", n)
	}
}

// writes after a delete must still land at the right offsets.
func TestSetAfterDel(t *testing.T) {
	db := openTemp(t)
	db.Set("a", "1")
	db.Del("a")
	db.Set("b", "2")
	db.Set("a", "again")
	for k, want := range map[string]string{"a": "again", "b": "2"} {
		if got, ok, err := db.Get(k); err != nil || !ok || got != want {
			t.Errorf("%s = %q, %v, %v; want %q", k, got, ok, err, want)
		}
	}
}

// run with -race: concurrent set/get/del must not race on keydir or offset.
func TestConcurrent(t *testing.T) {
	db := openTemp(t)
	var wg sync.WaitGroup
	for i := range 50 {
		k := strconv.Itoa(i)
		wg.Go(func() {
			db.Set(k, k)
			db.Get(k)
			db.Del(k)
		})
	}
	wg.Wait()
}
