package domain

import "context"

type BudgetRepository interface {
	CacheVersion(context.Context) (int64, error)
	Set(context.Context, Budget) error
	Get(context.Context, string) (Budget, bool, error)
	List(context.Context) ([]Budget, error)
}

type TransactionRepository interface {
	CacheVersion(context.Context) (int64, error)
	Add(context.Context, Transaction) (Transaction, error)
	List(context.Context) ([]Transaction, error)
	SumByCategory(context.Context, string) (float64, error)
}

type ReportRepository interface {
	Categories(context.Context, string, string) ([]string, error)
	SumByCategoryAndPeriod(context.Context, string, string, string) (float64, error)
}

type Cache interface {
	Get(context.Context, string) (ReportSummary, bool)
	Set(context.Context, string, ReportSummary)
	GetBudgets(context.Context, int64) ([]Budget, bool)
	SetBudgets(context.Context, int64, []Budget)
}

type TransactionManager interface {
	Run(
		context.Context,
		string,
		func(BudgetRepository, TransactionRepository) error,
	) error
}
