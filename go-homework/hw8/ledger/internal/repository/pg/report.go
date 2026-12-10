package pg

import (
	"context"
	"database/sql"

	"go-homework/hw8/ledger/internal/domain"
)

type ReportRepository struct {
	db *sql.DB
}

func NewReportRepository(db *sql.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) Summary(ctx context.Context, from, to string) ([]domain.ReportItem, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT category, COALESCE(SUM(amount), 0)
        FROM expenses
        WHERE date BETWEEN $1::date AND $2::date
        GROUP BY category
        ORDER BY category
    `, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []domain.ReportItem{}
	for rows.Next() {
		var item domain.ReportItem
		if err := rows.Scan(&item.Category, &item.Total); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
