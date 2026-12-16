package ledger

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"

	"go-homework/fintrack/ledger/internal/cache"
	"go-homework/fintrack/ledger/internal/domain"
	"go-homework/fintrack/ledger/internal/repository/pg"
	"go-homework/fintrack/ledger/internal/service"
)

type Transaction = domain.Transaction
type Budget = domain.Budget
type Validatable = domain.Validatable
type ReportItem = domain.ReportItem
type ReportSummary = domain.ReportSummary
type LedgerService = service.LedgerService

var ErrBudgetExceeded = domain.ErrBudgetExceeded

func NewService(ctx context.Context) (LedgerService, func(), error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = fmt.Sprintf(
			"postgres://%s:%s@%s:%s/%s?sslmode=disable",
			envOrDefault("DB_USER", "postgres"),
			envOrDefault("DB_PASS", "postgres"),
			envOrDefault("DB_HOST", "localhost"),
			envOrDefault("DB_PORT", "5432"),
			envOrDefault("DB_NAME", "cashapp"),
		)
	}

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, nil, fmt.Errorf("ping database: %w", err)
	}

	var redisCache domain.Cache
	var client *redis.Client

	redisAddr := os.Getenv("REDIS_ADDR")

	if redisAddr != "" {
		redisDB, err := strconv.Atoi(envOrDefault("REDIS_DB", "0"))

		if err != nil || redisDB < 0 {
			log.Println("Invalid REDIS_DB, cache disabled")
		} else {
			client = redis.NewClient(&redis.Options{
				Addr:                  redisAddr,
				Password:              os.Getenv("REDIS_PASSWORD"),
				DB:                    redisDB,
				DialTimeout:           cache.OperationTimeout,
				ReadTimeout:           cache.OperationTimeout,
				WriteTimeout:          cache.OperationTimeout,
				PoolTimeout:           cache.OperationTimeout,
				MaxRetries:            -1,
				ContextTimeoutEnabled: true,
			})

			redisCache = cache.New(client)
		}
	}

	svc := service.New(
		pg.NewBudgetRepository(db),
		pg.NewTransactionRepository(db),
		pg.NewReportRepository(db),
		redisCache,
		pg.NewTransactionManager(db),
	)

	closeFn := func() {
		if client != nil {
			client.Close()
		}

		db.Close()
	}

	return svc, closeFn, nil
}

func envOrDefault(name, defaultValue string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return defaultValue
}

type BulkResult = domain.BulkResult
type BulkError = domain.BulkError
