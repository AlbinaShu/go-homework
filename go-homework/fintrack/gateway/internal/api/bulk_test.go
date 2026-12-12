package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ledger "go-homework/fintrack/gateway/internal/client"
)

type bulkMockService struct {
	ledger.LedgerService
	workers int
	timeout bool
}

func (s *bulkMockService) BulkImport(
	ctx context.Context,
	transactions []ledger.Transaction,
	workers int,
) (ledger.BulkResult, error) {
	s.workers = workers

	if s.timeout {
		<-ctx.Done()
		return ledger.BulkResult{}, ctx.Err()
	}

	return ledger.BulkResult{
		Accepted: 1,
		Rejected: 1,
		Errors: []ledger.BulkError{
			{Index: 1, Error: "budget exceeded"},
		},
	}, nil
}

func TestBulkTransactionsHandler(t *testing.T) {
	cases := []struct {
		name    string
		query   string
		body    string
		status  int
		workers int
	}{
		{"default_workers", "", "[]", 200, 4},
		{"custom_workers", "?workers=8", "[]", 200, 8},
		{"invalid_workers", "?workers=0", "[]", 400, 0},
		{"too_many_workers", "?workers=33", "[]", 400, 0},
		{"invalid_json", "", "{", 400, 0},
		{"null_body", "", "null", 400, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := &bulkMockService{}
			handler := NewHandler(svc)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/transactions/bulk"+tc.query,
				strings.NewReader(tc.body),
			)

			recorder := httptest.NewRecorder()
			handler.BulkTransactionsHandler(recorder, req)

			if recorder.Code != tc.status {
				t.Fatalf("expected %d, got %d",
					tc.status, recorder.Code)
			}

			if svc.workers != tc.workers {
				t.Fatalf("unexpected workers: %d", svc.workers)
			}

			if tc.status == http.StatusOK {
				var result ledger.BulkResult

				if err := json.Unmarshal(
					recorder.Body.Bytes(), &result,
				); err != nil {
					t.Fatal(err)
				}

				if result.Accepted != 1 || result.Rejected != 1 {
					t.Fatalf("unexpected result: %+v", result)
				}
			}
		})
	}
}

func TestBulkHTTPTimeout(t *testing.T) {
	svc := &bulkMockService{timeout: true}
	handler := NewHandler(svc)

	wrapped := TimeoutMiddleware(
		50 * time.Millisecond,
	)(http.HandlerFunc(handler.BulkTransactionsHandler))

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/transactions/bulk",
		strings.NewReader("[]"),
	)

	recorder := httptest.NewRecorder()
	wrapped.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected 504, got %d", recorder.Code)
	}
}
