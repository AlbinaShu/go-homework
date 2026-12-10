package cache

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"go-homework/hw10/ledger/internal/domain"
)

type RedisCache struct {
	client *redis.Client
}

func New(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func (c *RedisCache) Get(ctx context.Context, key string) (domain.ReportSummary, bool) {
	var result domain.ReportSummary

	data, err := c.client.Get(ctx, key).Bytes()
	if err == nil && json.Unmarshal(data, &result) == nil {
		log.Printf("report cache hit: %s", key)
		return result, true
	}

	log.Printf("report cache miss: %s", key)
	return result, false
}

func (c *RedisCache) Set(ctx context.Context, key string, report domain.ReportSummary) {
	data, err := json.Marshal(report)
	if err != nil {
		return
	}

	if err := c.client.Set(ctx, key, data, 30*time.Second).Err(); err != nil {
		log.Printf("redis set error: %v", err)
	}
}
