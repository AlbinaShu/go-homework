package service

import (
	"context"
	"errors"
	"fmt"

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
	txManager    domain.TransactionManager
}

func New(
	budgets domain.BudgetRepository,
	transactions domain.TransactionRepository,
	reports domain.ReportRepository,
	cache domain.Cache,
	txManager domain.TransactionManager,
) *Service {
	return &Service{
		budgets:      budgets,
		transactions: transactions,
		reports:      reports,
		cache:        cache,
		txManager:    txManager,
	}
}

func (s *Service) SetBudget(ctx context.Context, b domain.Budget) error {
	if err := b.Validate(); err != nil {
		return err
	}

	return s.txManager.Run(ctx, b.Category, func(
		budgets domain.BudgetRepository,
		_ domain.TransactionRepository,
	) error {
		return budgets.Set(ctx, b)
	})
}

func (s *Service) ListBudgets(ctx context.Context) ([]domain.Budget, error) {

	if s.cache == nil {
		return s.budgets.List(ctx)
	}

	version, err := s.budgets.CacheVersion(ctx)
	if err != nil {
		return s.budgets.List(ctx)
	}

	if budgets, ok := s.cache.GetBudgets(ctx, version); ok {
		return budgets, ctx.Err()
	}

	budgets, err := s.budgets.List(ctx)
	if err != nil {
		return nil, err
	}

	s.cache.SetBudgets(ctx, version, budgets)

	return budgets, ctx.Err()
}

func (s *Service) AddTransaction(
	ctx context.Context,
	tx domain.Transaction,
) (domain.Transaction, error) {
	if err := tx.Validate(); err != nil {
		return tx, err
	}

	if err := ctx.Err(); err != nil {
		return tx, err
	}

	var created domain.Transaction

	err := s.txManager.Run(ctx, tx.Category, func(
		budgets domain.BudgetRepository,
		transactions domain.TransactionRepository,
	) error {
		budget, exists, err := budgets.Get(ctx, tx.Category)
		if err != nil {
			return err
		}

		if exists {
			spent, err := transactions.SumByCategory(ctx, tx.Category)
			if err != nil {
				return err
			}

			if spent+tx.Amount > budget.Limit {
				return domain.ErrBudgetExceeded
			}
		}

		created, err = transactions.Add(ctx, tx)
		return err
	})

	if err != nil {
		return tx, err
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

	var key string

	if s.cache != nil {
		version, err := s.transactions.CacheVersion(ctx)
		if err == nil {
			key = fmt.Sprintf(
				"report:v3:%d:summary:%s:%s",
				version, from, to,
			)

			if result, ok := s.cache.Get(ctx, key); ok {
				return result, ctx.Err()
			}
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

	if key != "" {
		s.cache.Set(ctx, key, result)
	}

	return result, ctx.Err()
}
