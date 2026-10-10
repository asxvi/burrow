package main

import (
	"burrow/internal/server"
	"burrow/internal/store"
	"context"
	"log"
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

	log.Println("burrow listening on :6380")
	if err := srv.ListenAndServe(":6380"); err != nil {
		log.Fatal(err)
	}
	log.Println("shutting down")
}
