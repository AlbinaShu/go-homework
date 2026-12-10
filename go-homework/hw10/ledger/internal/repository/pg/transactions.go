package pg

import (
	"context"
	"database/sql"
	"time"

	"go-homework/hw10/ledger/internal/domain"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Add(ctx context.Context, tx domain.Transaction) (domain.Transaction, error) {
	date, err := time.Parse("2006-01-02", tx.Date)
	if err != nil {
		return tx, err
	}

	err = r.db.QueryRowContext(ctx, `
        INSERT INTO expenses(amount, category, description, date)
        VALUES($1, $2, $3, $4)
        RETURNING id
    `, tx.Amount, tx.Category, tx.Description, date).Scan(&tx.ID)

	return tx, err
}

func (r *TransactionRepository) List(ctx context.Context) ([]domain.Transaction, error) {
	rows, err := r.db.QueryContext(ctx, `
        SELECT id, amount, category, COALESCE(description, ''), date
        FROM expenses
        ORDER BY date DESC, id DESC
    `)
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
	err := r.db.QueryRowContext(ctx, `
        SELECT COALESCE(SUM(amount), 0)
        FROM expenses WHERE category = $1
    `, category).Scan(&total)

	return total, err
}
