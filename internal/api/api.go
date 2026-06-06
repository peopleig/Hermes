package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/peopleig/hermes/internal/metrics"
	"github.com/peopleig/hermes/internal/models"
	"github.com/peopleig/hermes/internal/queue"
	"github.com/peopleig/hermes/internal/redisclient"

	"github.com/google/uuid"
)

type Handler struct {
	redis *redisclient.Client
}

func NewHandler(r *redisclient.Client) *Handler {
	return &Handler{redis: r}
}

type taskRequest struct {
	Task string `json:"task"`
}

type taskResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

func (h *Handler) HandlePostTask(w http.ResponseWriter, r *http.Request) {
	// Only POST
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if req.Task == "" {
		http.Error(w, "task payload cannot be empty", http.StatusBadRequest)
		return
	}

	task := models.Task{
		ID:        uuid.NewString(),
		Payload:   req.Task,
		CreatedAt: time.Now().Unix(),
	}

	if err := queue.Enqueue(context.Background(), h.redis, task); err != nil {
		http.Error(w, "failed to enqueue task", http.StatusInternalServerError)
		return
	}
	metrics.TasksReceived.Inc()
	log.Printf("[producer] enqueued task %s: %q", task.ID, task.Payload)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(taskResponse{
		ID:     task.ID,
		Status: "pending",
	})
}
