package main

import (
	"burrow/internal/server"
	"burrow/internal/store"
	"context"
	"log"
	"os/signal"
	"syscall"
)

// wires the store into the server and starts listening.
func main() {
	
	// wait for signal
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT)
	defer stop()
	
	srv := server.New(store.New())

	// go routine blocks on SIGNINT
	go func() {
		<-ctx.Done()
		srv.Close()
	} ()
	
	log.Println("listening on :6380")
	if err := srv.ListenAndServe(":6380"); err != nil {
		log.Fatal(err)
	}

	log.Println("shutting down")
}