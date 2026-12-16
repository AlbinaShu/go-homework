package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"go-homework/fintrack/ledger/internal/domain"
	"go-homework/fintrack/ledger/internal/repository/pg"
)

func TestConcurrentBudgetPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db1, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db1.Close()

	db2, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()

	db1.SetMaxOpenConns(10)
	db2.SetMaxOpenConns(10)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	var userID int64

	err = db1.QueryRowContext(ctx, `
		INSERT INTO users(login, password_hash)
		VALUES ($1, 'test')
		RETURNING id
	`, fmt.Sprintf("test_%d", time.Now().UnixNano())).Scan(&userID)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		for _, query := range []string{
			"DELETE FROM expenses WHERE user_id = $1",
			"DELETE FROM budgets WHERE user_id = $1",
			"DELETE FROM users WHERE id = $1",
		} {
			if _, err := db1.Exec(query, userID); err != nil {
				t.Error(err)
			}
		}
	}()

	ctx = domain.WithUserID(ctx, userID)

	createService := func(db *sql.DB) *Service {
		return New(
			pg.NewBudgetRepository(db),
			pg.NewTransactionRepository(db),
			pg.NewReportRepository(db),
			nil,
			pg.NewTransactionManager(db),
		)
	}

	services := []*Service{
		createService(db1),
		createService(db2),
	}

	err = services[0].SetBudget(ctx, domain.Budget{
		Category: "Food",
		Limit:    5000,
	})
	if err != nil {
		t.Fatal(err)
	}

	const requests = 100

	var wg sync.WaitGroup

	start := make(chan struct{})
	results := make(chan error, requests)

	for i := 0; i < requests; i++ {
		wg.Add(1)

		go func(svc *Service) {
			defer wg.Done()

			<-start

			_, err := svc.AddTransaction(ctx, domain.Transaction{
				Amount:   1000,
				Category: "Food",
				Date:     "2026-12-10",
			})

			results <- err
		}(services[i%2])
	}

	close(start)
	wg.Wait()
	close(results)

	accepted := 0
	rejected := 0

	for err := range results {
		switch {
		case err == nil:
			accepted++
		case errors.Is(err, domain.ErrBudgetExceeded):
			rejected++
		default:
			t.Fatal(err)
		}
	}

	var total float64

	err = db1.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM expenses
		WHERE user_id = $1 AND category = 'Food'
	`, userID).Scan(&total)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Accepted: %d", accepted)
	t.Logf("Rejected: %d", rejected)
	t.Logf("Total spent: %.2f", total)

	var reports, budgets int64

	err = db2.QueryRowContext(ctx, `
        SELECT report_version, budget_version
        FROM cache_versions
        WHERE user_id = $1
    `, userID).Scan(&reports, &budgets)

	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Report version: %d", reports)
	t.Logf("Budget version: %d", budgets)

	if reports != 5 || budgets != 1 {
		t.Fatalf(
			"unexpected versions: reports=%d budgets=%d",
			reports, budgets,
		)
	}

	if accepted != 5 || rejected != 95 || total != 5000 {
		t.Fatal("incorrect concurrent budget processing")
	}
}
