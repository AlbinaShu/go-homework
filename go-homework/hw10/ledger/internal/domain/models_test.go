package domain

import "testing"

func TestTransactionValidate(t *testing.T) {
	tests := []struct {
		name    string
		tx      Transaction
		wantErr bool
	}{
		{"valid", Transaction{Amount: 100, Category: "Food", Date: "2026-12-10"}, false},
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
