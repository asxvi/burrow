package server

import (
	"burrow/internal/resp"
	"burrow/internal/store"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
)

type Engine interface {
	Get(key string) (string, bool, error)
	Set(key, val string) error
	Del(keys ...string) (int, error)
}

// serves the store to TCP clients, one goroutine per connection.
type Server struct {
	store *store.Store
	mu    sync.Mutex   // gaurd ln
	ln    net.Listener // used so Close can stop the accept loop
}

// returns a Server backed by s.
func New(s *store.Store) *Server {
	return &Server{store: s}
}

// listens on addr and blocks, accepting connections until Close is called.
func (srv *Server) ListenAndServe(addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	srv.mu.Lock()
	srv.ln = ln
	srv.mu.Unlock()

	for {
		conn, err := ln.Accept() // conn is just an fd, defer close to handler
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}

			log.Printf("accept %v", err)
			continue
		}

		// handle connection
		go srv.handle(conn)
	}
}

// stops the listener, which makes ListenAndServe return.
func (srv *Server) Close() error {
	srv.mu.Lock()
	defer srv.mu.Unlock()

	if srv.ln == nil {
		return nil
	}
	return srv.ln.Close()
}

// reads commands from one client and writes replies until it disconnects.
func (srv *Server) handle(conn net.Conn) {
	// https://gobyexample.com/tcp-server
	defer conn.Close()

	rd := resp.NewReader(conn)
	wd := resp.NewWriter(conn)

	for {
		// about to wait for input: send all queued replies in one write.
		// while pipelined commands are still buffered, keep batching instead.
		if rd.Buffered() == 0 {
			if err := wd.Flush(); err != nil {
				return
			}
		}

		// parse RESP request
		parts, err := rd.ReadCommand()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("read %s: %v", conn.RemoteAddr(), err)
				wd.WriteReply(resp.Reply{Kind: resp.Error, Str: "ERR Protocol error: " + clean(err.Error())})
				wd.Flush()
			}
			return
		}
		if len(parts) == 0 {
			continue // ignore empty commands
		}
		// get, build and send RESP response
		reply := srv.dispatch(parts)
		if err := wd.WriteReply(reply); err != nil {
			return
		}
	}
}

// parse input and dispatch
func (srv *Server) dispatch(parts []string) resp.Reply {
	switch strings.ToUpper(parts[0]) {
	case "GET":
		if len(parts) != 2 {
			return resp.Reply{Kind: resp.Error, Str: "ERR wrong number of arguments for 'get' command"}
		}
		val, ok := srv.store.Get(parts[1])
		if !ok {
			return resp.Reply{Kind: resp.Null}
		}
		return resp.Reply{Kind: resp.Bulk, Str: val}
	case "SET":
		if len(parts) != 3 {
			return resp.Reply{Kind: resp.Error, Str: "ERR wrong number of arguments for 'set' command"}
		}
		srv.store.Set(parts[1], parts[2])
		return resp.Reply{Kind: resp.Simple, Str: "OK"}
	case "DEL":
		if len(parts) < 2 {
			return resp.Reply{Kind: resp.Error, Str: "ERR wrong number of arguments for 'del' command"}
		}
		n := srv.store.Del(parts[1:]...)
		return resp.Reply{Kind: resp.Integer, Int: n} // 0 if no key existed
	case "PING":
		if len(parts) > 2 {
			return resp.Reply{Kind: resp.Error, Str: "ERR wrong number of arguments for 'ping' command"}
		}
		if len(parts) == 2 {
			return resp.Reply{Kind: resp.Bulk, Str: parts[1]} // PING hello → "hello"
		}
		return resp.Reply{Kind: resp.Simple, Str: "PONG"}
	default:
		return resp.Reply{Kind: resp.Error, Str: unknownCommand(parts)}
	}
}

// builds Redis's(redii) message: ERR unknown command 'FOO', with args beginning with: 'a' 'b'
func unknownCommand(parts []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ERR unknown command '%s', with args beginning with: ", clean(parts[0]))
	for _, arg := range parts[1:] {
		if b.Len() > 256 { // a huge command shouldn't make a huge error
			break
		}
		fmt.Fprintf(&b, "'%s' ", clean(arg))
	}
	return b.String()
}

// makes client text safe for a simple string reply: no CR/LF, at most 128 bytes.
func clean(s string) string {
	s = strings.NewReplacer("\r", " ", "\n", " ").Replace(s)
	if len(s) > 128 {
		s = s[:128]
	}
	return s
}
