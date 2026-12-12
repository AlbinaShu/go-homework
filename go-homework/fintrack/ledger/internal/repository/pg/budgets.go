package pg

import (
	"context"
	"database/sql"
	"errors"

	"go-homework/fintrack/ledger/internal/domain"
)

type BudgetRepository struct {
	db *sql.DB
}

func NewBudgetRepository(db *sql.DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

func (r *BudgetRepository) Set(ctx context.Context, b domain.Budget) error {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return err
	}
	_, err = r.db.ExecContext(ctx, `
        INSERT INTO budgets(category, limit_amount, user_id)
        VALUES($1, $2, $3)
        ON CONFLICT(user_id, category)
        DO UPDATE SET limit_amount = EXCLUDED.limit_amount
    `, b.Category, b.Limit, userID)
	return err
}

func (r *BudgetRepository) Get(ctx context.Context, category string) (domain.Budget, bool, error) {
	var b domain.Budget
	userID, err := domain.UserID(ctx)
	if err != nil {
		return b, false, err
	}
	err = r.db.QueryRowContext(ctx, `
        SELECT category, limit_amount
        FROM budgets WHERE category = $1 AND user_id = $2
    `, category, userID).Scan(&b.Category, &b.Limit)

	if errors.Is(err, sql.ErrNoRows) {
		return b, false, nil
	}
	return b, err == nil, err
}

func (r *BudgetRepository) List(ctx context.Context) ([]domain.Budget, error) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
        SELECT category, limit_amount
        FROM budgets WHERE user_id = $1 ORDER BY category
    `, userID)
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
