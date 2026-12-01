package model

import "time"

type IdempotencyStatus string

const (
	IdempotencyStatusProcessing IdempotencyStatus = "processing"
	IdempotencyStatusCompleted  IdempotencyStatus = "completed"
)

type IdempotencyKey struct {
	ID             int64             `json:"id"`
	UserID         int64             `json:"user_id"`
	Key            string            `json:"-"`
	RequestHash    string            `json:"-"`
	ResponseBody   []byte            `json:"-"`
	ResponseStatus *int              `json:"-"`
	Status         IdempotencyStatus `json:"-"`
	CreatedAt      time.Time         `json:"created_at"`
	ExpiresAt      time.Time         `json:"expires_at"`
}