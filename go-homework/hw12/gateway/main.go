package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-homework/hw12/gateway/internal/api"
	"go-homework/hw12/gateway/internal/client"
)

func main() {
	addr := os.Getenv("LEDGER_ADDR")

	if addr == "" {
		addr = "localhost:50051"
	}

	port := os.Getenv("GATEWAY_PORT")

	if port == "" {
		port = "8080"
	}

	svc, err := client.New(addr)
	if err != nil {
		log.Fatal("Ledger client error: ", err)
	}

	defer svc.Close()

	log.Printf("Ledger gRPC address: %s", addr)

	handlers := api.NewHandler(svc)

	mux := http.NewServeMux()

	mux.HandleFunc("/ping", api.PingHandler)
	mux.HandleFunc("/ready", api.ReadyHandler(svc))
	mux.HandleFunc("/api/transactions", handlers.TransactionsHandler)
	mux.HandleFunc("/api/transactions/bulk", handlers.BulkTransactionsHandler)
	mux.HandleFunc("/api/budgets", handlers.BudgetsHandler)
	mux.HandleFunc("/api/reports/summary", handlers.ReportSummaryHandler)

	timeout := 2 * time.Second

	if value := os.Getenv("REQUEST_TIMEOUT"); value != "" {
		parsed, err := time.ParseDuration(value)

		if err != nil || parsed <= 0 {
			log.Fatal("Invalid REQUEST_TIMEOUT")
		}

		timeout = parsed
	}

	handler := api.LoggingMiddleware(
		api.TimeoutMiddleware(timeout)(mux),
	)

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	serverErrors := make(chan error, 1)

	go func() {
		log.Printf("Request timeout: %s", timeout)
		log.Printf("Gateway started on port %s", port)

		serverErrors <- server.ListenAndServe()
	}()

	select {
	case sig := <-stop:
		log.Printf("Received signal: %s", sig)

	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server error: %v", err)
		}
	}

	log.Println("Gateway graceful shutdown started")

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Shutdown error: %v", err)
		server.Close()
	}

	log.Println("Gateway service stopped")
}
