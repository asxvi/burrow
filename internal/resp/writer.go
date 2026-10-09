package resp

import (
	"bufio"
	"io"
)

type Writer struct {
	bw *bufio.Writer
}

func NewWriter(w io.Writer) (*Writer) {
	return &Writer{bw : bufio.NewWriter(w)}
}

/*
cases: 
example
127.0.0.1:6379> set a b
OK
127.0.0.1:6379> get a
"b"
127.0.0.1:6379> set a c
OK
127.0.0.1:6379> get a
"c"
127.0.0.1:6379> get b
(nil)
127.0.0.1:6379> s
(error) ERR unknown command 's'
127.0.0.1:6379> 
*/