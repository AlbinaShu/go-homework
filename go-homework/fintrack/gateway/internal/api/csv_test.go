package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ledger "go-homework/fintrack/gateway/internal/client"
)

type csvMockService struct {
	ledger.LedgerService
	transactions []ledger.Transaction
	workers      int
}

func (s *csvMockService) ListTransactions(
	ctx context.Context,
) ([]ledger.Transaction, error) {
	return s.transactions, nil
}

func (s *csvMockService) BulkImport(
	ctx context.Context,
	transactions []ledger.Transaction,
	workers int,
) (ledger.BulkResult, error) {
	s.transactions = transactions
	s.workers = workers

	return ledger.BulkResult{
		Accepted: int64(len(transactions)),
		Errors:   []ledger.BulkError{},
	}, nil
}

func TestExportCSV(t *testing.T) {
	svc := &csvMockService{
		transactions: []ledger.Transaction{
			{
				Amount:      500,
				Category:    "Food",
				Description: "Lunch",
				Date:        "2026-12-12",
			},
		},
	}

	handler := NewHandler(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/transactions/export", nil)
	rec := httptest.NewRecorder()

	handler.ExportCSVHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rec.Code)
	}

	expected := "amount,category,description,date\n500,Food,Lunch,2026-12-12\n"

	if rec.Body.String() != expected {
		t.Fatalf("unexpected CSV: %s", rec.Body.String())
	}

	if rec.Header().Get("Content-Type") != "text/csv; charset=utf-8" {
		t.Fatal("invalid content type")
	}
}

func TestImportCSV(t *testing.T) {
	svc := &csvMockService{}
	handler := NewHandler(svc)

	body := "amount,category,description,date\n500,Food,Lunch,2026-12-12\n"

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions/import",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()
	handler.ImportCSVHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rec.Code)
	}

	if len(svc.transactions) != 1 {
		t.Fatal("expected one transaction")
	}

	tx := svc.transactions[0]

	if tx.Amount != 500 || tx.Category != "Food" ||
		tx.Description != "Lunch" || tx.Date != "2026-12-12" {
		t.Fatalf("unexpected transaction: %+v", tx)
	}

	if svc.workers != 4 {
		t.Fatalf("unexpected workers: %d", svc.workers)
	}
}

func TestImportCSVInvalid(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "invalid header",
			body: "invalid,header",
		},
		{
			name: "invalid amount",
			body: "amount,category,description,date\nabc,Food,Lunch,2026-12-12",
		},
		{
			name: "empty CSV",
			body: "amount,category,description,date\n",
		},
		{
			name: "invalid row",
			body: "amount,category,description,date\n500,Food",
		},
		{
			name: "NaN amount",
			body: "amount,category,description,date\nNaN,Food,Lunch,2026-12-12",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &csvMockService{}
			handler := NewHandler(svc)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/transactions/import",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()
			handler.ImportCSVHandler(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("unexpected status: %d", rec.Code)
			}

			if len(svc.transactions) != 0 {
				t.Fatal("invalid transactions were imported")
			}
		})
	}
}
