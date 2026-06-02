package heartbeat

import (
	"context"
	"log"
	"time"

	"github.com/peopleig/hermes/internal/redisclient"
)

const (
	heartbeatTTL      = 15 * time.Second
	heartbeatInterval = 5 * time.Second
)

func Register(ctx context.Context, c *redisclient.Client, workerID string) error {
	return c.RDB().Set(ctx, "heartbeat:"+workerID, 1, heartbeatTTL).Err()
}

func Start(ctx context.Context, c *redisclient.Client, workerID string) {
	go func() {
		ticker := time.NewTicker(heartbeatInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				log.Printf("[%s] heartbeat stopped", workerID)
				return
			case <-ticker.C:
				if err := c.RDB().Set(ctx, "heartbeat:"+workerID, 1, heartbeatTTL).Err(); err != nil {
					log.Printf("[%s] heartbeat update failed: %v", workerID, err)
				}
			}
		}
	}()
}

func CountActive(ctx context.Context, c *redisclient.Client) (int, error) {
	var count int
	var cursor uint64
	for {
		keys, nextCursor, err := c.RDB().Scan(ctx, cursor, "heartbeat:*", 100).Result()
		if err != nil {
			return 0, err
		}
		count += len(keys)
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return count, nil
}
