package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/peopleig/hermes/internal/api"
	"github.com/peopleig/hermes/internal/lease"
	"github.com/peopleig/hermes/internal/redisclient"
)

func main() {
	client, err := redisclient.New("localhost:6379")
	if err != nil {
		log.Fatalf("could not connect to redis: %v", err)
	}
	defer client.Close()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	lease.StartExpiryChecker(ctx, client)

	handler := api.NewHandler(client)
	http.HandleFunc("/tasks", handler.HandlePostTask)
	fmt.Println("Producer listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
