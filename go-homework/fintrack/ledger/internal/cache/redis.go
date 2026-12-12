package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"go-homework/fintrack/ledger/internal/domain"
)

type RedisCache struct {
	client *redis.Client
}

func New(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (c *RedisCache) Get(ctx context.Context, key string) (domain.ReportSummary, bool) {
	var result domain.ReportSummary
	userID, err := domain.UserID(ctx)
	if err != nil {
		return result, false
	}
	key = fmt.Sprintf("user:%d:%s", userID, key)

	data, err := c.client.Get(ctx, key).Bytes()
	if err == nil && json.Unmarshal(data, &result) == nil {
		log.Printf("report cache hit: %s", key)
		return result, true
	}

	log.Printf("report cache miss: %s", key)
	return result, false
}

func (c *RedisCache) Set(ctx context.Context, key string, report domain.ReportSummary) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return
	}
	key = fmt.Sprintf("user:%d:%s", userID, key)
	data, err := json.Marshal(report)
	if err != nil {
		return
	}

	if err := c.client.Set(ctx, key, data, 30*time.Second).Err(); err != nil {
		log.Printf("redis set error: %v", err)
	}
}

func budgetCacheKey(userID int64) string {
	return fmt.Sprintf("user:%d:budgets:all", userID)
}

func (c *RedisCache) GetBudgets(ctx context.Context) ([]domain.Budget, bool) {
	var budgets []domain.Budget
	userID, err := domain.UserID(ctx)
	if err != nil {
		return nil, false
	}
	budgetsKey := budgetCacheKey(userID)

	data, err := c.client.Get(ctx, budgetsKey).Bytes()
	if err == nil && json.Unmarshal(data, &budgets) == nil {
		log.Printf("budgets cache hit: %s", budgetsKey)
		return budgets, true
	}

	log.Printf("budgets cache miss: %s", budgetsKey)
	return nil, false
}

func (c *RedisCache) SetBudgets(ctx context.Context, budgets []domain.Budget) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return
	}
	budgetsKey := budgetCacheKey(userID)
	data, err := json.Marshal(budgets)
	if err != nil {
		return
	}

	if err := c.client.Set(ctx, budgetsKey, data, 30*time.Second).Err(); err != nil {
		log.Printf("redis set error: %v", err)
	}
}

func (c *RedisCache) DeleteBudgets(ctx context.Context) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return
	}
	budgetsKey := budgetCacheKey(userID)
	if err := c.client.Del(ctx, budgetsKey).Err(); err != nil {
		log.Printf("redis delete error: %v", err)
		return
	}

	log.Printf("budgets cache invalidated: %s", budgetsKey)
}

func (c *RedisCache) DeleteReports(ctx context.Context) {
	userID, err := domain.UserID(ctx)
	if err != nil {
		return
	}

	pattern := fmt.Sprintf("user:%d:report:*", userID)
	iter := c.client.Scan(ctx, 0, pattern, 100).Iterator()

	for iter.Next(ctx) {
		if err := c.client.Del(ctx, iter.Val()).Err(); err != nil {
			log.Printf("redis delete error: %v", err)
		}
	}

	if err := iter.Err(); err != nil {
		log.Printf("redis scan error: %v", err)
	}
}
