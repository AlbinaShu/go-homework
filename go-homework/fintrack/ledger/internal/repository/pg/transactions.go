package pg

import (
	"context"
	"time"

	"go-homework/fintrack/ledger/internal/domain"
)

type TransactionRepository struct {
	db DB
}

func NewTransactionRepository(db DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Add(
	ctx context.Context,
	tx domain.Transaction,
) (domain.Transaction, error) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return tx, err
	}

	date, err := time.Parse("2006-01-02", tx.Date)
	if err != nil {
		return tx, err
	}

	err = r.db.QueryRowContext(ctx, `
        INSERT INTO expenses(amount, category, description, date, user_id)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id
    `, tx.Amount, tx.Category, tx.Description, date, userID).Scan(&tx.ID)

	if err != nil {
		return tx, err
	}

	_, err = r.db.ExecContext(ctx, `
        INSERT INTO cache_versions(user_id, report_version)
        VALUES ($1, 1)
        ON CONFLICT (user_id)
        DO UPDATE SET report_version = cache_versions.report_version + 1
    `, userID)

	return tx, err
}

func (r *TransactionRepository) List(ctx context.Context) ([]domain.Transaction, error) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryContext(ctx, `
        SELECT id, amount, category, COALESCE(description, ''), date
        FROM expenses WHERE user_id = $1
        ORDER BY date DESC, id DESC
    `, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []domain.Transaction{}
	for rows.Next() {
		var tx domain.Transaction
		var date time.Time
		if err := rows.Scan(&tx.ID, &tx.Amount, &tx.Category, &tx.Description, &date); err != nil {
			return nil, err
		}
		tx.Date = date.Format("2006-01-02")
		result = append(result, tx)
	}
	return result, rows.Err()
}

func (r *TransactionRepository) SumByCategory(ctx context.Context, category string) (float64, error) {
	var total float64
	userID, err := domain.UserID(ctx)
	if err != nil {
		return 0, err
	}
	err = r.db.QueryRowContext(ctx, `
        SELECT COALESCE(SUM(amount), 0)
        FROM expenses WHERE category = $1 AND user_id = $2
    `, category, userID).Scan(&total)

	return total, err
}

func (r *TransactionRepository) CacheVersion(ctx context.Context) (int64, error) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return 0, err
	}

	var version int64

	err = r.db.QueryRowContext(ctx, `
        SELECT COALESCE((
            SELECT report_version
            FROM cache_versions
            WHERE user_id = $1
        ), 0)
    `, userID).Scan(&version)

	return version, err
}
