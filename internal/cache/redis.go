package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const taskCacheTTL = 5 * time.Minute

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(client *redis.Client) *RedisCache {
	return &RedisCache{client: client}
}

func taskListKey(teamID uint64) string {
	return fmt.Sprintf("tasks:team:%d", teamID)
}

func (c *RedisCache) GetTaskList(ctx context.Context, teamID uint64, page, pageSize int) ([]byte, error) {
	key := fmt.Sprintf("%s:p%d:s%d", taskListKey(teamID), page, pageSize)
	data, err := c.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (c *RedisCache) SetTaskList(ctx context.Context, teamID uint64, page, pageSize int, data interface{}) error {
	key := fmt.Sprintf("%s:p%d:s%d", taskListKey(teamID), page, pageSize)
	b, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, b, taskCacheTTL).Err()
}

func (c *RedisCache) InvalidateTeamTasks(ctx context.Context, teamID uint64) error {
	pattern := taskListKey(teamID) + ":*"
	iter := c.client.Scan(ctx, 0, pattern, 100).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return err
	}
	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}
	return nil
}

// Rate limiter: sliding window via Redis
func (c *RedisCache) AllowRequest(ctx context.Context, userID uint64, limit int) (bool, error) {
	key := fmt.Sprintf("ratelimit:%d", userID)
	now := time.Now().UnixMilli()
	windowStart := now - 60_000

	pipe := c.client.Pipeline()
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now), Member: now})
	countCmd := pipe.ZCard(ctx, key)
	pipe.Expire(ctx, key, 2*time.Minute)

	if _, err := pipe.Exec(ctx); err != nil {
		return false, err
	}

	return countCmd.Val() <= int64(limit), nil
}

func (c *RedisCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}
