package pg

import (
	"context"
	"database/sql"
	"errors"

	"go-homework/fintrack/ledger/internal/domain"
)

type BudgetRepository struct {
	db DB
}

func NewBudgetRepository(db DB) *BudgetRepository {
	return &BudgetRepository{db: db}
}

func (r *BudgetRepository) Set(ctx context.Context, b domain.Budget) error {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, `
        INSERT INTO budgets(category, limit_amount, user_id)
        VALUES ($1, $2, $3)
        ON CONFLICT (user_id, category)
        DO UPDATE SET limit_amount = EXCLUDED.limit_amount
    `, b.Category, b.Limit, userID)

	if err != nil {
		return err
	}

	_, err = r.db.ExecContext(ctx, `
        INSERT INTO cache_versions(user_id, budget_version)
        VALUES ($1, 1)
        ON CONFLICT (user_id)
        DO UPDATE SET budget_version = cache_versions.budget_version + 1
    `, userID)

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

func (r *BudgetRepository) CacheVersion(ctx context.Context) (int64, error) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return 0, err
	}

	var version int64

	err = r.db.QueryRowContext(ctx, `
        SELECT COALESCE((
            SELECT budget_version
            FROM cache_versions
            WHERE user_id = $1
        ), 0)
    `, userID).Scan(&version)

	return version, err
}
