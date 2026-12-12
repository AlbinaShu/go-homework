package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	ledger "go-homework/fintrack/gateway/internal/client"
)

type slowReportService struct {
	ledger.LedgerService
}

func (s *slowReportService) GetReportSummary(
	ctx context.Context, from, to string,
) (ledger.ReportSummary, error) {
	<-ctx.Done()
	return ledger.ReportSummary{}, ctx.Err()
}

func TestReportHTTPTimeout(t *testing.T) {
	handler := NewHandler(&slowReportService{})

	wrapped := TimeoutMiddleware(
		50 * time.Millisecond,
	)(http.HandlerFunc(handler.ReportSummaryHandler))

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/reports/summary?from=2026-12-01&to=2026-12-31",
		nil,
	)

	recorder := httptest.NewRecorder()
	wrapped.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusGatewayTimeout {
		t.Fatalf("expected 504, got %d", recorder.Code)
	}

	if !strings.Contains(recorder.Body.String(), "request timeout") {
		t.Fatalf("unexpected response: %s", recorder.Body.String())
	}
}

func TestReportHTTPInvalidPeriod(t *testing.T) {
	handler := NewHandler(&slowReportService{})

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/reports/summary?from=2026-12-31&to=2026-12-01",
		nil,
	)

	recorder := httptest.NewRecorder()
	handler.ReportSummaryHandler(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", recorder.Code)
	}
}
