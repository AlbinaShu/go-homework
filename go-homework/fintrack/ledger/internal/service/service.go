package service

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"go-homework/fintrack/ledger/internal/domain"
)

type LedgerService interface {
	BulkImport(context.Context, []domain.Transaction, int) (domain.BulkResult, error)
	SetBudget(context.Context, domain.Budget) error
	ListBudgets(context.Context) ([]domain.Budget, error)
	AddTransaction(context.Context, domain.Transaction) (domain.Transaction, error)
	ListTransactions(context.Context) ([]domain.Transaction, error)
	GetReportSummary(context.Context, string, string) (domain.ReportSummary, error)
	GetReportDetails(context.Context, string, string) (domain.ReportDetails, error)
}

type Service struct {
	budgets      domain.BudgetRepository
	transactions domain.TransactionRepository
	reports      domain.ReportRepository
	cache        domain.Cache
	mu           sync.Mutex
}

func New(
	budgets domain.BudgetRepository,
	transactions domain.TransactionRepository,
	reports domain.ReportRepository,
	cache domain.Cache,
) *Service {
	return &Service{
		budgets:      budgets,
		transactions: transactions,
		reports:      reports,
		cache:        cache,
	}
}

func (s *Service) SetBudget(ctx context.Context, b domain.Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.budgets.Set(ctx, b); err != nil {
		return err
	}

	if s.cache != nil {
		s.cache.DeleteBudgets(ctx)
	}

	return nil
}

func (s *Service) ListBudgets(ctx context.Context) ([]domain.Budget, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cache != nil {
		if budgets, ok := s.cache.GetBudgets(ctx); ok {
			return budgets, ctx.Err()
		}
	}

	budgets, err := s.budgets.List(ctx)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		s.cache.SetBudgets(ctx, budgets)
	}

	return budgets, ctx.Err()
}

func (s *Service) AddTransaction(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	if err := tx.Validate(); err != nil {
		return tx, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return tx, err
	}

	budget, exists, err := s.budgets.Get(ctx, tx.Category)
	if err != nil {
		return tx, err
	}

	if exists {
		spent, err := s.transactions.SumByCategory(ctx, tx.Category)
		if err != nil {
			return tx, err
		}

		if spent+tx.Amount > budget.Limit {
			return tx, domain.ErrBudgetExceeded
		}
	}

	created, err := s.transactions.Add(ctx, tx)
	if err != nil {
		return created, err
	}

	if cache, ok := s.cache.(interface {
		DeleteReports(context.Context)
	}); ok {
		cache.DeleteReports(ctx)
	}

	return created, nil
}

func (s *Service) ListTransactions(ctx context.Context) ([]domain.Transaction, error) {
	return s.transactions.List(ctx)
}

func (s *Service) GetReportSummary(ctx context.Context, from, to string) (domain.ReportSummary, error) {
	fromDate, err := time.Parse("2006-01-02", from)
	if err != nil {
		return domain.ReportSummary{}, errors.New("from must be in YYYY-MM-DD format")
	}

	toDate, err := time.Parse("2006-01-02", to)
	if err != nil {
		return domain.ReportSummary{}, errors.New("to must be in YYYY-MM-DD format")
	}

	if fromDate.After(toDate) {
		return domain.ReportSummary{}, errors.New("from must not be after to")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	key := fmt.Sprintf("report:v2:summary:%s:%s", from, to)

	if s.cache != nil {
		if result, ok := s.cache.Get(ctx, key); ok {
			return result, ctx.Err()
		}
	}

	items, err := s.calculateReport(ctx, from, to)
	if err != nil {
		return domain.ReportSummary{}, err
	}

	if err := ctx.Err(); err != nil {
		return domain.ReportSummary{}, err
	}

	result := domain.ReportSummary{
		From:  from,
		To:    to,
		Items: items,
	}

	if s.cache != nil {
		s.cache.Set(ctx, key, result)
	}

	return result, ctx.Err()
}
