package lease

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/peopleig/hermes/internal/metrics"
	"github.com/peopleig/hermes/internal/models"
	"github.com/peopleig/hermes/internal/queue"
	"github.com/peopleig/hermes/internal/redisclient"
)

func StartExpiryChecker(ctx context.Context, c *redisclient.Client) {
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		log.Println("[expiry-checker] started")

		for {
			select {
			case <-ctx.Done():
				log.Println("[expiry-checker] stopped")
				return
			case <-ticker.C:
				checkExpired(ctx, c)
			}
		}
	}()
}

func checkExpired(ctx context.Context, c *redisclient.Client) {
	items, err := c.RDB().LRange(ctx, queue.InflightList, 0, -1).Result()
	if err != nil {
		log.Printf("[expiry-checker] failed to read inflight list: %v", err)
		return
	}

	for _, item := range items {
		var task models.Task
		if err := json.Unmarshal([]byte(item), &task); err != nil {
			log.Printf("[expiry-checker] failed to unmarshal task: %v", err)
			continue
		}

		alive, err := Exists(ctx, c, task.ID)
		if err != nil {
			log.Printf("[expiry-checker] failed to check lease for task %s: %v", task.ID, err)
			continue
		}
		if alive {
			continue
		}
		log.Printf("[expiry-checker] lease expired for task %s, requeuing", task.ID)
		if err := queue.RequeueStale(ctx, c, task); err != nil {
			log.Printf("[expiry-checker] failed to requeue task %s: %v", task.ID, err)
		} else {
			metrics.TasksRequeued.Inc()
		}
	}
}
