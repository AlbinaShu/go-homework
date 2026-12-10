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
	Summary(context.Context, string, string) ([]ReportItem, error)
}

type Cache interface {
	Get(context.Context, string) (ReportSummary, bool)
	Set(context.Context, string, ReportSummary)
}
