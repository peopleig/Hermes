package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/peopleig/hermes/internal/heartbeat"
	"github.com/peopleig/hermes/internal/redisclient"
	"github.com/peopleig/hermes/internal/worker"

	"github.com/google/uuid"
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

	workerID := fmt.Sprintf("worker-%s", uuid.NewString()[:8])

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := heartbeat.Register(ctx, client, workerID); err != nil {
		log.Fatalf("could not register worker: %v", err)
	}
	heartbeat.Start(ctx, client, workerID)

	log.Printf("[%s] registered", workerID)

	w := worker.New(workerID, client)
	w.Run(ctx)
}
