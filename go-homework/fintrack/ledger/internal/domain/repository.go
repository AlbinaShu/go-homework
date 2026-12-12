package domain

import "context"

type BudgetRepository interface {
	Set(context.Context, Budget) error
	Get(context.Context, string) (Budget, bool, error)
	List(context.Context) ([]Budget, error)
}

type TransactionRepository interface {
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
	GetBudgets(context.Context) ([]Budget, bool)
	SetBudgets(context.Context, []Budget)
	DeleteBudgets(context.Context)
}
