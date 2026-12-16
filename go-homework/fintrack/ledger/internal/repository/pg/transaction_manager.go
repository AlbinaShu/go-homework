package pg

import (
	"context"
	"database/sql"
	"fmt"

	"go-homework/fintrack/ledger/internal/domain"
)

type TransactionManager struct {
	db *sql.DB
}

func NewTransactionManager(db *sql.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

func (m *TransactionManager) Run(
	ctx context.Context,
	category string,
	fn func(domain.BudgetRepository, domain.TransactionRepository) error,
) error {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return err
	}

	tx, err := m.db.BeginTx(ctx, &sql.TxOptions{
		Isolation: sql.LevelReadCommitted,
	})
	if err != nil {
		return err
	}

	defer tx.Rollback()

	_, err = tx.ExecContext(ctx, `
		SELECT pg_advisory_xact_lock(
			hashtextextended($1, 0)
		)
	`, fmt.Sprintf("%d:%s", userID, category))
	if err != nil {
		return fmt.Errorf("lock budget: %w", err)
	}

	budgets := NewBudgetRepository(tx)
	transactions := NewTransactionRepository(tx)

	if err := fn(budgets, transactions); err != nil {
		return err
	}

	return tx.Commit()
}
