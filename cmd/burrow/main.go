package main

import (
	"burrow/internal/server"
	"burrow/internal/store"
	"context"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof" // registers /debug/pprof/* handlers on the default mux
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT)
	defer stop()

	srv := server.New(store.New())

	// block on SIGNINT
	go func() {
		<-ctx.Done()
		srv.Close()
	}()

	go func() { log.Println(http.ListenAndServe("localhost:6060", nil)) }()

	log.Println("burrow listening on :6380")
	if err := srv.ListenAndServe(":6380"); err != nil {
		log.Fatal(err)
	}
	log.Println("shutting down")
}
