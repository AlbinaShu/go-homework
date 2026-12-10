package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"go-homework/hw8/gateway/internal/api"
	"go-homework/hw8/ledger"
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
	mux.HandleFunc("/api/transactions", handlers.TransactionsHandler)
	mux.HandleFunc("/api/budgets", handlers.BudgetsHandler)
	mux.HandleFunc("/api/reports/summary", handlers.ReportSummaryHandler)

	log.Println("Gateway service started on port 8080")

	if err := http.ListenAndServe(":8080", api.LoggingMiddleware(mux)); err != nil {
		log.Println("Server error:", err)
	}
}
