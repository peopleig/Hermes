package worker

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/peopleig/hermes/internal/lease"
	"github.com/peopleig/hermes/internal/queue"
	"github.com/peopleig/hermes/internal/redisclient"
)

type Worker struct {
	id    string
	redis *redisclient.Client
}

func New(id string, r *redisclient.Client) *Worker {
	return &Worker{id: id, redis: r}
}

func (w *Worker) Run(ctx context.Context) {
	log.Printf("[%s] starting", w.id)

	for {
		select {
		case <-ctx.Done():
			log.Printf("[%s] shutting down", w.id)
			return
		default:
		}

		task, err := queue.Dequeue(ctx, w.redis, 5*time.Second)
		if err != nil {
			log.Printf("[%s] dequeue error: %v", w.id, err)
			continue
		}
		if task == nil {
			continue
		}

		log.Printf("[%s] picked up task %s: %q", w.id, task.ID, task.Payload)

		granted, err := lease.Acquire(ctx, w.redis, task.ID, w.id)
		if err != nil {
			log.Printf("[%s] lease acquire error for task %s: %v", w.id, task.ID, err)
			continue
		}
		if !granted {
			log.Printf("[%s] lease not granted for task %s, skipping", w.id, task.ID)
			continue
		}

		taskCtx, cancelTask := context.WithCancel(ctx)
		lease.StartRenewal(taskCtx, w.redis, task.ID, w.id)
		fmt.Printf("[%s] executing: %s\n", w.id, task.Payload)
		time.Sleep(3 * time.Second)

		cancelTask()
		if err := lease.Release(ctx, w.redis, task.ID); err != nil {
			log.Printf("[%s] failed to release lease for task %s: %v", w.id, task.ID, err)
		}

		if err := queue.MarkComplete(ctx, w.redis, *task); err != nil {
			log.Printf("[%s] failed to mark task %s complete: %v", w.id, task.ID, err)
			_ = w.redis.IncrStat(ctx, "tasks_failed")
			continue
		}
		if err := w.redis.IncrStat(ctx, "tasks_processed"); err != nil {
			log.Printf("[%s] failed to write stat: %v", w.id, err)
		}

		log.Printf("[%s] completed task %s", w.id, task.ID)
	}
}
