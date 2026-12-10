package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"go-homework/hw10/ledger"
)

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

type Handler struct {
	service ledger.LedgerService
}

func NewHandler(service ledger.LedgerService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) TransactionsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createTransaction(w, r)
	case http.MethodGet:
		h.listTransactions(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) createTransaction(w http.ResponseWriter, r *http.Request) {
	var req CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	tx := requestToTransaction(req)
	if err := tx.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	created, err := h.service.AddTransaction(r.Context(), tx)
	if err != nil {
		if handleContextError(w, r, err) {
			return
		}
		if errors.Is(err, ledger.ErrBudgetExceeded) {
			writeError(w, http.StatusConflict, "budget exceeded")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, transactionToResponse(created))
}

func (h *Handler) listTransactions(w http.ResponseWriter, r *http.Request) {
	transactions, err := h.service.ListTransactions(r.Context())
	if err != nil {
		if handleContextError(w, r, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]TransactionResponse, 0, len(transactions))
	for _, tx := range transactions {
		response = append(response, transactionToResponse(tx))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) BudgetsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.createBudget(w, r)
	case http.MethodGet:
		h.listBudgets(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func (h *Handler) createBudget(w http.ResponseWriter, r *http.Request) {
	var req CreateBudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	budget := requestToBudget(req)
	if err := budget.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.service.SetBudget(r.Context(), budget); err != nil {
		if handleContextError(w, r, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, budgetToResponse(budget))
}

func (h *Handler) listBudgets(w http.ResponseWriter, r *http.Request) {
	budgets, err := h.service.ListBudgets(r.Context())
	if err != nil {
		if handleContextError(w, r, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	response := make([]BudgetResponse, 0, len(budgets))
	for _, budget := range budgets {
		response = append(response, budgetToResponse(budget))
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) ReportSummaryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	from := r.URL.Query().Get("from")
	to := r.URL.Query().Get("to")
	if from == "" || to == "" {
		writeError(w, http.StatusBadRequest, "from and to are required")
		return
	}

	fromDate, fromErr := time.Parse("2006-01-02", from)
	toDate, toErr := time.Parse("2006-01-02", to)

	if fromErr != nil || toErr != nil || fromDate.After(toDate) {
		writeError(w, http.StatusBadRequest, "invalid date range")
		return
	}

	report, err := h.service.GetReportSummary(r.Context(), from, to)

	if err != nil {
		if handleContextError(w, r, err) {
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if handleContextError(w, r, nil) {
		return
	}

	result := make(map[string]float64)

	for _, item := range report.Items {
		result[item.Category] = item.Total
	}

	writeJSON(w, http.StatusOK, result)

}

func handleContextError(w http.ResponseWriter, r *http.Request, err error) bool {
	if r.Context().Err() != nil ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) {

		writeError(w, http.StatusGatewayTimeout, "request timeout")
		return true
	}

	return false
}
