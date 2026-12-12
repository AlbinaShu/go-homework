package api

import (
	"bytes"
	"encoding/csv"
	"io"
	"math"
	"net/http"
	"strconv"

	ledger "go-homework/fintrack/gateway/internal/client"
)

func (h *Handler) ExportCSVHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	transactions, err := h.service.ListTransactions(r.Context())
	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	var buffer bytes.Buffer
	writer := csv.NewWriter(&buffer)

	writer.Write([]string{"amount", "category", "description", "date"})

	for _, tx := range transactions {
		writer.Write([]string{
			strconv.FormatFloat(tx.Amount, 'f', -1, 64),
			tx.Category,
			tx.Description,
			tx.Date,
		})
	}

	writer.Flush()

	if err := writer.Error(); err != nil {
		writeError(w, http.StatusInternalServerError, "CSV export failed")
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", "attachment; filename=transactions.csv")
	w.Write(buffer.Bytes())
}

func (h *Handler) ImportCSVHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

	reader := csv.NewReader(r.Body)
	reader.FieldsPerRecord = 4

	header, err := reader.Read()
	if err != nil ||
		header[0] != "amount" ||
		header[1] != "category" ||
		header[2] != "description" ||
		header[3] != "date" {
		writeError(w, http.StatusBadRequest, "invalid CSV header")
		return
	}

	transactions := make([]ledger.Transaction, 0)

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid CSV row")
			return
		}

		amount, err := strconv.ParseFloat(record[0], 64)
		if err != nil || math.IsNaN(amount) || math.IsInf(amount, 0) {
			writeError(w, http.StatusBadRequest, "invalid amount")
			return
		}

		transactions = append(transactions, ledger.Transaction{
			Amount:      amount,
			Category:    record[1],
			Description: record[2],
			Date:        record[3],
		})
	}

	if len(transactions) == 0 {
		writeError(w, http.StatusBadRequest, "CSV is empty")
		return
	}

	result, err := h.service.BulkImport(r.Context(), transactions, 4)

	if handleContextError(w, r, err) {
		return
	}

	if err != nil {
		writeServiceError(w, r, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}
