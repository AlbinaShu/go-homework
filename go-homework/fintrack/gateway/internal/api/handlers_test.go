package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ledger "go-homework/fintrack/gateway/internal/client"
)

type mockService struct {
	ledger.LedgerService
	err error
}

func (s *mockService) AddTransaction(ctx context.Context, tx ledger.Transaction) (ledger.Transaction, error) {
	tx.ID = 1
	return tx, s.err
}

func (s *mockService) SetBudget(ctx context.Context, b ledger.Budget) error {
	return s.err
}

func TestTransactionsHandler(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		err    error
		status int
	}{
		{
			"valid transaction",
			`{"amount":100,"category":"Food","date":"2026-12-10"}`,
			nil,
			http.StatusCreated,
		},
		{
			"invalid amount",
			`{"amount":-100,"category":"Food","date":"2026-12-10"}`,
			nil,
			http.StatusBadRequest,
		},
		{
			"invalid JSON",
			`{`,
			nil,
			http.StatusBadRequest,
		},
		{
			"budget exceeded",
			`{"amount":6000,"category":"Food","date":"2026-12-10"}`,
			ledger.ErrBudgetExceeded,
			http.StatusConflict,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(&mockService{err: tt.err})

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/transactions",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()
			handler.TransactionsHandler(rec, req)

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}

func TestBudgetsHandler(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
	}{
		{"valid", `{"category":"Food","limit":5000}`, http.StatusCreated},
		{"negative limit", `{"category":"Food","limit":-100}`, http.StatusBadRequest},
		{"empty category", `{"category":"","limit":5000}`, http.StatusBadRequest},
		{"invalid JSON", `{`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(&mockService{})

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/budgets",
				strings.NewReader(tt.body),
			)

			rec := httptest.NewRecorder()
			handler.BudgetsHandler(rec, req)

			if rec.Code != tt.status {
				t.Errorf("status = %d, want %d", rec.Code, tt.status)
			}
		})
	}
}
