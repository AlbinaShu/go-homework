package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthRateLimit(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	handler := AuthRateLimit(next)

	for i := 0; i < 31; i++ {
		req := httptest.NewRequest(
			http.MethodPost, "/api/auth/login", nil,
		)

		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		want := http.StatusOK

		if i == 30 {
			want = http.StatusTooManyRequests
		}

		if rec.Code != want {
			t.Fatalf("request %d: got %d, want %d", i, rec.Code, want)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatal("health endpoint must not be rate limited")
	}
}
