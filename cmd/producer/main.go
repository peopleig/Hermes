package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/peopleig/hermes/internal/api"
	"github.com/peopleig/hermes/internal/heartbeat"
	"github.com/peopleig/hermes/internal/lease"
	"github.com/peopleig/hermes/internal/metrics"
	"github.com/peopleig/hermes/internal/queue"
	"github.com/peopleig/hermes/internal/redisclient"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}
	client, err := redisclient.New(redisAddr)
	if err != nil {
		log.Fatalf("could not connect to redis: %v", err)
	}
	defer client.Close()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	lease.StartExpiryChecker(ctx, client)

	handler := api.NewHandler(client)
	http.HandleFunc("/tasks", handler.HandlePostTask)
	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		refreshMetrics(ctx, client)
		promhttp.Handler().ServeHTTP(w, r)
	})

	fmt.Println("Producer listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func refreshMetrics(ctx context.Context, c *redisclient.Client) {
	if n, err := c.RDB().LLen(ctx, queue.PendingList).Result(); err == nil {
		metrics.QueueLength.Set(float64(n))
	}
	if n, err := c.RDB().LLen(ctx, queue.InflightList).Result(); err == nil {
		metrics.InflightCount.Set(float64(n))
	}

	if n, err := heartbeat.CountActive(ctx, c); err == nil {
		metrics.ActiveWorkers.Set(float64(n))
	}
	stats, err := c.GetStats(ctx)
	if err != nil {
		return
	}
	if v, ok := stats["tasks_processed"]; ok {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			metrics.TasksProcessed.Set(n)
		}
	}
	if v, ok := stats["tasks_failed"]; ok {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			metrics.TasksFailed.Set(n)
		}
	}
}
