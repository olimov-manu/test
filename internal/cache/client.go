package cache

import (
	"context"
	"log/slog"

	"github.com/redis/go-redis/v9"

	"awesomeProject2/internal/config"
)

func NewRedisClient(cfg config.RedisConfig) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		slog.Warn("redis not available, cache disabled", "error", err)
	}

	return rdb
}
