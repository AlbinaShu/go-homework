package api

import (
	"context"
	"net/http"
)

type ReadinessChecker interface {
	Ready(context.Context) error
}

func ReadyHandler(checker ReadinessChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeError(
				w,
				http.StatusMethodNotAllowed,
				"method not allowed",
			)
			return
		}

		if err := checker.Ready(r.Context()); err != nil {
			writeError(
				w,
				http.StatusServiceUnavailable,
				"ledger is not ready",
			)
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{
			"status": "ready",
		})
	}
}
