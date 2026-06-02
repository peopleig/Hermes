package models

// store it as json in Redis, so the fields are tagged.
type Task struct {
	ID        string `json:"id"`
	Payload   string `json:"payload"`
	CreatedAt int64  `json:"created_at"` // Unix timestamp
}
