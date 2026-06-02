package lease

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/peopleig/hermes/internal/redisclient"
)

const (
	LeaseDuration = 30 * time.Second
	renewInterval = 10 * time.Second
)

func key(taskID string) string {
	return "lease:" + taskID
}

func Acquire(ctx context.Context, c *redisclient.Client, taskID, workerID string) (bool, error) {
	ok, err := c.RDB().SetNX(ctx, key(taskID), workerID, LeaseDuration).Result()
	if err != nil {
		return false, fmt.Errorf("acquire lease: %w", err)
	}
	return ok, nil
}

func Renew(ctx context.Context, c *redisclient.Client, taskID, workerID string) error {
	return c.RDB().Set(ctx, key(taskID), workerID, LeaseDuration).Err()
}

func Release(ctx context.Context, c *redisclient.Client, taskID string) error {
	return c.RDB().Del(ctx, key(taskID)).Err()
}

func Exists(ctx context.Context, c *redisclient.Client, taskID string) (bool, error) {
	n, err := c.RDB().Exists(ctx, key(taskID)).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func StartRenewal(ctx context.Context, c *redisclient.Client, taskID, workerID string) {
	go func() {
		ticker := time.NewTicker(renewInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := Renew(ctx, c, taskID, workerID); err != nil {
					log.Printf("[lease] failed to renew lease for task %s: %v", taskID, err)
				}
			}
		}
	}()
}
