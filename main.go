package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
)

//go:generate go run github.com/google/wire/cmd/wire
func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	schedulers := InitializeSchedulers(ctx)
	schedulers.Run(ctx)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	schedulers.Stop(ctx)
	cancel()

	log.Println("Shutting down...")
}
