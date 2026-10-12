package bitcask

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// keydir value entry
type FileEntry struct {
	FileId     int
	ValSz     int
	ValPos int
	Tstamp uint32
}

// file backed DB using bitcask in memory keymap for file lookups and file for persistence
type DB struct {
	mu     sync.RWMutex
	dir    string
	activeFile *os.File
	files map[int]*os.File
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

	// TODO rebuild keydir

	return &DB{mu: sync.RWMutex{}, dir: dir, activeFile: f, offset: 0, keydir: make(map[string]FileEntry)}, nil
}

// flushes and closes the data file.
func (db *DB) Close() error {
	db.mu.Lock()
	defer db.mu.Unlock()

	// what is flushing. what is there to flush..?
	return nil
}

// read every record in f from start to rebuild the keydir
// returns offset where next record should be written to
func (db *DB) replay(f *os.File) (int64, error) {
	// r := bufio.NewReader(f)			// read page at time
	// var offset int64

	// header := make([]byte, headerSize)

	// for {

	// }
	return 0, nil
}


// merge immutable files already stored in memory. Compressesion is possible 
// bc all non active files are immutable and safe to rewrite into new file
func (db *DB) merge() error {
	return nil
}

// get Record from disk
func (db *DB) Get(key string) (string, bool, error) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	
	e, ok := db.keydir[key]
	if !ok {
		return "", false, nil
	}
	
	buf := make([]byte, e.ValSz)
	if _, err := db.activeFile.ReadAt(buf, int64(e.ValPos)); err != nil {
		return "", false, fmt.Errorf("read %q: %w", key, err)
	}
	
	return string(buf), true, nil
}

// set Record into disk
func (db *DB) Set(key, val string) (error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	rec := Record{Tstamp: uint32(time.Now().Unix()), Key: key, Value: val}
	buf := encode(rec)

	if _, err := db.activeFile.Write(buf); err != nil {
		return fmt.Errorf("append %q: %w", key, err) 
	}
	
	db.keydir[key] = FileEntry{
		FileId: 0,
		ValSz: len(val),
		ValPos: int(db.offset) + headerSize + len(key),
		Tstamp: rec.Tstamp,
	}
	db.offset += int64(len(buf))
	return nil
}

// delete Records from disk (tombstone)
func (db *DB) Del(keys ...string) (int, error) {
	db.mu.Lock()
	defer db.mu.Unlock()
	
	
	now := uint32(time.Now().Unix())
	var buf []byte
	var gone []string
	for _, key := range keys {
		if _, ok := db.keydir[key]; !ok {
			continue // missing, skip
		}
		buf = append(buf, encode(Record{Tstamp: now, Tombstone: true, Key: key})...)
		gone = append(gone, key)
	}

	if len(gone) == 0 {
		return 0, nil
	}
	if _, err := db.activeFile.Write(buf); err != nil { // batch all tombstones in one write
		return 0, fmt.Errorf("del: %w", err)
	}
	for _, key := range gone {
		delete(db.keydir, key)
	}
	db.offset += int64(len(buf))
	return len(gone), nil
}
