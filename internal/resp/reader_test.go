package resp

import (
	"strings"
	"testing"
)

func FuzzReader(f *testing.F) {
	// seeds
	f.Add("*2\r\n$3\r\nGET\r\n$1\r\na\r\n")
	f.Add("*3\r\n$3\r\nSET\r\n$1\r\na\r\n$5\r\nhello\r\n")
	f.Add("*1\r\n$4\r\nPING\r\n*1\r\n$4\r\nPING\r\n") // pipelined
	f.Add("*1\r\n$0\r\n\r\n")                         // empty bulk string
	f.Add("*-1\r\n")
	f.Add("*1\r\n$-1\r\n")
	f.Add("*1\r\n$3\r\nab")    // truncated payload
	f.Add("*1\r\n$3\r\nabcXY") // missing CRLF
	f.Add("PING\r\n")          // inline
	f.Add("SET a b\n")         // inline, nc style

	f.Fuzz(func(t *testing.T, input string) {
		r := NewReader(strings.NewReader(input))
		// keep reading. bugs can hide in the second command of a pipeline
		for range 100 {
			if _, err := r.ReadCommand(); err != nil {
				return
			}
		}
	})
}
