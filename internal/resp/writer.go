package resp

import (
	"bufio"
	"fmt"
	"io"
)

type Writer struct {
	bw *bufio.Writer
}

/*
response cases:
SET = +OK\r\n
GET = $<length>\r\<data>\r\n
GET(missing key) = $-1\r\n
DEL = :<num_deleted>\r\n
ERR = -ERR unknown command '<uknown-comand>'\r\n
*/

type Kind int

const (
	Simple  Kind = iota // +OK
	Error               // -ERR
	Integer             // :1
	Bulk                // $5 hello
	Null                // $-1
)

// our RESP response
type Reply struct {
	Kind Kind
	Str  string // used by Simple, Bulk, Error
	Int  int    // used by Integer
}

func NewWriter(w io.Writer) *Writer {
	return &Writer{bw: bufio.NewWriter(w)}
}

// encodes r as RESP into the buffer. call Flush to send.
func (w *Writer) WriteReply(r Reply) error {
	var err error
	switch r.Kind {
	case Simple:
		_, err = fmt.Fprintf(w.bw, "+%s\r\n", r.Str)
	case Error:
		_, err = fmt.Fprintf(w.bw, "-%s\r\n", r.Str)
	case Integer:
		_, err = fmt.Fprintf(w.bw, ":%d\r\n", r.Int)
	case Bulk:
		_, err = fmt.Fprintf(w.bw, "$%d\r\n%s\r\n", len(r.Str), r.Str)
	case Null:
		_, err = w.bw.WriteString("$-1\r\n")
	default:
		err = fmt.Errorf("unknown reply kind %d", r.Kind)
	}
	return err
}

// sends buffered replies to the client.
func (w *Writer) Flush() error {
	return w.bw.Flush()
}
