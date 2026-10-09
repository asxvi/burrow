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

// "bufio"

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

			//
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

	// parse request	
	rd := resp.NewReader(conn)
	for {
		parts, err := rd.ReadCommand()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("read %s: %v", conn.RemoteAddr(), err)
			}
			return
		}
		
		fmt.Println(parts)
		// dispatch + write reply
		response := srv.dispatch(parts)
		fmt.Println(response)
	}
}

// parse input and dispatch
func (srv *Server) dispatch(parts []string) string {
	switch strings.ToUpper(parts[0]) {
	case "GET":
		if len(parts) != 2 {
			return "ERR usage: GET key"
		}
		val, ok := srv.store.Get(parts[1])
		if !ok {
			return "(nil)"
		}
		return val
	case "SET":
		if len(parts) != 3 {
			return "ERR usage: SET key value"
		}
		srv.store.Set(parts[1], parts[2])
		return "OK"
	case "DEL":
		if len(parts) != 2 {
			return "ERR usage: DEL key"
		}
		if srv.store.Del(parts[1]) {
			return "1"
		}
		return "0"
	default:
		return fmt.Sprintf("ERR unknown command %q", parts[0])
	}
}
