package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-homework/hw11/ledger"
)

func main() {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	_, closeFn, err := ledger.NewService(ctx)
	cancel()

	if err != nil {
		log.Fatal("Ledger connection error: ", err)
	}

	defer closeFn()

	log.Println("Ledger connected to PostgreSQL and Redis")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	log.Println("Ledger service started")

	<-stop

	log.Println("Ledger service stopped")
}
