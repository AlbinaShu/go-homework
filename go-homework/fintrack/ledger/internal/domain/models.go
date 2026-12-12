package domain

import (
	"errors"
	"math"
	"strings"
	"time"
)

var ErrBudgetExceeded = errors.New("budget exceeded")

type Validatable interface {
	Validate() error
}

type Transaction struct {
	ID          int
	Amount      float64
	Category    string
	Description string
	Date        string
}

type Budget struct {
	Category string
	Limit    float64
}

func (tx Transaction) Validate() error {
	if tx.Amount <= 0 || math.IsNaN(tx.Amount) || math.IsInf(tx.Amount, 0) {
		return errors.New("amount must be greater than zero")
	}
	if strings.TrimSpace(tx.Category) == "" {
		return errors.New("category cannot be empty")
	}
	if _, err := time.Parse("2006-01-02", tx.Date); err != nil {
		return errors.New("date must be in YYYY-MM-DD format")
	}
	return nil
}

func (b Budget) Validate() error {
	if strings.TrimSpace(b.Category) == "" {
		return errors.New("category cannot be empty")
	}
	if b.Limit <= 0 || math.IsNaN(b.Limit) || math.IsInf(b.Limit, 0) {
		return errors.New("budget limit must be greater than zero")
	}
	return nil
}

type ReportItem struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

type ReportSummary struct {
	From  string       `json:"from"`
	To    string       `json:"to"`
	Items []ReportItem `json:"items"`
}

type CategoryReport struct {
	Category     string   `json:"category"`
	Spent        float64  `json:"spent"`
	Budget       *float64 `json:"budget"`
	Remaining    *float64 `json:"remaining"`
	UsagePercent *float64 `json:"usage_percent"`
}

type ReportDetails struct {
	From       string           `json:"from"`
	To         string           `json:"to"`
	Total      float64          `json:"total"`
	Categories []CategoryReport `json:"categories"`
}
