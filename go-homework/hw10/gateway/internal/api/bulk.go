package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"go-homework/hw10/ledger"
)

func (h *Handler) BulkTransactionsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	workers := 4

	if value := r.URL.Query().Get("workers"); value != "" {
		parsed, err := strconv.Atoi(value)

		if err != nil || parsed < 1 || parsed > 32 {
			writeError(
				w,
				http.StatusBadRequest,
				"workers must be between 1 and 32",
			)
			return
		}

		workers = parsed
	}

	var requests []CreateTransactionRequest

	if err := json.NewDecoder(r.Body).Decode(&requests); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if requests == nil {
		writeError(w, http.StatusBadRequest, "expected JSON array")
		return
	}

	transactions := make([]ledger.Transaction, 0, len(requests))

	for _, request := range requests {
		transactions = append(
			transactions,
			requestToTransaction(request),
		)
	}

	result, err := h.service.BulkImport(
		r.Context(),
		transactions,
		workers,
	)

	if handleContextError(w, r, err) {
		return
	}

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, result)
}
