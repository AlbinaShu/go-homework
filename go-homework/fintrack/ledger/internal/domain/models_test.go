package domain

import (
	"math"
	"testing"
)

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{"valid", Transaction{Amount: 100, Category: "Food", Date: "2026-12-10"}, false},
		{"NaN amount", Transaction{Amount: math.NaN(), Category: "Food", Date: "2026-12-10"}, true},
		{"infinite amount", Transaction{Amount: math.Inf(1), Category: "Food", Date: "2026-12-10"}, true},
		{"blank category", Transaction{Amount: 100, Category: "   ", Date: "2026-12-10"}, true},
		{"zero amount", Transaction{Amount: 0, Category: "Food", Date: "2026-12-10"}, true},
		{"negative amount", Transaction{Amount: -100, Category: "Food", Date: "2026-12-10"}, true},
		{"empty category", Transaction{Amount: 100, Date: "2026-12-10"}, true},
		{"invalid date", Transaction{Amount: 100, Category: "Food", Date: "invalid"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.tx.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}

func TestBudgetValidate(t *testing.T) {
	tests := []struct {
		name    string
		budget  Budget
		wantErr bool
	}{
		{"valid", Budget{Category: "Food", Limit: 5000}, false},
		{"empty category", Budget{Limit: 5000}, true},
		{"NaN limit", Budget{Category: "Food", Limit: math.NaN()}, true},
		{"infinite limit", Budget{Category: "Food", Limit: math.Inf(1)}, true},
		{"blank category", Budget{Category: "   ", Limit: 100}, true},
		{"zero limit", Budget{Category: "Food", Limit: 0}, true},
		{"negative limit", Budget{Category: "Food", Limit: -100}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.budget.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr = %v", err, tt.wantErr)
			}
		})
	}
}
