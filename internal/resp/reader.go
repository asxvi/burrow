package resp

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const (
	maxBulkLen = 512 * 1024 * 1024 // bytes in one bulk string (Redis's proto-max-bulk-len)
	maxArgs    = 1024 * 1024       // elements in one command array
)

type Reader struct {
	br *bufio.Reader
}

func NewReader(r io.Reader) *Reader {
	return &Reader{br: bufio.NewReader(r)}
}

// parse one request: a RESP array of bulk strings, or an inline text command.
func (r *Reader) ReadCommand() ([]string, error) {
	b, err := r.br.Peek(1) // look without consuming
	if err != nil {
		return nil, err
	}
	if b[0] != '*' {
		return r.readInline()
	}

	// parse array header
	n, err := r.readHeader('*', maxArgs)
	if err != nil {
		return nil, err
	}

	parts := make([]string, 0, min(n, 16)) // don't trust n for preallocation incase n is huge. append grows it

	// read prefix, verfiy, read data for each of the n bulk strings ("$<length>\r\n<data>\r\n")
	for i := 0; i < n; i++ {
		size, err := r.readHeader('$', maxBulkLen)
		if err != nil {
			return nil, fmt.Errorf("bulk string %d: %w", i, err)
		}
		buf := make([]byte, size+2) // data + "\r\n"
		if _, err := io.ReadFull(r.br, buf); err != nil {
			return nil, fmt.Errorf("bulk string %d: %w", i, err)
		}
		if buf[size] != '\r' || buf[size+1] != '\n' {
			return nil, fmt.Errorf("bulk string %d: missing CRLF", i)
		}
		parts = append(parts, string(buf[:size]))
	}
	return parts, nil
}

// reports how many received bytes are waiting to be parsed.
func (r *Reader) Buffered() int {
	return r.br.Buffered()
}

// reads a plain text command like "SET a b\r\n", as typed into nc or telnet.
func (r *Reader) readInline() ([]string, error) {
	line, err := r.br.ReadSlice('\n') // errors with bufio.ErrBufferFull past 4 KB
	if err != nil {
		return nil, fmt.Errorf("inline command: %w", err)
	}
	return strings.Fields(string(line)), nil
}

// reads "<prefix><int>\r\n" and returns the int, rejecting values outside 0..limit.
func (r *Reader) readHeader(prefix byte, limit int) (int, error) {
	line, err := r.br.ReadString('\n')
	if err != nil {
		return 0, err
	}
	line = strings.TrimSuffix(line, "\r\n")
	if len(line) < 2 || line[0] != prefix {
		return 0, fmt.Errorf("expected %q header, got %q", prefix, line)
	}
	n, err := strconv.Atoi(line[1:])
	if err != nil {
		return 0, fmt.Errorf("bad length %q: %w", line, err)
	}
	if n < 0 || n > limit {
		return 0, fmt.Errorf("length %d out of range", n)
	}
	return n, nil
}
