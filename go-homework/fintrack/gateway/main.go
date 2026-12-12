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

	"go-homework/fintrack/gateway/internal/api"
	"go-homework/fintrack/gateway/internal/client"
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

	authAddr := os.Getenv("AUTH_ADDR")
	if authAddr == "" {
		authAddr = "localhost:50052"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 bytes")
	}

	authClient, err := client.NewAuthClient(authAddr)
	if err != nil {
		log.Fatal(err)
	}
	defer authClient.Close()

	authHandlers := api.NewAuthHandler(authClient)

	mux := http.NewServeMux()
	mux.HandleFunc("/openapi.json", api.OpenAPIHandler)
	mux.HandleFunc("/swagger", api.SwaggerHandler)
	mux.HandleFunc("/api/auth/register", authHandlers.Register)
	mux.HandleFunc("/api/auth/login", authHandlers.Login)

	mux.HandleFunc("/ping", api.PingHandler)
	mux.HandleFunc("/ready", api.ReadyHandler(svc))
	mux.HandleFunc("/api/transactions", handlers.TransactionsHandler)
	mux.HandleFunc("/api/transactions/export", handlers.ExportCSVHandler)
	mux.HandleFunc("/api/transactions/import", handlers.ImportCSVHandler)
	mux.HandleFunc("/api/transactions/bulk", handlers.BulkTransactionsHandler)
	mux.HandleFunc("/api/budgets", handlers.BudgetsHandler)
	mux.HandleFunc("/api/reports/summary", handlers.ReportSummaryHandler)
	mux.HandleFunc("/api/reports/details", handlers.ReportDetailsHandler)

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
		Handler:           api.AuthRateLimit(api.JWTMiddleware(handler, jwtSecret)),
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
