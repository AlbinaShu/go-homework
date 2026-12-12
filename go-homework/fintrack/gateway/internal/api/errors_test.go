package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestWriteServiceError(t *testing.T) {
	tests := []struct {
		name string
		code codes.Code
		want int
	}{
		{
			"invalid argument",
			codes.InvalidArgument,
			http.StatusBadRequest,
		},
		{
			"budget exceeded",
			codes.FailedPrecondition,
			http.StatusConflict,
		},
		{
			"aborted",
			codes.Aborted,
			http.StatusConflict,
		},
		{
			"deadline exceeded",
			codes.DeadlineExceeded,
			http.StatusGatewayTimeout,
		},
		{
			"canceled",
			codes.Canceled,
			http.StatusGatewayTimeout,
		},
		{
			"internal error",
			codes.Internal,
			http.StatusInternalServerError,
		},
		{
			"ledger unavailable",
			codes.Unavailable,
			http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodGet,
				"/api/transactions",
				nil,
			)

			rec := httptest.NewRecorder()

			err := status.Error(tt.code, tt.name)

			writeServiceError(rec, req, err)

			if rec.Code != tt.want {
				t.Errorf(
					"expected %d, got %d",
					tt.want,
					rec.Code,
				)
			}
		})
	}
}
