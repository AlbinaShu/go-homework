package service

import (
	"context"
	"sync"

	"go-homework/fintrack/ledger/internal/domain"
)

type testTransactionManager struct {
	mu           sync.Mutex
	budgets      domain.BudgetRepository
	transactions domain.TransactionRepository
}

func (m *testTransactionManager) Run(
	ctx context.Context,
	category string,
	fn func(domain.BudgetRepository, domain.TransactionRepository) error,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	return fn(m.budgets, m.transactions)
}

func newTestService(
	budgets domain.BudgetRepository,
	transactions domain.TransactionRepository,
	reports domain.ReportRepository,
	cache domain.Cache,
) *Service {
	manager := &testTransactionManager{
		budgets:      budgets,
		transactions: transactions,
	}

	return New(
		budgets,
		transactions,
		reports,
		cache,
		manager,
	)
}
