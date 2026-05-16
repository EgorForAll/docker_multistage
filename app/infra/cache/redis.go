package cache

import (
	"context"
	"fmt"

	"hw1/infra/config"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	client *redis.Client
}

func InitCache(ctx context.Context, cnf *config.Redis) (*Cache, error) {
	addr := fmt.Sprintf("%s:%s", cnf.Url, cnf.Port)
	rdb := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: cnf.Pass,
		DB:       0,
	})

	// Проверка подключения
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("error to ping redis: %v", err)
	}

	return &Cache{client: rdb}, nil
}

func (c *Cache) Increment(ctx context.Context, key string) (int64, error) {
	return c.client.Incr(ctx, key).Result()
}

func (c *Cache) Close() error {
	return c.client.Close()
}
