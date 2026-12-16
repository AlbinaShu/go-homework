package service

import (
	"context"
	"errors"
	"testing"

	"go-homework/fintrack/ledger/internal/domain"
)

type budgetRepo struct {
	version int64
	budget  domain.Budget
	exists  bool
}

func (r *budgetRepo) Set(ctx context.Context, b domain.Budget) error {
	r.version++
	r.budget = b
	r.exists = true
	return nil
}

func (r *budgetRepo) Get(ctx context.Context, category string) (domain.Budget, bool, error) {
	return r.budget, r.exists && r.budget.Category == category, nil
}

func (r *budgetRepo) List(ctx context.Context) ([]domain.Budget, error) {
	if !r.exists {
		return []domain.Budget{}, nil
	}
	return []domain.Budget{r.budget}, nil
}

type transactionRepo struct {
	transactions []domain.Transaction
}

func (r *transactionRepo) Add(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	tx.ID = len(r.transactions) + 1
	r.transactions = append(r.transactions, tx)
	return tx, nil
}

func (r *transactionRepo) List(ctx context.Context) ([]domain.Transaction, error) {
	return r.transactions, nil
}

func (r *transactionRepo) SumByCategory(ctx context.Context, category string) (float64, error) {
	var total float64
	for _, tx := range r.transactions {
		if tx.Category == category {
			total += tx.Amount
		}
	}
	return total, nil
}

func TestAddTransaction(t *testing.T) {
	tests := []struct {
		name           string
		amount         float64
		wantErr        bool
		budgetExceeded bool
	}{
		{"within budget", 1000, false, false},
		{"exact limit", 4000, false, false},
		{"budget exceeded", 4001, true, true},
		{"invalid amount", -100, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			budgets := &budgetRepo{
				budget: domain.Budget{Category: "Food", Limit: 5000},
				exists: true,
			}

			transactions := &transactionRepo{
				transactions: []domain.Transaction{
					{ID: 1, Amount: 1000, Category: "Food", Date: "2026-12-10"},
				},
			}

			svc := newTestService(budgets, transactions, nil, nil)

			created, err := svc.AddTransaction(ctx, domain.Transaction{
				Amount:   tt.amount,
				Category: "Food",
				Date:     "2026-12-10",
			})

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.budgetExceeded && !errors.Is(err, domain.ErrBudgetExceeded) {
				t.Errorf("expected ErrBudgetExceeded, got %v", err)
			}

			if tt.wantErr && len(transactions.transactions) != 1 {
				t.Error("rejected transaction was saved")
			}

			if !tt.wantErr {
				if len(transactions.transactions) != 2 || created.ID != 2 {
					t.Error("transaction was not saved correctly")
				}
			}
		})
	}
}

func TestSetBudget(t *testing.T) {
	ctx := context.Background()
	budgets := &budgetRepo{}
	svc := newTestService(budgets, &transactionRepo{}, nil, nil)

	err := svc.SetBudget(ctx, domain.Budget{
		Category: "Food",
		Limit:    5000,
	})
	if err != nil {
		t.Fatal(err)
	}

	err = svc.SetBudget(ctx, domain.Budget{
		Category: "Food",
		Limit:    7000,
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := svc.ListBudgets(ctx)
	if err != nil {
		t.Fatal(err)
	}

	if len(result) != 1 || result[0].Limit != 7000 {
		t.Errorf("unexpected budgets: %v", result)
	}
}

func (r *budgetRepo) CacheVersion(context.Context) (int64, error) {
	return r.version, nil
}

func (r *transactionRepo) CacheVersion(context.Context) (int64, error) {
	return int64(len(r.transactions)), nil
}
