package redisclient

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
}

func New(addr string) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("redis connection failed: %w", err)
	}

	return &Client{rdb: rdb}, nil
}
func (c *Client) Close() error {
	return c.rdb.Close()
}

// RDB exposes the underlying redis client for use in other packages
func (c *Client) RDB() *redis.Client {
	return c.rdb
}

func (c *Client) IncrStat(ctx context.Context, field string) error {
	return c.rdb.HIncrBy(ctx, "worker_stats", field, 1).Err()
}

func (c *Client) GetStats(ctx context.Context) (map[string]string, error) {
	return c.rdb.HGetAll(ctx, "worker_stats").Result()
}
