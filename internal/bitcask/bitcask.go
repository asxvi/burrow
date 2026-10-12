package bitcask

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// file backed DB using bitcask in memory keymap for file lookups and file for persistence
type DB struct {
	mu     sync.RWMutex
	dir    string
	active *os.File
	offset int64
	keydir map[string]FileEntry
}

// opens (or creates) the database in dir and rebuilds the keydir from its data file
func Open(dir string) (*DB, error) {
	// file handling
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	path := filepath.Join(dir, "00000.data")
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}

	// rebuild keydir

	return &DB{mu: sync.RWMutex{}, dir: dir, active: f, offset: 0, keydir: nil}, nil
}

// flushes and closes the data file.
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	return nil
}

// // read every record in f from start to rebuild the keydir
// // returns offset where next record should be written to
// func (db *DB) replay(f *os.File) (int64, error) {
// 	r := bufio.NewReader(f)			// read page at time
// 	var offset int64

// 	header := make([]byte, headerSize)

// 	for {

// 	}
// }
