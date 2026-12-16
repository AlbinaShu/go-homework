package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go-homework/fintrack/ledger/internal/domain"
)

func TestBulkImportConcurrentBudget(t *testing.T) {
	budgets := &budgetRepo{
		budget: domain.Budget{
			Category: "Food",
			Limit:    5000,
		},
		exists: true,
	}

	transactions := &transactionRepo{}
	svc := newTestService(budgets, transactions, nil, nil)

	input := make([]domain.Transaction, 100)

	for i := range input {
		input[i] = domain.Transaction{
			Amount:   1000,
			Category: "Food",
			Date:     "2026-12-10",
		}
	}

	result, err := svc.BulkImport(
		context.Background(), input, 16,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Accepted != 5 || result.Rejected != 95 {
		t.Fatalf("unexpected result: %+v", result)
	}

	if len(result.Errors) != 95 {
		t.Fatal("incorrect number of errors")
	}

	var total float64

	for _, tx := range transactions.transactions {
		total += tx.Amount
	}

	if total != 5000 {
		t.Fatalf("expected 5000, got %v", total)
	}
}

func TestBulkImportEmpty(t *testing.T) {
	svc := newTestService(nil, nil, nil, nil)

	result, err := svc.BulkImport(
		context.Background(), nil, 4,
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Accepted != 0 || result.Rejected != 0 {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestBulkImportInvalidWorkers(t *testing.T) {
	svc := newTestService(nil, nil, nil, nil)

	_, err := svc.BulkImport(
		context.Background(), nil, 0,
	)

	if err == nil {
		t.Fatal("expected invalid workers error")
	}
}

type slowBulkRepo struct {
	transactionRepo
}

func (r *slowBulkRepo) Add(
	ctx context.Context,
	tx domain.Transaction,
) (domain.Transaction, error) {
	timer := time.NewTimer(30 * time.Millisecond)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return tx, ctx.Err()

	case <-timer.C:
		if err := ctx.Err(); err != nil {
			return tx, err
		}

		return r.transactionRepo.Add(ctx, tx)
	}
}

func TestBulkImportTimeout(t *testing.T) {
	transactions := &slowBulkRepo{}

	svc := newTestService(
		&budgetRepo{}, transactions, nil, nil,
	)

	input := make([]domain.Transaction, 100)

	for i := range input {
		input[i] = domain.Transaction{
			Amount:   100,
			Category: "Food",
			Date:     "2026-12-10",
		}
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	result, err := svc.BulkImport(ctx, input, 4)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected timeout, got %v", err)
	}

	if result.Accepted+result.Rejected >= int64(len(input)) {
		t.Fatal("import did not stop")
	}

	if result.Accepted != int64(len(transactions.transactions)) {
		t.Fatal("incorrect partial result")
	}

	t.Logf("Partial result: %+v", result)
}
