package domain

import (
	"github.com/google/uuid"
	"time"

	"github.com/google/uuid"
)

type MessageStatus string

const (
	StatusUnsent     MessageStatus = "UNSENT"
	StatusProcessing MessageStatus = "PROCESSING"
	StatusSent       MessageStatus = "SENT"
	StatusFailed     MessageStatus = "FAILED"
)

type Message struct {
	ID         uuid.UUID     `json:"id"`
	Content    string        `json:"content"`
	Recipient  string        `json:"recipient"`
	Status     MessageStatus `json:"status"`
	ExternalID *string       `json:"external_id,omitempty"`
	SentAt     *time.Time    `json:"sent_at,omitempty"`
	CreatedAt  time.Time     `json:"created_at"`
}
