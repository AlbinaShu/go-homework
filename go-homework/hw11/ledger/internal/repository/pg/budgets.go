package pg

import (
	"context"
	"database/sql"
	"errors"

	"go-homework/hw11/ledger/internal/domain"
)

type BudgetRepository struct {
	db *sql.DB
}

func NewBudgetRepository(db *sql.DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

func (r *BudgetRepository) Set(ctx context.Context, b domain.Budget) error {
	_, err := r.db.ExecContext(ctx, `
        INSERT INTO budgets(category, limit_amount)
        VALUES($1, $2)
        ON CONFLICT(category)
        DO UPDATE SET limit_amount = EXCLUDED.limit_amount
    `, b.Category, b.Limit)
	return err
}

func (r *BudgetRepository) Get(ctx context.Context, category string) (domain.Budget, bool, error) {
	var b domain.Budget
	err := r.db.QueryRowContext(ctx, `
        SELECT category, limit_amount
        FROM budgets WHERE category = $1
    `, category).Scan(&b.Category, &b.Limit)

	if errors.Is(err, sql.ErrNoRows) {
		return b, false, nil
	}
	return b, err == nil, err
}

func (r *BudgetRepository) List(ctx context.Context) ([]domain.Budget, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT category, limit_amount
        FROM budgets ORDER BY category
    `)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []domain.Budget{}
	for rows.Next() {
		var b domain.Budget
		if err := rows.Scan(&b.Category, &b.Limit); err != nil {
			return nil, err
		}
		result = append(result, b)
	}
	return result, rows.Err()
}
