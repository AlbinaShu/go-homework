package pg

import (
	"context"
	"database/sql"
	"go-homework/fintrack/ledger/internal/domain"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) Categories(
	ctx context.Context, from, to string,
) ([]string, error) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
        SELECT DISTINCT category
        FROM expenses
        WHERE date BETWEEN $1::date AND $2::date AND user_id = $3
        ORDER BY category
    `, from, to, userID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []string{}

	for rows.Next() {
		var category string

		if err := rows.Scan(&category); err != nil {
			return nil, err
		}

		categories = append(categories, category)
	}

	return categories, rows.Err()
}

func (r *ReportRepository) SumByCategoryAndPeriod(
	ctx context.Context, category, from, to string,
) (float64, error) {
	var total float64
	userID, err := domain.UserID(ctx)
	if err != nil {
		return 0, err
	}

	err = r.db.QueryRowContext(ctx, `
        SELECT COALESCE(SUM(amount), 0)
        FROM expenses
        WHERE category = $1
          AND date BETWEEN $2::date AND $3::date AND user_id = $4
    `, category, from, to, userID).Scan(&total)

	return total, err
}
