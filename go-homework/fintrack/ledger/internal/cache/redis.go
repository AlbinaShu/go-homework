package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"go-homework/fintrack/ledger/internal/domain"
)

const (
	OperationTimeout = 100 * time.Millisecond
	cacheTTL         = 30 * time.Second
)

type RedisCache struct {
	client *redis.Client
}

func New(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (c *RedisCache) get(
	ctx context.Context,
	key string,
	target any,
	kind string,
) bool {
	ctx, cancel := context.WithTimeout(ctx, OperationTimeout)
	defer cancel()

	data, err := c.client.Get(ctx, key).Bytes()

	if errors.Is(err, redis.Nil) {
		metrics.Add(kind+"_miss", 1)
		return false
	}

	if err != nil {
		metrics.Add(kind+"_read_error", 1)
		return false
	}

	if err := json.Unmarshal(data, target); err != nil {
		metrics.Add(kind+"_read_error", 1)
		return false
	}

	metrics.Add(kind+"_hit", 1)
	return true
}

func (c *RedisCache) set(
	ctx context.Context,
	key string,
	value any,
	kind string,
) {
	data, err := json.Marshal(value)
	if err != nil {
		metrics.Add(kind+"_write_error", 1)
		return
	}

	ctx, cancel := context.WithTimeout(ctx, OperationTimeout)
	defer cancel()

	if err := c.client.Set(ctx, key, data, cacheTTL).Err(); err != nil {
		metrics.Add(kind+"_write_error", 1)
	}
}

func (c *RedisCache) Get(
	ctx context.Context,
	key string,
) (domain.ReportSummary, bool) {
	var result domain.ReportSummary

	userID, err := domain.UserID(ctx)
	if err != nil {
		return result, false
	}

	key = fmt.Sprintf("user:%d:%s", userID, key)

	ok := c.get(ctx, key, &result, "report")

	return result, ok
}

func (c *RedisCache) Set(
	ctx context.Context,
	key string,
	report domain.ReportSummary,
) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return
	}

	key = fmt.Sprintf("user:%d:%s", userID, key)

	c.set(ctx, key, report, "report")
}

func budgetCacheKey(userID, version int64) string {
	return fmt.Sprintf(
		"user:%d:budgets:v3:%d:all",
		userID,
		version,
	)
}

func (c *RedisCache) GetBudgets(
	ctx context.Context,
	version int64,
) ([]domain.Budget, bool) {
	var budgets []domain.Budget

	userID, err := domain.UserID(ctx)
	if err != nil {
		return nil, false
	}

	key := budgetCacheKey(userID, version)

	ok := c.get(ctx, key, &budgets, "budget")

	return budgets, ok
}

func (c *RedisCache) SetBudgets(
	ctx context.Context,
	version int64,
	budgets []domain.Budget,
) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return
	}

	key := budgetCacheKey(userID, version)

	c.set(ctx, key, budgets, "budget")
}
