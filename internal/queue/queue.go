package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/peopleig/hermes/internal/models"
	"github.com/peopleig/hermes/internal/redisclient"
)

const (
	PendingList  = "tasks:pending"
	InflightList = "tasks:inflight"
)

func Enqueue(ctx context.Context, c *redisclient.Client, task models.Task) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("enqueue: marshal failed: %w", err)
	}
	return c.RDB().LPush(ctx, PendingList, data).Err()
}

func Dequeue(ctx context.Context, c *redisclient.Client, timeout time.Duration) (*models.Task, error) {
	result, err := c.RDB().BLMove(ctx, PendingList, InflightList, "LEFT", "LEFT", timeout).Result()
	if err != nil {
		if err.Error() == "redis: nil" {
			return nil, nil
		}
		return nil, fmt.Errorf("dequeue: blmove failed: %w", err)
	}

	var task models.Task
	if err := json.Unmarshal([]byte(result), &task); err != nil {
		return nil, fmt.Errorf("dequeue: unmarshal failed: %w", err)
	}
	return &task, nil
}

func MarkComplete(ctx context.Context, c *redisclient.Client, task models.Task) error {
	data, err := json.Marshal(task)
	if err != nil {
		return fmt.Errorf("markComplete: marshal failed: %w", err)
	}
	// LREM removes all occurrences of this value from the list.
	return c.RDB().LRem(ctx, InflightList, 0, data).Err()
}
