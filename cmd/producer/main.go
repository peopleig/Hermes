package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/peopleig/hermes/internal/api"
	"github.com/peopleig/hermes/internal/redisclient"
)

func main() {
	client, err := redisclient.New("localhost:6379")
	if err != nil {
		log.Fatalf("could not connect to redis: %v", err)
	}
	defer client.Close()
	handler := api.NewHandler(client)
	http.HandleFunc("/tasks", handler.HandlePostTask)
	fmt.Println("Producer listening on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
