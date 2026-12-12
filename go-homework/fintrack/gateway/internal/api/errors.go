package api

import (
	"errors"
	"log"
	"net/http"

	ledger "go-homework/fintrack/gateway/internal/client"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func writeServiceError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	if handleContextError(w, r, err) {
		return
	}

	if errors.Is(err, ledger.ErrBudgetExceeded) {
		writeError(w, http.StatusConflict, "budget exceeded")
		return
	}

	switch status.Code(err) {
	case codes.InvalidArgument:
		writeError(
			w,
			http.StatusBadRequest,
			status.Convert(err).Message(),
		)

	case codes.FailedPrecondition, codes.Aborted:
		writeError(
			w,
			http.StatusConflict,
			status.Convert(err).Message(),
		)

	case codes.DeadlineExceeded, codes.Canceled:
		writeError(
			w,
			http.StatusGatewayTimeout,
			"request timeout",
		)

	default:
		log.Printf("Ledger request error: %v", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"internal server error",
		)
	}
}
