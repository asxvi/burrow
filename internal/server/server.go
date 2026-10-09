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

	rd := resp.NewReader(conn)
	wd := resp.NewWriter(conn)
	
	for {
	// parse RESP request	
		parts, err := rd.ReadCommand()
		if err != nil {
			if !errors.Is(err, io.EOF) {
				log.Printf("read %s: %v", conn.RemoteAddr(), err)
			}
			return
		}
		
		// get, build and send RESP response
		reply := srv.dispatch(parts)
		if err := wd.WriteReply(reply); err != nil {
			return
		}
		wd.Flush()		// send actual response
	}
}

// parse input and dispatch
func (srv *Server) dispatch(parts []string) resp.Reply {
	switch strings.ToUpper(parts[0]) {
	case "GET":
		if len(parts) != 2 {
			return resp.Reply{Kind: resp.Error, Str: "ERR wrong number of arguments for GET. Usage: `GET key`"}
		}
		val, ok := srv.store.Get(parts[1])
		if !ok {
			return resp.Reply{Kind: resp.Null}
		}
		return resp.Reply{Kind: resp.Bulk, Str: val}
	case "SET":
		if len(parts) != 3 {
			return resp.Reply{Kind: resp.Error, Str: "ERR wrong number of arguments for SET. Usage: `SET key val`"}
		}
		srv.store.Set(parts[1], parts[2])
		return resp.Reply{Kind: resp.Simple, Str: "OK"}
	case "DEL":
		if len(parts) < 2 {
			return resp.Reply{Kind: resp.Error, Str: "ERR wrong number of arguments for DEL. Usage: `DEL key (<key2...keyN>)`"}
		}
		n := srv.store.Del(parts[1:]...)
		return resp.Reply{Kind: resp.Integer, Int: n}		// NULL if no key existed.
	default:
		// return fmt.Sprintf("ERR unknown command %q", parts[0])
		return resp.Reply{Kind: resp.Error, Str: fmt.Sprintf("ERR unknown command %q", parts[0])}
	}
}
