package bitcask

// import (
// 	"errors"
// 	"strings"
// 	"testing"
// )

// func TestDBstore(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		rec  Record
// 	}{
// 		{"basic", Record{Tstamp: 1, Key: "a", Value: "hello"}},
// 		{"empty value", Record{Tstamp: 2, Key: "a", Value: ""}},
// 		{"tombstone", Record{Tstamp: 3, Tombstone: true, Key: "a"}},
// 		{"binary data", Record{Key: "k\r\n\x00", Value: "\xff\x00\r\n"}},
// 		{"large value", Record{Key: "big", Value: strings.Repeat("x", 1<<20)}},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			got, err := decode(encode(tt.rec))
// 			if err != nil {
// 				t.Fatalf("decode: %v", err)
// 			}
// 			if got != tt.rec {
// 				t.Errorf("got %+v, want %+v", got, tt.rec)
// 			}
// 		})
// 	}
// }

// func TestDecodeCorrupt(t *testing.T) {
// 	good := encode(Record{Key: "a", Value: "hello"})

// 	flipped := append([]byte{}, good...) // copy so we dont modify good
// 	flipped[len(flipped)-1] ^= 0xff      // flip the last byte of the value

// 	tests := []struct {
// 		name string
// 		buf  []byte
// 	}{
// 		{"flipped byte", flipped},
// 		{"torn: half record", good[:len(good)/2]},
// 		{"torn: header only", good[:headerSize]},
// 		{"too short for header", good[:5]},
// 		{"empty", nil},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			if _, err := decode(tt.buf); !errors.Is(err, errCorrupt) {
// 				t.Errorf("got %v, want errCorrupt", err)
// 			}
// 		})
// 	}
// }
