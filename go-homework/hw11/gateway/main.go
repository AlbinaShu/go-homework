package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"go-homework/hw11/gateway/internal/api"
	"go-homework/hw11/ledger"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	svc, closeFn, err := ledger.NewService(ctx)
	if err != nil {
		log.Fatal("Ledger connection error: ", err)
	}
	defer closeFn()

	log.Println("Ledger connected to PostgreSQL and Redis")

	handlers := api.NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("/ping", api.PingHandler)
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

	log.Printf("Request timeout: %s", timeout)
	log.Println("Gateway service started on port 8080")

	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Println("Server error:", err)
	}
}
