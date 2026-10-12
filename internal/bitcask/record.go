package bitcask

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
)

var errCorrupt = errors.New("bitcask: corrupt record")

var crcTable = crc32.MakeTable(crc32.Castagnoli) // CRC32C, hardware accelerated
const headerSize = 4 + 4 + 1 + 4 + 4             // crc + tstamp + flags + ksz + vsz = 17 bytes
const flagTombstone = 1

// Whats actually stored on disk in this order
// [crc][ts][keysize][valsize][key][val]
type Record struct {
	Tstamp    uint32
	Tombstone bool
	Key       string
	Value     string
}

// keydir value entry
type FileEntry struct {
	Id     int
	Sz     int
	Offset int
	Tstamp uint32
}

// converts r to its on disk bytes: [crc][tstamp][flags][ksz][vsz][key][value]
func encode(r Record) []byte {
	buf := make([]byte, headerSize+len(r.Key)+len(r.Value))

	// metadata
	binary.LittleEndian.PutUint32(buf[4:8], r.Tstamp)
	if r.Tombstone {
		buf[8] = flagTombstone
	}
	binary.LittleEndian.PutUint32(buf[9:13], uint32(len(r.Key)))
	binary.LittleEndian.PutUint32(buf[13:17], uint32(len(r.Value)))

	// write data
	copy(buf[headerSize:], r.Key)
	copy(buf[headerSize+len(r.Key):], r.Value)

	// crc ensure completion
	binary.LittleEndian.PutUint32(buf[0:4], crc32.Checksum(buf[4:], crcTable))
	return buf
}

// converts on disk bytes back to a Record, rejecting torn or corrupt data.
func decode(buf []byte) (Record, error) {
	// handle invalid data
	if len(buf) < headerSize {
		return Record{}, errCorrupt
	}
	keylen := int(binary.LittleEndian.Uint32(buf[9:13]))
	vallen := int(binary.LittleEndian.Uint32(buf[13:17]))
	if len(buf) != headerSize+keylen+vallen {
		return Record{}, errCorrupt
	}

	// ensure crc is valid
	stored := binary.LittleEndian.Uint32(buf[0:4])
	actual := crc32.Checksum(buf[4:], crcTable)
	if stored != actual {
		return Record{}, errCorrupt
	}

	keyEnd := headerSize + keylen
	return Record{
		Tstamp:    binary.LittleEndian.Uint32(buf[4:8]),
		Tombstone: buf[8]&flagTombstone != 0,
		Key:       string(buf[headerSize:keyEnd]),
		Value:     string(buf[keyEnd:]),
	}, nil
}
